package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

type escritorQuebrado struct{}

func (escritorQuebrado) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }

func TestStudioArchitectSaidaJSONFalhaNoEscritor(t *testing.T) {
	code := cmdStudioArchitect(context.Background(),
		[]string{"classificar", "--slug", "agenda", "--porte", string(studioarchitect.PorteMicro), "--dest", t.TempDir(), "--json"},
		Deps{Stdout: escritorQuebrado{}, Stderr: escritorQuebrado{}})
	if code != 1 {
		t.Fatalf("falha de escrita deve sair com 1, obteve %d", code)
	}
}

func TestStudioArchitectFlagInvalidaSaiComDois(t *testing.T) {
	for _, sub := range []string{"classificar", "especificacao", "fundacao", "fatia", "gate", "empacotar"} {
		if code, _, _ := rodarSA(t, nil, sub, "--bandeira-inexistente"); code != 2 {
			t.Fatalf("%s: flag inválida deve sair com 2, obteve %d", sub, code)
		}
	}
}

func TestStudioArchitectGateEmpacotarFalhaComArquivoObrigatorioAusente(t *testing.T) {
	dest := projetoCompletoSA(t)
	if err := os.Remove(filepath.Join(dest, "build.sh")); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := rodarSA(t, depsFalsasSA(t, 200), "gate", "--slug", "agenda", "--dest", dest, "--sem-visual", "x", "--empacotar")
	if code != 1 {
		t.Fatalf("pacote incompleto deve sair com 1, obteve %d (%s)", code, errOut)
	}
}

func TestStudioArchitectUsoCitaOsPortesDoMotor(t *testing.T) {
	_, _, errOut := rodarSA(t, nil)
	for _, p := range []studioarchitect.Porte{studioarchitect.PorteMicro, studioarchitect.PorteMedio, studioarchitect.PorteMacro} {
		if !strings.Contains(errOut, string(p)) {
			t.Fatalf("a ajuda deve citar o porte %s", p)
		}
	}
}
