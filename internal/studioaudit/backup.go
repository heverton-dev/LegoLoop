package studioaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// ErrSQLiteAusente indica que o auditor não achou o cliente sqlite3 no PATH.
var ErrSQLiteAusente = errors.New("studioaudit: cliente sqlite3 ausente")

// SQLite é a borda do Tier 2: snapshot com VACUUM INTO e contagem de linhas por tabela.
type SQLite interface {
	Snapshot(ctx context.Context, db, destino string) error
	Contagens(ctx context.Context, db string) (map[string]int64, error)
}

// SQLiteCLI usa o executável sqlite3 (sem dependência nova no go.mod). Sem ele, devolve ErrSQLiteAusente.
type SQLiteCLI struct {
	// Executor troca a chamada ao sqlite3 (usado nos testes). Vazio usa o executável real.
	Executor func(ctx context.Context, db, consulta string) (string, error)
}

func (s SQLiteCLI) rodar(ctx context.Context, db, consulta string) (string, error) {
	if s.Executor != nil {
		return s.Executor(ctx, db, consulta)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sqlite3", "-batch", db, consulta)
	var saida bytes.Buffer
	cmd.Stdout, cmd.Stderr = &saida, &saida
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", ErrSQLiteAusente
		}
		return "", fmt.Errorf("sqlite3: %v: %s", err, strings.TrimSpace(saida.String()))
	}
	return saida.String(), nil
}

// Snapshot grava a cópia consistente do banco com VACUUM INTO.
func (s SQLiteCLI) Snapshot(ctx context.Context, db, destino string) error {
	_, err := s.rodar(ctx, db, "VACUUM INTO '"+strings.ReplaceAll(destino, "'", "''")+"';")
	return err
}

// Contagens devolve o número de linhas de cada tabela do usuário.
func (s SQLiteCLI) Contagens(ctx context.Context, db string) (map[string]int64, error) {
	nomes, err := s.rodar(ctx, db, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%';")
	if err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, nome := range strings.Fields(nomes) {
		n, err := s.rodar(ctx, db, `SELECT COUNT(*) FROM "`+strings.ReplaceAll(nome, `"`, `""`)+`";`)
		if err != nil {
			return nil, err
		}
		if out[nome], err = strconv.ParseInt(strings.TrimSpace(n), 10, 64); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// lerTierDoPorte devolve o tier de porte.json (campo tier). Sem arquivo ou inválido, erro.
func lerTierDoPorte(dest string) (int, error) {
	raw, err := os.ReadFile(filepath.Join(dest, "porte.json"))
	if err != nil {
		return 0, errors.New("tier desconhecido: informe o tier ou grave porte.json")
	}
	var p struct {
		Tier int `json:"tier"`
	}
	if err := json.Unmarshal(raw, &p); err != nil || p.Tier < 1 || p.Tier > 3 {
		return 0, errors.New("porte.json sem tier válido (1 a 3)")
	}
	return p.Tier, nil
}

// arquivoDeDados é o JSON de dados do Tier 1: <slug>_data.json.
func arquivoDeDados(dados, slug string) string { return filepath.Join(dados, slug+"_data.json") }

// semearTier1 grava dados de exemplo para o app carregar, se a pasta ainda não tem o arquivo.
func semearTier1(dados, slug string) error {
	cam := arquivoDeDados(dados, slug)
	if _, err := os.Stat(cam); err == nil {
		return nil
	}
	seed := `{"schemaVersion": 1, "itens": [{"id": "1", "titulo": "exemplo"}]}` + "\n"
	return os.WriteFile(cam, []byte(seed), 0o600)
}

// lerDadosTier1 lê e decodifica o JSON de dados para comparar o conteúdo, não o formato.
func lerDadosTier1(dados, slug string) (any, error) {
	raw, err := os.ReadFile(arquivoDeDados(dados, slug))
	if err != nil {
		return nil, fmt.Errorf("%s_data.json ausente: o app apagou os dados", slug)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, fmt.Errorf("%s_data.json corrompido: %v", slug, err)
	}
	return v, nil
}

// bancoDoTier2 acha o primeiro .db ou .sqlite da pasta de dados.
func bancoDoTier2(dados string) (string, error) {
	for _, ext := range []string{"*.db", "*.sqlite"} {
		if achados, _ := filepath.Glob(filepath.Join(dados, ext)); len(achados) > 0 {
			return achados[0], nil
		}
	}
	return "", errors.New("o app Tier 2 não criou o banco (.db ou .sqlite) na pasta de dados")
}

// checarBackup cobre AC-E06.7. Tier 1: <slug>_data.vN.bak.json e restauração com os mesmos dados.
// Tier 2: VACUUM INTO, restauração em pasta nova e mesma contagem de linhas por tabela. Tier 3 dispensa.
func checarBackup(ctx context.Context, cfg ConfigEstresse, d DepsEstresse, dados string, tier int, errTier error) Check {
	const id = "backup-restauracao"
	switch {
	case errTier != nil:
		return reprovado(id, errTier.Error())
	case tier == 3:
		return Check{ID: id, Status: StatusDispensado, Detalhe: "Tier 3 sem DSN de teste: o backup do PostgreSQL fica com o operador"}
	case tier == 2:
		return backupTier2(ctx, cfg, d, dados)
	}
	return backupTier1(cfg.Slug, dados)
}

func backupTier1(slug, dados string) Check {
	const id = "backup-restauracao"
	orig, err := lerDadosTier1(dados, slug)
	if err != nil {
		return reprovado(id, err.Error())
	}
	versao := 1
	if m, ok := orig.(map[string]any); ok {
		if v, ok := m["schemaVersion"].(float64); ok && v >= 1 {
			versao = int(v)
		}
	}
	bak := filepath.Join(dados, fmt.Sprintf("%s_data.v%d.bak.json", slug, versao))
	raw, err := os.ReadFile(arquivoDeDados(dados, slug))
	if err == nil {
		err = os.WriteFile(bak, raw, 0o600)
	}
	nova := filepath.Join(dados, "restaurado")
	if err == nil {
		if err = os.MkdirAll(nova, 0o755); err == nil {
			err = os.WriteFile(arquivoDeDados(nova, slug), raw, 0o600)
		}
	}
	if err != nil {
		return reprovado(id, err.Error())
	}
	rest, err := lerDadosTier1(nova, slug)
	if err != nil || !reflect.DeepEqual(orig, rest) {
		return reprovado(id, "a restauração não devolveu os mesmos dados")
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: filepath.Base(bak) + " restaurado com os mesmos dados"}
}

func backupTier2(ctx context.Context, cfg ConfigEstresse, d DepsEstresse, dados string) Check {
	const id = "backup-restauracao"
	sql := d.SQLite
	if sql == nil {
		sql = SQLiteCLI{}
	}
	db, err := bancoDoTier2(dados)
	if err != nil {
		return reprovado(id, err.Error())
	}
	nova := filepath.Join(dados, "restaurado")
	if err = os.MkdirAll(nova, 0o755); err == nil {
		err = sql.Snapshot(ctx, db, filepath.Join(nova, filepath.Base(db)))
	}
	var antes, depois map[string]int64
	if err == nil {
		if antes, err = sql.Contagens(ctx, db); err == nil {
			depois, err = sql.Contagens(ctx, filepath.Join(nova, filepath.Base(db)))
		}
	}
	switch {
	case errors.Is(err, ErrSQLiteAusente) && cfg.SemSQLite != "":
		return Check{ID: id, Status: StatusDispensado, Detalhe: "sqlite3 ausente; motivo: " + cfg.SemSQLite}
	case errors.Is(err, ErrSQLiteAusente):
		return reprovado(id, "sqlite3 ausente: instale a ferramenta ou declare o motivo da dispensa")
	case err != nil:
		return reprovado(id, err.Error())
	case !reflect.DeepEqual(antes, depois):
		return reprovado(id, fmt.Sprintf("contagem de linhas diverge: antes %v, depois %v", antes, depois))
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: fmt.Sprintf("%d tabelas com a mesma contagem de linhas", len(antes))}
}
