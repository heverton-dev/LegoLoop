package browser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestListarPerfisOrdenadoEDeterministico(t *testing.T) {
	dir := t.TempDir()
	localState := `{
		"profile": {
			"info_cache": {
				"Profile 4": {"name": "Claudia", "user_name": "claudia@exemplo.com"},
				"Default": {"name": "Ana", "user_name": "ana@exemplo.com"},
				"Profile 2": {"name": "Bruno", "user_name": "bruno@exemplo.com"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(dir, "Local State"), []byte(localState), 0o600); err != nil {
		t.Fatal(err)
	}

	perfis, err := ListarPerfis(dir)
	if err != nil {
		t.Fatalf("ListarPerfis falhou: %v", err)
	}
	if len(perfis) != 3 {
		t.Fatalf("esperado 3 perfis, obtido %d", len(perfis))
	}
	if perfis[0].Nome != "Ana" || perfis[0].Diretorio != "Default" || perfis[0].Email != "ana@exemplo.com" {
		t.Fatalf("primeiro perfil inesperado: %+v", perfis[0])
	}
	if perfis[1].Nome != "Bruno" || perfis[1].Diretorio != "Profile 2" {
		t.Fatalf("segundo perfil inesperado: %+v", perfis[1])
	}
	if perfis[2].Nome != "Claudia" || perfis[2].Diretorio != "Profile 4" {
		t.Fatalf("terceiro perfil inesperado: %+v", perfis[2])
	}
}

func TestListarPerfisSemLocalStateRetornaVazio(t *testing.T) {
	perfis, err := ListarPerfis(t.TempDir())
	if err != nil {
		t.Fatalf("esperado nil quando Local State ausente, obtido: %v", err)
	}
	if len(perfis) != 0 {
		t.Fatalf("esperado lista vazia, obtido %d", len(perfis))
	}
}

func TestListarPerfisJSONInvalidoRetornaErro(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Local State"), []byte("{invalido"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ListarPerfis(dir); err == nil {
		t.Fatalf("esperado erro para Local State corrompido")
	}
}

func TestSelecionarECarregarEstado(t *testing.T) {
	home := t.TempDir()
	perfilDir := filepath.Join(home, ".chrome-automation-profile")
	if err := os.MkdirAll(perfilDir, 0o755); err != nil {
		t.Fatal(err)
	}
	localState := `{
		"profile": {
			"info_cache": {
				"Profile 4": {"name": "Claudia", "user_name": "claudia@exemplo.com"},
				"Default": {"name": "Padrao", "user_name": "padrao@exemplo.com"}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(perfilDir, "Local State"), []byte(localState), 0o600); err != nil {
		t.Fatal(err)
	}

	estadoInicial, err := CarregarEstado(home)
	if err != nil {
		t.Fatalf("CarregarEstado sem arquivo falhou: %v", err)
	}
	if estadoInicial.PerfilDiretorio != "" || estadoInicial.Porta != PortaPadrao {
		t.Fatalf("estado inicial inesperado: %+v", estadoInicial)
	}

	// Selecao por nome (case-insensitive)
	perfil, estado, err := SelecionarPerfil(home, perfilDir, "claudia")
	if err != nil {
		t.Fatalf("SelecionarPerfil por nome falhou: %v", err)
	}
	if perfil.Diretorio != "Profile 4" || !perfil.Ativo {
		t.Fatalf("perfil selecionado inesperado: %+v", perfil)
	}
	if estado.SchemaVersion != SchemaEstadoNavegador || estado.PerfilDiretorio != "Profile 4" || estado.PerfilNome != "Claudia" {
		t.Fatalf("estado salvo inesperado: %+v", estado)
	}

	carregado, err := CarregarEstado(home)
	if err != nil {
		t.Fatalf("CarregarEstado apos salvar falhou: %v", err)
	}
	if carregado.PerfilDiretorio != "Profile 4" || carregado.PerfilNome != "Claudia" || carregado.AtualizadoEm == "" {
		t.Fatalf("estado carregado inesperado: %+v", carregado)
	}

	// Selecao por e-mail
	perfilEmail, _, err := SelecionarPerfil(home, perfilDir, "PADRAO@EXEMPLO.COM")
	if err != nil || perfilEmail.Diretorio != "Default" {
		t.Fatalf("SelecionarPerfil por email falhou: perfil=%+v err=%v", perfilEmail, err)
	}

	// Selecao por diretorio interno
	perfilDirSel, _, err := SelecionarPerfil(home, perfilDir, "profile 4")
	if err != nil || perfilDirSel.Nome != "Claudia" {
		t.Fatalf("SelecionarPerfil por diretorio falhou: perfil=%+v err=%v", perfilDirSel, err)
	}

	// Inexistente
	if _, _, err := SelecionarPerfil(home, perfilDir, "inexistente"); !errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("esperado ErrPerfilNaoEncontrado, obtido: %v", err)
	}
}

func TestCarregarEstadoCorrompidoESalvarInvalido(t *testing.T) {
	home := t.TempDir()
	caminho := CaminhoEstado(home)
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte("{corrompido"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CarregarEstado(home); err == nil {
		t.Fatalf("esperado erro para estado corrompido")
	}
	if err := SalvarEstado("\x00invalido", EstadoNavegador{PerfilDiretorio: "Default"}); err == nil {
		t.Fatalf("esperado erro ao salvar estado em home invalida")
	}
}

func TestMarcarAtivo(t *testing.T) {
	perfis := []PerfilConta{
		{Diretorio: "Default", Nome: "Ana"},
		{Diretorio: "Profile 4", Nome: "Claudia"},
	}
	marcados := MarcarAtivo(perfis, EstadoNavegador{PerfilDiretorio: "Profile 4"})
	if marcados[0].Ativo || !marcados[1].Ativo {
		t.Fatalf("marcacao de ativo incorreta: %+v", marcados)
	}
}

func TestPerfisBordasEHomePadrao(t *testing.T) {
	dir := t.TempDir()
	localState := `{
		"profile": {
			"info_cache": {
				"Profile 2": {"name": "Igual", "user_name": ""},
				"Profile 1": {"name": "Igual", "user_name": ""},
				"Default": {"name": "", "user_name": ""}
			}
		}
	}`
	if err := os.WriteFile(filepath.Join(dir, "Local State"), []byte(localState), 0o600); err != nil {
		t.Fatal(err)
	}
	perfis, err := ListarPerfis(dir)
	if err != nil || len(perfis) != 3 {
		t.Fatalf("ListarPerfis bordas falhou: perfis=%+v err=%v", perfis, err)
	}
	if perfis[0].Nome != "Default" || perfis[1].Diretorio != "Profile 1" || perfis[2].Diretorio != "Profile 2" {
		t.Fatalf("ordenacao/fallback inesperados: %+v", perfis)
	}
	if _, _, err := SelecionarPerfil(t.TempDir(), dir, "   "); !errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("esperado ErrPerfilNaoEncontrado para consulta vazia, obtido: %v", err)
	}

	home := t.TempDir()
	caminho := CaminhoEstado(home)
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(`{"perfil_diretorio":"Default"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	est, err := CarregarEstado(home)
	if err != nil || est.SchemaVersion != SchemaEstadoNavegador || est.Porta != PortaPadrao {
		t.Fatalf("defaults de CarregarEstado inesperados: %+v err=%v", est, err)
	}

	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	if got := resolverHome(""); got != home {
		t.Fatalf("resolverHome('') deveria retornar %q, obtido %q", home, got)
	}
	if PortaAberta(1) {
		t.Fatalf("porta 1 nao deveria estar aberta")
	}
}
