package interfaces

import (
	"mongo-db/internal/config"
	"testing"
)

func TestNewRepositoryFactory(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr bool
	}{
		{
			name: "mongodb factory (not registered in test)",
			cfg: &config.Config{
				DBType: "mongodb",
			},
			wantErr: true, // Will fail because factory not registered in test context
		},
		{
			name: "postgresql factory (not registered in test)",
			cfg: &config.Config{
				DBType: "postgresql",
			},
			wantErr: true, // Will fail because factory not registered in test context
		},
		{
			name: "unsupported database type",
			cfg: &config.Config{
				DBType: "invalid",
			},
			wantErr: true,
		},
		{
			name: "empty database type",
			cfg: &config.Config{
				DBType: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory, err := NewRepositoryFactory(tt.cfg)

			if (err != nil) != tt.wantErr {
				t.Errorf("NewRepositoryFactory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if factory == nil {
					t.Error("NewRepositoryFactory() returned nil factory, expected non-nil")
				}
			} else {
				if err != ErrUnsupportedDatabase {
					t.Errorf("NewRepositoryFactory() error = %v, expected ErrUnsupportedDatabase", err)
				}
			}
		})
	}
}
