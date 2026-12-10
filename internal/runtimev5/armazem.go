package runtimev5

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const esquemaArmazem = `CREATE TABLE IF NOT EXISTS execucoes (chave TEXT PRIMARY KEY, criada_em TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`

// Armazem guarda as chaves de idempotência já executadas, em SQLite com journal WAL.
type Armazem struct {
	db *sql.DB
}

// AbrirArmazem abre ou cria <dir>/.legoloop/idempotencia.db com journal WAL.
func AbrirArmazem(dir string) (*Armazem, error) {
	pasta := filepath.Join(dir, ".legoloop")
	if err := os.MkdirAll(pasta, 0o755); err != nil {
		return nil, fmt.Errorf("runtimev5: pasta do armazém: %w", err)
	}
	dsn := filepath.Join(pasta, "idempotencia.db") + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("runtimev5: abrir armazém: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(esquemaArmazem); err != nil {
		return nil, errors.Join(fmt.Errorf("runtimev5: esquema do armazém: %w", err), db.Close())
	}
	return &Armazem{db: db}, nil
}

// Registrar grava a chave e devolve true só quando ela é nova. O INSERT é atômico.
func (a *Armazem) Registrar(chave string) (bool, error) {
	res, err := a.db.Exec(`INSERT INTO execucoes (chave) VALUES (?) ON CONFLICT(chave) DO NOTHING`, chave)
	if err != nil {
		return false, fmt.Errorf("runtimev5: registrar chave: %w", err)
	}
	linhas, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("runtimev5: linhas afetadas: %w", err)
	}
	return linhas == 1, nil
}

// ModoJournal devolve o journal_mode ativo do banco.
func (a *Armazem) ModoJournal() string {
	var modo string
	if err := a.db.QueryRow(`PRAGMA journal_mode`).Scan(&modo); err != nil {
		return ""
	}
	return modo
}

// Fechar libera o banco.
func (a *Armazem) Fechar() error {
	return a.db.Close()
}
