package studioarchitect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

const (
	arquivoFatias  = "fatias.json"
	timeoutComando = 180 * time.Second
)

// comandoGate liga o ID de um check aos argumentos do comando go.
type comandoGate struct {
	id   string
	args []string
}

// comandosDaFatia lista os checks que rodam em todo o projeto (AC-GATE-001).
func comandosDaFatia() []comandoGate {
	return []comandoGate{
		{"go-vet", []string{"vet", "./..."}},
		{"go-test-race", []string{"test", "-race", "./..."}},
	}
}

// nomeFatiaValido aceita [a-z][a-z0-9_]*.
func nomeFatiaValido(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		letra := r >= 'a' && r <= 'z'
		resto := r >= '0' && r <= '9' || r == '_'
		if !letra && !(i > 0 && resto) {
			return false
		}
	}
	return true
}

// rodarCheck roda um comando go com prazo e traduz o resultado em um Check.
func rodarCheck(ctx context.Context, deps Deps, dest, id string, args []string) Check {
	ctx, cancel := context.WithTimeout(ctx, timeoutComando)
	defer cancel()
	s, err := deps.exec()(ctx, dest, "go", args...)
	switch {
	case err != nil:
		return Check{ID: id, Status: statusReprovado, Detalhe: err.Error()}
	case s.Codigo != 0:
		return Check{ID: id, Status: statusReprovado, Detalhe: fmt.Sprintf("exit %d: %s", s.Codigo, s.Texto)}
	}
	return Check{ID: id, Status: statusAprovado}
}

// checarArch roda o arch_test.go do projeto (AC-ARCH-001). Sem o arquivo, reprova.
func checarArch(ctx context.Context, deps Deps, dest string) Check {
	if !existe(dest, "arch_test.go") {
		return Check{ID: "arch-vsa", Status: statusReprovado, Detalhe: "arch_test.go ausente"}
	}
	return rodarCheck(ctx, deps, dest, "arch-vsa", []string{"test", "-count=1", "-run", "TestVSAArchitecture", "."})
}

// ValidarFatia é o gate do nó n04. Roda go vet, go test -race e o arch_test em dest,
// grava o resultado em fatias.json e devolve ErrFatiaReprovada se algum check falhar.
func ValidarFatia(ctx context.Context, dest, dominio string, deps Deps) (RegistroFatia, error) {
	if !nomeFatiaValido(dominio) {
		return RegistroFatia{}, fmt.Errorf("%w: %q", ErrFatiaInvalida, dominio)
	}
	if !existe(dest, "internal/"+dominio) {
		return RegistroFatia{}, fmt.Errorf("%w: internal/%s", ErrFatiaInexistente, dominio)
	}
	reg := RegistroFatia{Dominio: dominio, Status: statusAprovado, Timestamp: deps.agora().UTC().Format(time.RFC3339)}
	for _, c := range comandosDaFatia() {
		reg.Checks = append(reg.Checks, rodarCheck(ctx, deps, dest, c.id, c.args))
	}
	reg.Checks = append(reg.Checks, checarArch(ctx, deps, dest))
	for _, c := range reg.Checks {
		if c.Status != statusAprovado {
			reg.Status = statusReprovado
		}
	}
	if err := registrarFatia(dest, reg); err != nil {
		return RegistroFatia{}, err
	}
	if reg.Status != statusAprovado {
		return reg, fmt.Errorf("%w: %s", ErrFatiaReprovada, dominio)
	}
	return reg, nil
}

// registrarFatia grava reg em fatias.json, sem apagar as outras fatias.
// Um fatias.json que não é JSON válido nunca é sobrescrito.
func registrarFatia(dest string, reg RegistroFatia) error {
	var arq ArquivoFatias
	raw, err := lerDentro(dest, arquivoFatias)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &arq); err != nil {
			return fmt.Errorf("studioarchitect: %s inválido: %w", arquivoFatias, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	arq.Fatias = substituirOuAnexar(arq.Fatias, reg)
	return gravarJSON(dest, arquivoFatias, arq)
}

// substituirOuAnexar troca o registro da mesma fatia ou anexa um novo.
func substituirOuAnexar(lista []RegistroFatia, reg RegistroFatia) []RegistroFatia {
	for i := range lista {
		if lista[i].Dominio == reg.Dominio {
			lista[i] = reg
			return lista
		}
	}
	return append(lista, reg)
}
