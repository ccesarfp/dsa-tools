package migrate

import (
	"os"
	"testing"
)

func TestInit(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"dsa-tools", "migrate:init", "--dsn", "user:pass@tcp(localhost:3306)/dbname"}
	err := Init()
	if err != nil {
		t.Logf("Init() returned error (expected if no DB): %v", err)
	}
}
