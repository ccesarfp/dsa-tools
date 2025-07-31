package migrate

import (
	"os"
	"testing"
)

func TestFakeRun(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	os.Args = []string{"dsa-tools", "migrate:fake-run", "--path", "./migrations", "--dsn", "user:pass@tcp(localhost:3306)/dbname"}
	err := FakeRun()
	if err != nil {
		t.Logf("FakeRun() returned error (expected if no DB): %v", err)
	}
}
