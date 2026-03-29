package config

import (
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/viper"
	"github.com/franszhafran/lkc-back-end/lib/commons"
	"github.com/franszhafran/lkc-back-end/lib/database"
	"gorm.io/gorm/logger"
)

var AppConfig Config

type Config struct {
	Port              int    `json:"APP_PORT"`
	Env               string `json:"APP_ENV"`
	Debug             bool   `json:"APP_DEBUG"`
	WhitelistedOrigin string `json:"WHITELISTED_ORIGIN"`

	// PostgreSQL config
	PostgresHost            string `json:"POSTGRES_HOST"`
	PostgresPort            int    `json:"POSTGRES_PORT"`
	PostgresUser            string `json:"POSTGRES_USER"`
	PostgresPassword        string `json:"POSTGRES_PASSWORD"`
	PostgresDBName          string `json:"POSTGRES_DB_NAME"`
	PostgresSSLMode         string `json:"POSTGRES_SSL_MODE"`
	PostgresMaxIdleConns    int    `json:"POSTGRES_MAX_IDLE_CONNS"`
	PostgresMaxOpenConns    int    `json:"POSTGRES_MAX_OPEN_CONNS"`
	PostgresConnMaxLifetime int    `json:"POSTGRES_CONN_MAX_LIFETIME"` // minutes

	database.CacheConfig

	// Redis config values
	RedisExpiry int `json:"REDIS_EXPIRY"`

	ServiceAuthorizationKey string `json:"SERVICE_AUTHORIZATION_KEY"`

	// JWT config (for GoAuthentik validation)
	JWTSecretKey string `json:"JWT_SECRET_KEY"`
	JWTIssuer    string `json:"JWT_ISSUER"`
	JWTAudience  string `json:"JWT_AUDIENCE"`

	// Storage config (NAS/SFTP)
	StorageType    string `json:"STORAGE_TYPE"` // "local", "nas", "sftp"
	StoragePath    string `json:"STORAGE_PATH"`
	SFTPHost       string `json:"SFTP_HOST"`
	SFTPPort       int    `json:"SFTP_PORT"`
	SFTPUser       string `json:"SFTP_USER"`
	SFTPPassword   string `json:"SFTP_PASSWORD"`
	SFTPPrivateKey string `json:"SFTP_PRIVATE_KEY"`
	MaxUploadSize  int64  `json:"MAX_UPLOAD_SIZE"` // in MB

	// RabbitMQ config
	RabbitMQURL      string `json:"RABBITMQ_URL"`
	RabbitMQQueue    string `json:"RABBITMQ_QUEUE"`
	RabbitMQExchange string `json:"RABBITMQ_EXCHANGE"`

	// External AI Service config
	AIServiceURL string `json:"AI_SERVICE_URL"`
	AIServiceKey string `json:"AI_SERVICE_KEY"`

	// Worker mode
	WorkerMode    bool `json:"WORKER_MODE"`
	WorkerThreads int  `json:"WORKER_THREADS"`

	// OpenTelemetry config
	OtelEnabled               bool   `json:"OTEL_ENABLED"`
	OtelServiceName           string `json:"OTEL_SERVICE_NAME"`
	OtelServiceVersion        string `json:"OTEL_SERVICE_VERSION"`
	OtelExporterOtlpEndpoint  string `json:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	OtelExporterOtlpProtocol  string `json:"OTEL_EXPORTER_OTLP_PROTOCOL"`
	OtelTracesSampler         string `json:"OTEL_TRACES_SAMPLER"`
}

func InitializeAppConfig() error {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("..")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../config")
	viper.AddConfigPath("../../config")
	viper.AllowEmptyEnv(false)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		// Continue with environment variables
	}

	AppConfig.Port = viper.GetInt("APP_PORT")
	if AppConfig.Port == 0 {
		return errors.Wrap(commons.ErrInvalidEnv, "empty APP_PORT")
	}

	isValidPort := AppConfig.Port >= 1 && AppConfig.Port <= 65535
	if !isValidPort {
		return errors.Wrap(commons.ErrInvalidEnv, "invalid PORT number")
	}

	AppConfig.Debug = viper.GetBool("APP_DEBUG")

	AppConfig.WhitelistedOrigin = strings.TrimSpace(viper.GetString("WHITELISTED_ORIGIN"))
	if AppConfig.WhitelistedOrigin == "" {
		AppConfig.WhitelistedOrigin = "*"
	}

	AppConfig.Env = strings.TrimSpace(viper.GetString("APP_ENV"))
	if AppConfig.Env == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty APP_ENV")
	}

	// Load PostgreSQL config values
	AppConfig.PostgresHost = strings.TrimSpace(viper.GetString("POSTGRES_HOST"))
	if AppConfig.PostgresHost == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty POSTGRES_HOST")
	}

	AppConfig.PostgresPort = viper.GetInt("POSTGRES_PORT")
	if AppConfig.PostgresPort == 0 {
		AppConfig.PostgresPort = 5432
	}

	AppConfig.PostgresUser = strings.TrimSpace(viper.GetString("POSTGRES_USER"))
	if AppConfig.PostgresUser == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty POSTGRES_USER")
	}

	AppConfig.PostgresPassword = strings.TrimSpace(viper.GetString("POSTGRES_PASSWORD"))
	if AppConfig.PostgresPassword == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty POSTGRES_PASSWORD")
	}

	AppConfig.PostgresDBName = strings.TrimSpace(viper.GetString("POSTGRES_DB_NAME"))
	if AppConfig.PostgresDBName == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty POSTGRES_DB_NAME")
	}

	AppConfig.PostgresSSLMode = strings.TrimSpace(viper.GetString("POSTGRES_SSL_MODE"))
	if AppConfig.PostgresSSLMode == "" {
		AppConfig.PostgresSSLMode = "disable"
	}

	AppConfig.PostgresMaxIdleConns = viper.GetInt("POSTGRES_MAX_IDLE_CONNS")
	if AppConfig.PostgresMaxIdleConns == 0 {
		AppConfig.PostgresMaxIdleConns = 10
	}

	AppConfig.PostgresMaxOpenConns = viper.GetInt("POSTGRES_MAX_OPEN_CONNS")
	if AppConfig.PostgresMaxOpenConns == 0 {
		AppConfig.PostgresMaxOpenConns = 100
	}

	AppConfig.PostgresConnMaxLifetime = viper.GetInt("POSTGRES_CONN_MAX_LIFETIME")
	if AppConfig.PostgresConnMaxLifetime == 0 {
		AppConfig.PostgresConnMaxLifetime = 60
	}

	// Load Redis config values
	AppConfig.RedisMasterHost = strings.TrimSpace(viper.GetString("REDIS_MASTER_HOST"))
	if AppConfig.RedisMasterHost == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty REDIS_MASTER_HOST")
	}

	redisMasterPort := viper.GetInt("REDIS_MASTER_PORT")
	if redisMasterPort == 0 {
		return errors.Wrap(commons.ErrInvalidEnv, "empty REDIS_MASTER_PORT")
	}
	AppConfig.RedisMasterPort = redisMasterPort

	AppConfig.RedisMasterPass = strings.TrimSpace(viper.GetString("REDIS_MASTER_PASSWORD"))

	AppConfig.RedisSlaveHost = strings.TrimSpace(viper.GetString("REDIS_SLAVE_HOST"))
	if AppConfig.RedisSlaveHost == "" {
		AppConfig.RedisSlaveHost = AppConfig.RedisMasterHost
	}

	redisSlavePort := viper.GetInt("REDIS_SLAVE_PORT")
	if redisSlavePort == 0 {
		redisSlavePort = redisMasterPort
	}
	AppConfig.RedisSlavePort = redisSlavePort

	AppConfig.RedisSlavePass = strings.TrimSpace(viper.GetString("REDIS_SLAVE_PASSWORD"))

	AppConfig.RedisIndex = viper.GetInt("REDIS_INDEX")
	AppConfig.RedisExpiry = viper.GetInt("REDIS_EXPIRY")
	if AppConfig.RedisExpiry == 0 {
		AppConfig.RedisExpiry = 3600
	}

	// Load JWT config
	AppConfig.JWTSecretKey = strings.TrimSpace(viper.GetString("JWT_SECRET_KEY"))
	if AppConfig.JWTSecretKey == "" {
		return errors.Wrap(commons.ErrInvalidEnv, "empty JWT_SECRET_KEY")
	}

	AppConfig.JWTIssuer = strings.TrimSpace(viper.GetString("JWT_ISSUER"))
	AppConfig.JWTAudience = strings.TrimSpace(viper.GetString("JWT_AUDIENCE"))

	// Load Storage config
	AppConfig.StorageType = strings.TrimSpace(viper.GetString("STORAGE_TYPE"))
	if AppConfig.StorageType == "" {
		AppConfig.StorageType = "local"
	}

	AppConfig.StoragePath = strings.TrimSpace(viper.GetString("STORAGE_PATH"))
	if AppConfig.StoragePath == "" {
		AppConfig.StoragePath = "./uploads"
	}

	AppConfig.SFTPHost = strings.TrimSpace(viper.GetString("SFTP_HOST"))
	AppConfig.SFTPPort = viper.GetInt("SFTP_PORT")
	if AppConfig.SFTPPort == 0 {
		AppConfig.SFTPPort = 22
	}
	AppConfig.SFTPUser = strings.TrimSpace(viper.GetString("SFTP_USER"))
	AppConfig.SFTPPassword = strings.TrimSpace(viper.GetString("SFTP_PASSWORD"))
	AppConfig.SFTPPrivateKey = strings.TrimSpace(viper.GetString("SFTP_PRIVATE_KEY"))

	AppConfig.MaxUploadSize = viper.GetInt64("MAX_UPLOAD_SIZE")
	if AppConfig.MaxUploadSize == 0 {
		AppConfig.MaxUploadSize = 100 // 100 MB
	}

	// Load RabbitMQ config
	AppConfig.RabbitMQURL = strings.TrimSpace(viper.GetString("RABBITMQ_URL"))
	AppConfig.RabbitMQQueue = strings.TrimSpace(viper.GetString("RABBITMQ_QUEUE"))
	if AppConfig.RabbitMQQueue == "" {
		AppConfig.RabbitMQQueue = "document_processing"
	}
	AppConfig.RabbitMQExchange = strings.TrimSpace(viper.GetString("RABBITMQ_EXCHANGE"))
	if AppConfig.RabbitMQExchange == "" {
		AppConfig.RabbitMQExchange = "lkc"
	}

	// Load AI Service config
	AppConfig.AIServiceURL = strings.TrimSpace(viper.GetString("AI_SERVICE_URL"))
	AppConfig.AIServiceKey = strings.TrimSpace(viper.GetString("AI_SERVICE_KEY"))

	// Load Worker config
	AppConfig.WorkerMode = viper.GetBool("WORKER_MODE")
	AppConfig.WorkerThreads = viper.GetInt("WORKER_THREADS")
	if AppConfig.WorkerThreads == 0 {
		AppConfig.WorkerThreads = 4
	}

	AppConfig.ServiceAuthorizationKey = strings.TrimSpace(viper.GetString("SERVICE_AUTHORIZATION_KEY"))

	// Load OpenTelemetry config
	AppConfig.OtelEnabled = viper.GetBool("OTEL_ENABLED")
	AppConfig.OtelServiceName = strings.TrimSpace(viper.GetString("OTEL_SERVICE_NAME"))
	if AppConfig.OtelServiceName == "" {
		AppConfig.OtelServiceName = "lkc-dashboard"
	}
	AppConfig.OtelServiceVersion = strings.TrimSpace(viper.GetString("OTEL_SERVICE_VERSION"))
	if AppConfig.OtelServiceVersion == "" {
		AppConfig.OtelServiceVersion = "1.0.0"
	}
	AppConfig.OtelExporterOtlpEndpoint = strings.TrimSpace(viper.GetString("OTEL_EXPORTER_OTLP_ENDPOINT"))
	if AppConfig.OtelExporterOtlpEndpoint == "" {
		AppConfig.OtelExporterOtlpEndpoint = "http://localhost:4318"
	}
	AppConfig.OtelExporterOtlpProtocol = strings.TrimSpace(viper.GetString("OTEL_EXPORTER_OTLP_PROTOCOL"))
	if AppConfig.OtelExporterOtlpProtocol == "" {
		AppConfig.OtelExporterOtlpProtocol = "http/protobuf"
	}
	AppConfig.OtelTracesSampler = strings.TrimSpace(viper.GetString("OTEL_TRACES_SAMPLER"))
	if AppConfig.OtelTracesSampler == "" {
		AppConfig.OtelTracesSampler = "always_on"
	}

	return nil
}

func GetPostgresConfig() database.PostgresConfig {
	logLevel := logger.Silent
	if AppConfig.Debug {
		logLevel = logger.Info
	}

	return database.PostgresConfig{
		Host:            AppConfig.PostgresHost,
		Port:            AppConfig.PostgresPort,
		User:            AppConfig.PostgresUser,
		Password:        AppConfig.PostgresPassword,
		DBName:          AppConfig.PostgresDBName,
		SSLMode:         AppConfig.PostgresSSLMode,
		MaxIdleConns:    AppConfig.PostgresMaxIdleConns,
		MaxOpenConns:    AppConfig.PostgresMaxOpenConns,
		ConnMaxLifetime: time.Duration(AppConfig.PostgresConnMaxLifetime) * time.Minute,
		LogLevel:        logLevel,
	}
}

func GetCacheConfig() database.CacheConfig {
	return database.CacheConfig{
		RedisMasterHost: AppConfig.RedisMasterHost,
		RedisMasterPort: AppConfig.RedisMasterPort,
		RedisMasterPass: AppConfig.RedisMasterPass,
		RedisSlaveHost:  AppConfig.RedisSlaveHost,
		RedisSlavePort:  AppConfig.RedisSlavePort,
		RedisSlavePass:  AppConfig.RedisSlavePass,
		RedisIndex:      AppConfig.RedisIndex,
	}
}
