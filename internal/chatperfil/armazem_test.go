package chatperfil

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArmazemSalvaECarregaPerfil(t *testing.T) {
	a := NovoArmazem(filepath.Join(t.TempDir(), "chats"))
	p := perfilValido()
	if err := a.Salvar(p); err != nil {
		t.Fatal(err)
	}
	got, err := a.Carregar("chatgpt")
	if err != nil || got.Nome != p.Nome || got.Seletores.CaixaTexto != p.Seletores.CaixaTexto || got.Organizacao == nil || len(got.Preparo) != 1 {
		t.Fatalf("perfil divergente: %+v %v", got, err)
	}
}

func TestArmazemGravaAtomicoSemTemporarioEComPermissao(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chats")
	a := NovoArmazem(dir)
	for i := 0; i < 2; i++ {
		if err := a.Salvar(perfilValido()); err != nil {
			t.Fatal(err)
		}
	}
	entradas, err := os.ReadDir(dir)
	if err != nil || len(entradas) != 1 || entradas[0].Name() != "chatgpt.json" {
		t.Fatalf("deve restar só chatgpt.json: %v %v", entradas, err)
	}
	if runtime.GOOS != "windows" {
		st, _ := os.Stat(filepath.Join(dir, "chatgpt.json"))
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("permissão 0600 esperada, obteve %v", st.Mode().Perm())
		}
	}
}

func TestArmazemFalhaNoRenameLimpaOTemporario(t *testing.T) {
	dir := t.TempDir()
	a := NovoArmazem(dir)
	a.renomear = func(string, string) error { return errors.New("disco cheio") }
	if err := a.Salvar(perfilValido()); err == nil || !strings.Contains(err.Error(), "disco cheio") {
		t.Fatalf("esperava o erro do rename, obteve %v", err)
	}
	if entradas, _ := os.ReadDir(dir); len(entradas) != 0 {
		t.Fatalf("nenhum arquivo deve restar: %v", entradas)
	}
}

func TestArmazemIDNaoEscapaDoDiretorio(t *testing.T) {
	raiz := t.TempDir()
	a := NovoArmazem(filepath.Join(raiz, "chats"))
	for _, id := range []string{"..", "../fora", "a/b", `a\b`, "", "A"} {
		p := perfilValido()
		p.ID = id
		if err := a.Salvar(p); !errors.Is(err, ErrPerfilInvalido) {
			t.Fatalf("salvar %q: esperava ErrPerfilInvalido, obteve %v", id, err)
		}
		if _, err := a.Carregar(id); !errors.Is(err, ErrPerfilInvalido) {
			t.Fatalf("carregar %q: esperava ErrPerfilInvalido, obteve %v", id, err)
		}
		if err := a.Remover(id); !errors.Is(err, ErrPerfilInvalido) {
			t.Fatalf("remover %q: esperava ErrPerfilInvalido, obteve %v", id, err)
		}
	}
	if entradas, _ := os.ReadDir(raiz); len(entradas) > 1 {
		t.Fatalf("nada deve sair do diretório: %v", entradas)
	}
}

func TestArmazemSalvarRecusaPerfilInvalido(t *testing.T) {
	dir := t.TempDir()
	p := perfilValido()
	p.URL = "http://x.com"
	if err := NovoArmazem(dir).Salvar(p); !errors.Is(err, ErrURLInsegura) {
		t.Fatalf("esperava ErrURLInsegura, obteve %v", err)
	}
	if entradas, _ := os.ReadDir(dir); len(entradas) != 0 {
		t.Fatalf("perfil inválido não grava nada: %v", entradas)
	}
}

func TestArmazemListaERemove(t *testing.T) {
	a := NovoArmazem(filepath.Join(t.TempDir(), "chats"))
	if lista, err := a.Listar(); err != nil || len(lista) != 0 {
		t.Fatalf("diretório ausente lista vazio: %v %v", lista, err)
	}
	for _, id := range []string{"zeta", "alfa"} {
		p := perfilValido()
		p.ID = id
		if err := a.Salvar(p); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := a.Listar()
	if err != nil || len(lista) != 2 || lista[0].ID != "alfa" || lista[1].ID != "zeta" {
		t.Fatalf("lista ordenada por id: %+v %v", lista, err)
	}
	if err := a.Remover("alfa"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Carregar("alfa"); !errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("esperava ErrPerfilNaoEncontrado, obteve %v", err)
	}
	if err := a.Remover("alfa"); !errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("remover ausente: %v", err)
	}
}

func TestArmazemRecusaArquivoCorrompido(t *testing.T) {
	dir := t.TempDir()
	a := NovoArmazem(dir)
	if err := os.WriteFile(filepath.Join(dir, "ruim.json"), []byte("{nao json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Carregar("ruim"); !errors.Is(err, ErrPerfilInvalido) {
		t.Fatalf("carregar corrompido: %v", err)
	}
	if _, err := a.Listar(); !errors.Is(err, ErrPerfilInvalido) || !strings.Contains(err.Error(), "ruim.json") {
		t.Fatalf("listar deve citar o arquivo: %v", err)
	}
	_ = os.WriteFile(filepath.Join(dir, "leia-me.txt"), []byte("x"), 0o600)
}

func TestArmazemPerfilComIDDiferenteDoNomeDoArquivo(t *testing.T) {
	dir := t.TempDir()
	raw := strings.Replace(`{"schema_version":"chat_perfil.v1","id":"outro","nome":"x","url":"https://x.org/","recursos":{},"seletores":{"caixa_texto":"a","enviar":"b","resposta":"c","logado":"d"},"espera_resposta_seg":60}`, "x.org", "site.org", 1)
	if err := os.WriteFile(filepath.Join(dir, "meu.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NovoArmazem(dir).Carregar("meu"); !errors.Is(err, ErrPerfilInvalido) {
		t.Fatalf("id do arquivo deve casar com o do conteúdo: %v", err)
	}
}

func TestDirPadraoFicaEmLegoloopChats(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	d, err := DirPadrao()
	if err != nil || filepath.Base(d) != "chats" || filepath.Base(filepath.Dir(d)) != ".legoloop" {
		t.Fatalf("dir padrão inesperado: %s %v", d, err)
	}
}

func TestArmazemFalhasDeSistemaDeArquivos(t *testing.T) {
	raiz := t.TempDir()
	arquivo := filepath.Join(raiz, "arquivo")
	if err := os.WriteFile(arquivo, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	sobreArquivo := NovoArmazem(filepath.Join(arquivo, "chats"))
	if err := sobreArquivo.Salvar(perfilValido()); err == nil {
		t.Fatal("criar diretório sob um arquivo deve falhar")
	}
	dir := filepath.Join(raiz, "chats")
	if err := os.MkdirAll(filepath.Join(dir, "preso.json", "filho"), 0o700); err != nil {
		t.Fatal(err)
	}
	a := NovoArmazem(dir)
	if _, err := a.Carregar("preso"); err == nil || errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("ler pasta como arquivo deve falhar com erro de E/S: %v", err)
	}
	if err := a.Remover("preso"); err == nil || errors.Is(err, ErrPerfilNaoEncontrado) {
		t.Fatalf("remover pasta cheia deve falhar com erro de E/S: %v", err)
	}
}

func TestArmazemListarIgnoraArquivosEPastasAlheios(t *testing.T) {
	dir := t.TempDir()
	a := NovoArmazem(dir)
	if err := a.Salvar(perfilValido()); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(dir, "leia-me.txt"), []byte("x"), 0o600)
	_ = os.Mkdir(filepath.Join(dir, "subpasta"), 0o700)
	lista, err := a.Listar()
	if err != nil || len(lista) != 1 {
		t.Fatalf("deve listar só o perfil: %v %v", lista, err)
	}
}

func TestEscreverEFecharFalhaEmArquivoFechado(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	if err := escreverEFechar(f, []byte("{}")); err == nil {
		t.Fatal("escrever em arquivo fechado deve falhar")
	}
}

func TestDirPadraoSemHomeFalha(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "")
	if _, err := DirPadrao(); err == nil {
		t.Skip("o sistema resolve o home sem variáveis de ambiente")
	}
}

func TestArmazemFalhaAoCriarTemporario(t *testing.T) {
	a := NovoArmazem(t.TempDir())
	a.temp = func(string, string) (*os.File, error) { return nil, errors.New("sem espaço") }
	if err := a.Salvar(perfilValido()); err == nil || !strings.Contains(err.Error(), "sem espaço") {
		t.Fatalf("esperava o erro do temporário, obteve %v", err)
	}
}
