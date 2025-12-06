package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name        string
		setupEnv    func()
		cleanupEnv  func()
		wantErr     bool
		validateCfg func(*testing.T, *Config)
	}{
		{
			name: "load with defaults",
			setupEnv: func() {
				// Clear only relevant env vars to test defaults
				os.Unsetenv("DB_TYPE")
				os.Unsetenv("MONGODB_URI")
				os.Unsetenv("MONGODB_DATABASE")
				os.Unsetenv("POSTGRES_HOST")
				os.Unsetenv("POSTGRES_PORT")
				os.Unsetenv("POSTGRES_USER")
				os.Unsetenv("POSTGRES_PASSWORD")
				os.Unsetenv("POSTGRES_DATABASE")
				os.Unsetenv("POSTGRES_SSLMODE")
				os.Unsetenv("APP_PORT")
			},
			cleanupEnv: func() {
				// No cleanup needed
			},
			wantErr: false,
			validateCfg: func(t *testing.T, cfg *Config) {
				if cfg.DBType != "mongodb" {
					t.Errorf("expected default DBType 'mongodb', got '%s'", cfg.DBType)
				}
				if cfg.MongoURI != "mongodb://localhost:27017" {
					t.Errorf("expected default MongoURI, got '%s'", cfg.MongoURI)
				}
				if cfg.PostgresHost != "localhost" {
					t.Errorf("expected default PostgresHost, got '%s'", cfg.PostgresHost)
				}
			},
		},
		{
			name: "load with environment variables",
			setupEnv: func() {
				os.Setenv("DB_TYPE", "postgresql")
				os.Setenv("MONGODB_URI", "mongodb://custom:27017")
				os.Setenv("POSTGRES_HOST", "custom-host")
				os.Setenv("POSTGRES_PORT", "5433")
				os.Setenv("APP_PORT", "9090")
			},
			cleanupEnv: func() {
				os.Unsetenv("DB_TYPE")
				os.Unsetenv("MONGODB_URI")
				os.Unsetenv("POSTGRES_HOST")
				os.Unsetenv("POSTGRES_PORT")
				os.Unsetenv("APP_PORT")
			},
			wantErr: false,
			validateCfg: func(t *testing.T, cfg *Config) {
				if cfg.DBType != "postgresql" {
					t.Errorf("expected DBType 'postgresql', got '%s'", cfg.DBType)
				}
				if cfg.MongoURI != "mongodb://custom:27017" {
					t.Errorf("expected custom MongoURI, got '%s'", cfg.MongoURI)
				}
				if cfg.PostgresHost != "custom-host" {
					t.Errorf("expected custom PostgresHost, got '%s'", cfg.PostgresHost)
				}
				if cfg.PostgresPort != "5433" {
					t.Errorf("expected custom PostgresPort, got '%s'", cfg.PostgresPort)
				}
				if cfg.AppPort != "9090" {
					t.Errorf("expected custom AppPort, got '%s'", cfg.AppPort)
				}
			},
		},
		{
			name: "invalid DB_TYPE",
			setupEnv: func() {
				os.Setenv("DB_TYPE", "invalid-db")
			},
			cleanupEnv: func() {
				os.Unsetenv("DB_TYPE")
			},
			wantErr: true,
			validateCfg: func(t *testing.T, cfg *Config) {
				if cfg != nil {
					t.Errorf("expected nil config on error, got %+v", cfg)
				}
			},
		},
		{
			name: "valid mongodb type",
			setupEnv: func() {
				os.Setenv("DB_TYPE", "mongodb")
			},
			cleanupEnv: func() {
				os.Unsetenv("DB_TYPE")
			},
			wantErr: false,
			validateCfg: func(t *testing.T, cfg *Config) {
				if cfg.DBType != "mongodb" {
					t.Errorf("expected DBType 'mongodb', got '%s'", cfg.DBType)
				}
			},
		},
		{
			name: "valid postgresql type",
			setupEnv: func() {
				os.Setenv("DB_TYPE", "postgresql")
			},
			cleanupEnv: func() {
				os.Unsetenv("DB_TYPE")
			},
			wantErr: false,
			validateCfg: func(t *testing.T, cfg *Config) {
				if cfg.DBType != "postgresql" {
					t.Errorf("expected DBType 'postgresql', got '%s'", cfg.DBType)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			tt.setupEnv()

			// Execute
			cfg, err := Load()

			// Cleanup
			defer tt.cleanupEnv()

			// Validate error
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Validate config
			if !tt.wantErr && cfg != nil {
				tt.validateCfg(t, cfg)
			}
		})
	}
}

func TestGetPostgresDSN(t *testing.T) {
	tests := []struct {
		name     string
		config   *Config
		expected string
	}{
		{
			name: "default configuration",
			config: &Config{
				PostgresHost:     "localhost",
				PostgresPort:     "5432",
				PostgresUser:     "postgres",
				PostgresPassword: "postgres",
				PostgresDatabase: "blog_db",
				PostgresSSLMode:  "disable",
			},
			expected: "host=localhost port=5432 user=postgres password=postgres dbname=blog_db sslmode=disable",
		},
		{
			name: "custom configuration",
			config: &Config{
				PostgresHost:     "custom-host",
				PostgresPort:     "5433",
				PostgresUser:     "customuser",
				PostgresPassword: "custompass",
				PostgresDatabase: "customdb",
				PostgresSSLMode:  "require",
			},
			expected: "host=custom-host port=5433 user=customuser password=custompass dbname=customdb sslmode=require",
		},
		{
			name: "with special characters in password",
			config: &Config{
				PostgresHost:     "localhost",
				PostgresPort:     "5432",
				PostgresUser:     "user",
				PostgresPassword: "p@ssw0rd!",
				PostgresDatabase: "db",
				PostgresSSLMode:  "disable",
			},
			expected: "host=localhost port=5432 user=user password=p@ssw0rd! dbname=db sslmode=disable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.GetPostgresDSN()
			if got != tt.expected {
				t.Errorf("GetPostgresDSN() = %v, want %v", got, tt.expected)
			}
		})
	}
}
