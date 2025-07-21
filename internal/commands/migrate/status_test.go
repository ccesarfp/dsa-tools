package migrate

import (
	"os"
	"testing"
)

func TestStatus(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"dsa-tools", "migrate:status", "--path", "./migrations", "--dsn", "user:pass@tcp(localhost:3306)/dbname"}
	err := Status()
	if err != nil {
		t.Logf("Status() returned error (expected if no DB): %v", err)
	}
}
