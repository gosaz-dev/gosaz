package config

import (
	"testing"

	"github.com/spf13/viper"
)

// Regression for #618: an empty config and NewConfig defaults must report the
// same max_idle_conns value.
func TestMaxIdleConnsDefaultIsConsistent(t *testing.T) {
	fromSettings := LoadSettings(&Config{Viper: viper.New()}).Database.MaxIdleConns
	fromPool := NewConfig().GetPoolConfig().MaxIdleConns

	if fromSettings != fromPool {
		t.Fatalf("LoadSettings MaxIdleConns = %d, NewConfig().GetPoolConfig() MaxIdleConns = %d; both must use the same default", fromSettings, fromPool)
	}
	if fromSettings != 10 {
		t.Fatalf("MaxIdleConns = %d, want 10", fromSettings)
	}
}
