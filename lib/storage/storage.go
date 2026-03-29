package storage

import (
	"bytes"
	"io"
	"log"
	"mime/multipart"
	"path"
	"path/filepath"
	"strings"
	"time"

	"fmt"
	"github.com/google/uuid"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

type StorageProvider interface {
	Upload(file *multipart.FileHeader) (string, error)
	Download(path string) ([]byte, error)
	Delete(path string) error
	GeneratePath(filename string) string
}

// SFTPStorage implements StorageProvider for SFTP/NAS storage
type SFTPStorage struct {
	host       string
	port       int
	user       string
	password   string
	privateKey string
	basePath   string
	client     *sftp.Client
	sshClient  *ssh.Client
}

func NewSFTPStorage(host string, port int, user, password, privateKey, basePath string) *SFTPStorage {
	return &SFTPStorage{
		host:       host,
		port:       port,
		user:       user,
		password:   password,
		privateKey: privateKey,
		basePath:   basePath,
	}
}

func (s *SFTPStorage) connect() (*sftp.Client, error) {
	hasClient := s.client != nil
	if hasClient {
		return s.client, nil
	}

	var authMethods []ssh.AuthMethod

	passwordProvided := s.password != ""
	if passwordProvided {
		authMethods = append(authMethods, ssh.Password(s.password))
	}

	privateKeyProvided := s.privateKey != ""
	if privateKeyProvided {
		signer, err := ssh.ParsePrivateKey([]byte(s.privateKey))
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	config := &ssh.ClientConfig{
		User:            s.user,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	sshClient, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("failed to dial SSH: %w", err)
	}

	sftpClient, err := sftp.NewClient(sshClient)
	if err != nil {
		sshClient.Close()
		return nil, fmt.Errorf("failed to create SFTP client: %w", err)
	}

	s.sshClient = sshClient
	s.client = sftpClient

	return sftpClient, nil
}

func (s *SFTPStorage) Upload(fileHeader *multipart.FileHeader) (string, error) {
	client, err := s.connect()
	if err != nil {
		return "", err
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	path := s.GeneratePath(fileHeader.Filename)
	fullPath := s.joinPath(s.basePath, path)

	dir := s.dirPath(fullPath)

	// Create directories recursively
	if err := s.mkdirRecursive(client, dir); err != nil {
		return "", fmt.Errorf("failed to create directory: %w (path: %s)", err, dir)
	}

	dst, err := client.Create(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	return fullPath, nil
}

func (s *SFTPStorage) Download(path string) ([]byte, error) {
	client, err := s.connect()
	if err != nil {
		return nil, err
	}

	trimmedPath := strings.TrimLeft(path, "/")
	pathsToTry := []string{
		s.joinPath(s.basePath, trimmedPath),
		strings.TrimLeft(path, "/"),
	}
	if base := strings.Trim(s.basePath, "/"); base != "" && strings.HasPrefix(trimmedPath, base+"/") {
		pathsToTry = append(pathsToTry, s.joinPath(s.basePath, strings.TrimPrefix(trimmedPath, base+"/")))
	}

	var lastErr error
	var file *sftp.File
	for _, p := range pathsToTry {
		if p == "" {
			continue
		}
		log.Printf("Attempting to download from path: %s", p)
		file, err = client.Open(p)
		if err == nil {
			break
		}
		lastErr = err
	}
	if file == nil {
		return nil, fmt.Errorf("failed to open file: %w", lastErr)
	}
	log.Printf("Downloading file from path: %s", file.Name())
	defer file.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, file); err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return buf.Bytes(), nil
}

func (s *SFTPStorage) Delete(path string) error {
	client, err := s.connect()
	if err != nil {
		return err
	}

	fullPath := s.joinPath(s.basePath, path)
	return client.Remove(fullPath)
}

func (s *SFTPStorage) GeneratePath(filename string) string {
	now := time.Now()
	ext := filepath.Ext(filename)
	id := uuid.New().String()

	return fmt.Sprintf(
		"%d/%02d/%02d/%s%s",
		now.Year(),
		now.Month(),
		now.Day(),
		id,
		ext,
	)
}

// joinPath joins path components using forward slashes (SFTP standard)
func (s *SFTPStorage) joinPath(parts ...string) string {
	// Filter empty parts and trim leading/trailing slashes from middle parts
	cleanParts := make([]string, 0, len(parts))
	for i, part := range parts {
		if part == "" {
			continue
		}
		// For non-first parts, trim leading slashes to prevent absolute path override
		if i > 0 {
			part = strings.TrimPrefix(part, "/")
		}
		if part != "" {
			cleanParts = append(cleanParts, part)
		}
	}

	// Use path.Join for Unix-style paths (always forward slashes for SFTP)
	if len(cleanParts) == 0 {
		return ""
	}
	return path.Join(cleanParts...)
}

// dirPath returns the directory part of a path using forward slashes
func (s *SFTPStorage) dirPath(p string) string {
	dir := path.Dir(p)
	if dir == "." {
		return ""
	}
	return dir
}

// mkdirRecursive creates directories recursively, creating parent directories as needed
func (s *SFTPStorage) mkdirRecursive(client *sftp.Client, path string) error {
	if path == "" || path == "/" {
		return nil
	}

	// Check if directory already exists
	_, err := client.Stat(path)
	if err == nil {
		// Directory exists
		return nil
	}

	// Get parent directory
	parentPath := s.dirPath(path)

	// Recursively create parent directories
	if parentPath != "" && parentPath != "/" {
		if err := s.mkdirRecursive(client, parentPath); err != nil {
			// If parent creation fails, try to continue anyway (it might already exist)
			// We only care about creating our target directory
			if _, statErr := client.Stat(parentPath); statErr != nil {
				// Parent doesn't exist and we couldn't create it
				return fmt.Errorf("failed to create parent directory %s: %w", parentPath, err)
			}
		}
	}

	// Create this directory
	if err := client.Mkdir(path); err != nil {
		// If it already exists (race condition or permission issue on existing dir), that's fine
		if _, statErr := client.Stat(path); statErr != nil {
			// Directory really doesn't exist or we can't access it
			return fmt.Errorf("failed to create directory %s: %w", path, err)
		}
	}

	return nil
}

func (s *SFTPStorage) Close() error {
	hasClient := s.client != nil
	if hasClient {
		s.client.Close()
	}
	hasSSHClient := s.sshClient != nil
	if hasSSHClient {
		return s.sshClient.Close()
	}
	return nil
}
