package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Environments struct {
	Server      ServerConfig
	Firecracker FirecrackerConfig
	Logging     LoggingConfig
	Integration IntegrationConfig
}

type ServerConfig struct {
	Host            string
	Port            string
	ShutdownTimeout time.Duration
}

type FirecrackerConfig struct {
	BinaryPath string
	SocketDir  string
	MaxVMs     int
}

type LoggingConfig struct {
	Level  string
	Format string
}

type IntegrationConfig struct {
	WorkspaceEngineURL string
}

// LoadEnvironments load env from .env file and system with validation
func LoadEnvironments() (Environments, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	// Parse shutdown timeout
	shutdownTimeout := 30 * time.Second
	if timeoutStr := GetENV("SHUTDOWN_TIMEOUT_SECONDS"); timeoutStr != "" {
		if seconds, err := strconv.Atoi(timeoutStr); err == nil {
			shutdownTimeout = time.Duration(seconds) * time.Second
		}
	}

	// Parse max VMs
	maxVMs := 10 // default
	if maxVMsStr := GetENV("MAX_VMS_PER_NODE"); maxVMsStr != "" {
		if parsed, err := strconv.Atoi(maxVMsStr); err == nil && parsed > 0 {
			maxVMs = parsed
		}
	}

	envs := Environments{
		Server: ServerConfig{
			Host:            GetENV("SERVER_HOST", "0.0.0.0"),
			Port:            GetENV("HTTP_PORT", "8081"),
			ShutdownTimeout: shutdownTimeout,
		},
		Firecracker: FirecrackerConfig{
			BinaryPath: GetENV("FIRECRACKER_BINARY_PATH"),
			SocketDir:  GetENV("FIRECRACKER_SOCKET_DIR", "/tmp/firecracker-sockets"),
			MaxVMs:     maxVMs,
		},
		Logging: LoggingConfig{
			Level:  strings.ToUpper(GetENV("LOG_LEVEL", "INFO")),
			Format: GetENV("LOG_FORMAT", "json"),
		},
		Integration: IntegrationConfig{
			WorkspaceEngineURL: GetENV("WORKSPACE_ENGINE_URL"),
		},
	}

	// Validate required configurations
	if err := envs.Validate(); err != nil {
		return envs, err
	}

	return envs, nil
}

// Validate checks if all required configurations are present and valid
func (e *Environments) Validate() error {
	var missingConfigs []string
	var warnings []string

	// FIRECRACKER_BINARY_PATH - warn if missing but don't fail (for development)
	if e.Firecracker.BinaryPath == "" {
		warnings = append(warnings, "FIRECRACKER_BINARY_PATH not set - VM operations will not be available")
	}

	// Required: LOG_LEVEL (must be valid)
	validLogLevels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	if !contains(validLogLevels, e.Logging.Level) {
		return fmt.Errorf("invalid LOG_LEVEL '%s', must be one of: %s", 
			e.Logging.Level, strings.Join(validLogLevels, ", "))
	}

	// Required: HTTP_PORT (must be valid port number)
	if port, err := strconv.Atoi(e.Server.Port); err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid HTTP_PORT '%s', must be a valid port number (1-65535)", e.Server.Port)
	}

	// Required: MAX_VMS_PER_NODE (must be positive)
	if e.Firecracker.MaxVMs < 1 {
		return fmt.Errorf("invalid MAX_VMS_PER_NODE '%d', must be greater than 0", e.Firecracker.MaxVMs)
	}

	// Log warnings
	for _, warning := range warnings {
		log.Printf("WARNING: %s", warning)
	}

	if len(missingConfigs) > 0 {
		return fmt.Errorf("missing required configuration(s): %s", strings.Join(missingConfigs, ", "))
	}

	return nil
}

// GetENV get environment variable or fallback to default value
func GetENV(key string, defaultValue ...string) string {
	value, exists := os.LookupEnv(key)
	if exists && value != "" {
		return value
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return ""
}

// LogConfig logs the configuration at startup (excluding sensitive values)
func (e *Environments) LogConfig() {
	log.Println("=== VM Node Agent Configuration ===")
	log.Printf("Server Host: %s", e.Server.Host)
	log.Printf("Server Port: %s", e.Server.Port)
	log.Printf("Shutdown Timeout: %v", e.Server.ShutdownTimeout)
	log.Printf("Firecracker Binary: %s", e.Firecracker.BinaryPath)
	log.Printf("Firecracker Socket Dir: %s", e.Firecracker.SocketDir)
	log.Printf("Max VMs Per Node: %d", e.Firecracker.MaxVMs)
	log.Printf("Log Level: %s", e.Logging.Level)
	log.Printf("Log Format: %s", e.Logging.Format)
	if e.Integration.WorkspaceEngineURL != "" {
		log.Printf("Workspace Engine URL: %s", e.Integration.WorkspaceEngineURL)
	}
	log.Println("===================================")
}

// contains checks if a string slice contains a specific string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
