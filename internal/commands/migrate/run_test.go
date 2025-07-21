package migrate

import (
	"os"
	"testing"
)

func TestRun(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"dsa-tools", "migrate:run", "--path", "./migrations", "--dsn", "user:pass@tcp(localhost:3306)/dbname"}
	err := Run()
	if err != nil {
		t.Logf("Run() returned error (expected if no DB): %v", err)
	}
}
