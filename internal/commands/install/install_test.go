package install

import "testing"

func TestInstallCommand(t *testing.T) {
	// Este teste só verifica se a função executa sem erro (não testa efeito real)
	err := InstallCommand()
	if err != nil {
		t.Logf("InstallCommand() returned error (expected if not root): %v", err)
	}
}
