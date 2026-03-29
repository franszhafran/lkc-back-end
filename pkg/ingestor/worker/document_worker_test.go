package worker

import (
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/franszhafran/lkc-back-end/lib/events"
	"github.com/franszhafran/lkc-back-end/lib/models"
	"github.com/franszhafran/lkc-back-end/lib/providers"
	"github.com/franszhafran/lkc-back-end/lib/testutil"
)

// Mock storage provider for testing
type MockStorageProvider struct {
	files map[string][]byte
}

func NewMockStorageProvider() *MockStorageProvider {
	return &MockStorageProvider{
		files: make(map[string][]byte),
	}
}

func (m *MockStorageProvider) Upload(fileHeader *multipart.FileHeader) (string, error) {
	return "", nil
}

func (m *MockStorageProvider) Download(path string) ([]byte, error) {
	// Return mock file data
	if data, ok := m.files[path]; ok {
		return data, nil
	}
	return []byte("mock file content"), nil
}

func (m *MockStorageProvider) Delete(path string) error {
	return nil
}

func (m *MockStorageProvider) GeneratePath(filename string) string {
	return ""
}

func TestDocumentWorker_ProcessDocument_Success(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Setup mock AI service
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request is multipart/form-data
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data")

		// Parse multipart form
		err := r.ParseMultipartForm(32 << 20)
		require.NoError(t, err)

		// Verify required fields are present
		assert.NotEmpty(t, r.FormValue("user_id"))
		assert.NotEmpty(t, r.FormValue("document_id"))
		assert.NotEmpty(t, r.FormValue("is_public"))

		// Verify file is present
		_, _, err = r.FormFile("file")
		assert.NoError(t, err)

		// Return success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"success": true, "message": "Document processed successfully"}`)
	}))
	defer mockServer.Close()

	// Create mock event publisher
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)
	eventPublisher := events.NewDocumentEventPublisher(redisClient)

	// Create mock storage provider
	mockStorage := NewMockStorageProvider()

	// Create LLM client pointing to mock server
	llmClient := providers.NewLLMServiceClient(mockServer.URL, "test-key")

	worker := NewDocumentWorker(db, eventPublisher, mockStorage, llmClient)

	// Create test document
	userID := uuid.New()
	document := testutil.NewTestDocument(userID)
	err = db.Create(document).Error
	require.NoError(t, err)

	// Process document
	err = worker.ProcessDocument(document.ID)
	assert.NoError(t, err)

	// Verify document status updated
	var updated models.Document
	err = db.Where("id = ?", document.ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.DocumentStatusReady, updated.Status)
	assert.Nil(t, updated.ErrorMessage)
}

func TestDocumentWorker_ProcessDocument_AIServiceFails(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Setup mock AI service that fails
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("AI service error"))
	}))
	defer mockServer.Close()

	// Create mock event publisher
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)
	eventPublisher := events.NewDocumentEventPublisher(redisClient)

	// Create mock storage provider
	mockStorage := NewMockStorageProvider()

	// Create LLM client pointing to mock server
	llmClient := providers.NewLLMServiceClient(mockServer.URL, "test-key")

	worker := NewDocumentWorker(db, eventPublisher, mockStorage, llmClient)

	// Create test document
	userID := uuid.New()
	document := testutil.NewTestDocument(userID)
	err = db.Create(document).Error
	require.NoError(t, err)

	// Process document
	err = worker.ProcessDocument(document.ID)
	assert.Error(t, err)

	// Verify document status updated to failed
	var updated models.Document
	err = db.Where("id = ?", document.ID).First(&updated).Error
	assert.NoError(t, err)
	assert.Equal(t, models.DocumentStatusFailed, updated.Status)
	assert.NotNil(t, updated.ErrorMessage)
}

func TestDocumentWorker_ProcessDocument_DocumentNotFound(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Create mock event publisher
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)
	eventPublisher := events.NewDocumentEventPublisher(redisClient)

	// Create mock storage provider
	mockStorage := NewMockStorageProvider()

	// Create LLM client
	llmClient := providers.NewLLMServiceClient("http://localhost:8080", "test-key")

	worker := NewDocumentWorker(db, eventPublisher, mockStorage, llmClient)

	// Try to process non-existent document
	nonExistentID := uuid.New()
	err = worker.ProcessDocument(nonExistentID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get document")
}

func TestDocumentWorker_ProcessDocument_WithDocument(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Setup mock AI service
	var receivedFormValues map[string]string
	var receivedFile bool
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Parse multipart form
		err := r.ParseMultipartForm(32 << 20)
		require.NoError(t, err)

		// Capture form values
		receivedFormValues = make(map[string]string)
		receivedFormValues["user_id"] = r.FormValue("user_id")
		receivedFormValues["document_id"] = r.FormValue("document_id")
		receivedFormValues["is_public"] = r.FormValue("is_public")

		// Check if file was received
		_, _, err = r.FormFile("file")
		receivedFile = (err == nil)

		// Return success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"success": true, "message": "Document processed successfully"}`)
	}))
	defer mockServer.Close()

	// Create mock event publisher
	redisClient, err := testutil.InitializeCacheTest()
	require.NoError(t, err)
	eventPublisher := events.NewDocumentEventPublisher(redisClient)

	// Create mock storage provider
	mockStorage := NewMockStorageProvider()

	// Create LLM client pointing to mock server
	llmClient := providers.NewLLMServiceClient(mockServer.URL, "test-key")

	worker := NewDocumentWorker(db, eventPublisher, mockStorage, llmClient)

	// Create test document
	userID := uuid.New()
	document := testutil.NewTestDocument(userID)
	err = db.Create(document).Error
	require.NoError(t, err)

	// Process document
	err = worker.ProcessDocument(document.ID)
	assert.NoError(t, err)

	// Verify form data was sent to AI service
	assert.NotNil(t, receivedFormValues)
	assert.NotEmpty(t, receivedFormValues["user_id"])
	assert.NotEmpty(t, receivedFormValues["document_id"])
	assert.NotEmpty(t, receivedFormValues["is_public"])
	assert.True(t, receivedFile)
}

