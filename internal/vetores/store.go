package vetores

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"

	"github.com/heverton-dev/LegoLoop/internal/reputation"
)

const SchemaVersion = "vetor_indice.v1"

const schemaSQL = `
CREATE TABLE IF NOT EXISTS corpus_docs (
	id TEXT PRIMARY KEY,
	source_repo TEXT NOT NULL,
	kind TEXT NOT NULL,
	title TEXT NOT NULL,
	text TEXT NOT NULL,
	file_path TEXT NOT NULL DEFAULT '',
	hash_sha256 TEXT NOT NULL,
	tags_json TEXT NOT NULL DEFAULT '[]',
	sem_vec BLOB NOT NULL,
	num_vec_json TEXT NOT NULL DEFAULT '{}',
	cluster_id INTEGER,
	reputation_score REAL NOT NULL DEFAULT 0.5,
	qc_pass_rate REAL NOT NULL DEFAULT 0.5,
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE VIRTUAL TABLE IF NOT EXISTS corpus_fts USING fts5(
	id UNINDEXED,
	title,
	text,
	tags,
	kind UNINDEXED,
	tokenize='unicode61 remove_diacritics 2'
);

CREATE TABLE IF NOT EXISTS clusters (
	cluster_id INTEGER NOT NULL,
	space TEXT NOT NULL,
	label TEXT NOT NULL,
	size INTEGER NOT NULL,
	centroid_json TEXT NOT NULL,
	top_terms_json TEXT NOT NULL,
	member_ids_json TEXT NOT NULL,
	updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (cluster_id, space)
);

CREATE TABLE IF NOT EXISTS telemetry_events (
	event_id TEXT PRIMARY KEY,
	target_id TEXT NOT NULL,
	target_kind TEXT NOT NULL,
	repo TEXT NOT NULL DEFAULT '',
	success INTEGER NOT NULL,
	qc_score REAL NOT NULL DEFAULT 0,
	duration_s REAL NOT NULL DEFAULT 0,
	credits_used REAL NOT NULL DEFAULT 0,
	metrics_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_corpus_kind ON corpus_docs(kind);
CREATE INDEX IF NOT EXISTS idx_telemetry_target ON telemetry_events(target_id);
`

// AssinaturaNumerica representa métricas quantitativas de mídia e qualidade alinhadas ao schema v1.
type AssinaturaNumerica struct {
	DurationS       float64 `json:"duration_s,omitempty"`
	FPS             float64 `json:"fps,omitempty"`
	LUFS            float64 `json:"lufs,omitempty"`
	DuckingDB       float64 `json:"ducking_db,omitempty"`
	SNRDB           float64 `json:"snr_db,omitempty"`
	LiveActionPct   float64 `json:"live_action_pct,omitempty"`
	CodeRenderPct   float64 `json:"code_render_pct,omitempty"`
	StillMotionPct  float64 `json:"still_motion_pct,omitempty"`
	ScrimRatio      float64 `json:"scrim_ratio,omitempty"`
	CreditsCost     float64 `json:"credits_cost,omitempty"`
	WCAGMinContrast float64 `json:"wcag_min_contrast,omitempty"`
}

// Documento representa um artefato indexado com vetor semântico L2 e reputação calibrada.
type Documento struct {
	ID              string              `json:"id"`
	SourceRepo      string              `json:"source_repo"`
	Kind            string              `json:"kind"`
	Title           string              `json:"title"`
	Text            string              `json:"text"`
	FilePath        string              `json:"file_path,omitempty"`
	HashSHA256      string              `json:"hash_sha256"`
	Tags            []string            `json:"tags,omitempty"`
	SemVec          []float32           `json:"sem_vec"`
	NumVec          *AssinaturaNumerica `json:"num_vec,omitempty"`
	ClusterID       *int                `json:"cluster_id,omitempty"`
	ReputationScore float64             `json:"reputation_score"`
	QCPassRate      float64             `json:"qc_pass_rate"`
}

// BuscaOpcoes configura a busca híbrida (BM25 + cosseno + reputação/telemetria).
type BuscaOpcoes struct {
	TopK       int
	Modo       string // "hibrido" (padrão), "bm25", "vetorial"
	Kind       string
	SourceRepo string
}

// BuscaHit devolve um documento ranqueado e seus subscores transparentes.
type BuscaHit struct {
	Documento
	Score           float64 `json:"score"`
	ScoreBM25       float64 `json:"score_bm25"`
	ScoreVetorial   float64 `json:"score_vetorial"`
	ScoreTelemetria float64 `json:"score_telemetria"`
}

// EventoTelemetria registra resultado real de execução ou QC para fechar o loop adaptativo.
type EventoTelemetria struct {
	EventID     string         `json:"event_id"`
	TargetID    string         `json:"target_id"`
	TargetKind  string         `json:"target_kind"`
	Repo        string         `json:"repo,omitempty"`
	Success     bool           `json:"success"`
	QCScore     float64        `json:"qc_score"`
	DurationS   float64        `json:"duration_s"`
	CreditsUsed float64        `json:"credits_used"`
	Metrics     map[string]any `json:"metrics,omitempty"`
	CreatedAt   string         `json:"created_at"`
}

// TaxaTelemetria agrega sucesso e QC médio observados para um alvo.
type TaxaTelemetria struct {
	TargetID string  `json:"target_id"`
	Total    int     `json:"total"`
	Sucessos int     `json:"sucessos"`
	PassRate float64 `json:"pass_rate"`
	QCMedio  float64 `json:"qc_medio"`
}

// ResumoCluster descreve um agrupamento semântico ou numérico persistido no banco.
type ResumoCluster struct {
	ClusterID int       `json:"cluster_id"`
	Space     string    `json:"space"`
	Label     string    `json:"label"`
	Size      int       `json:"size"`
	Centroid  []float64 `json:"centroid"`
	TopTerms  []string  `json:"top_terms,omitempty"`
	MemberIDs []string  `json:"member_ids,omitempty"`
}

// EnvelopeV1 espelha o contrato canônico schemas/vetor_indice.v1.json.
type EnvelopeV1 struct {
	SchemaVersion   string             `json:"schema_version"`
	Embedding       map[string]any     `json:"embedding"`
	Documents       []Documento        `json:"documents"`
	Clusters        []ResumoCluster    `json:"clusters,omitempty"`
	TelemetryEvents []EventoTelemetria `json:"telemetry_events"`
}

// Store encapsula conexão SQLite WAL segura para leitura/escrita vetorial e telemetria.
type Store struct {
	mu   sync.Mutex
	db   *sql.DB
	path string
	seq  uint64
}

// Abrir cria ou abre um banco SQLite WAL de vetores e garante o schema v1.
func Abrir(dbPath string) (*Store, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, errors.New("vetores: caminho do banco vazio")
	}
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("vetores: criar pasta do banco: %w", err)
		}
	}
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
	if dbPath == ":memory:" {
		dsn = ":memory:?_pragma=busy_timeout(5000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("vetores: abrir sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schemaSQL); err != nil {
		return nil, errors.Join(fmt.Errorf("vetores: inicializar schema: %w", err), db.Close())
	}
	return &Store{db: db, path: dbPath}, nil
}

// Close fecha o banco SQLite associado.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path retorna o caminho do arquivo SQLite WAL em uso.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// UpsertDocumento grava ou atualiza um documento, seu vetor F32 e entrada FTS5 em transação atômica.
func (s *Store) UpsertDocumento(doc Documento) error {
	if s == nil || s.db == nil {
		return errors.New("vetores: store fechado")
	}
	doc.ID = strings.TrimSpace(doc.ID)
	if doc.ID == "" {
		return errors.New("vetores: id do documento vazio")
	}
	if doc.SourceRepo == "" {
		doc.SourceRepo = "legoloop"
	}
	if doc.Kind == "" {
		doc.Kind = "skill"
	}
	textoParaVetor := strings.TrimSpace(doc.Title + "\n" + strings.Join(doc.Tags, " ") + "\n" + doc.Text)
	if len(doc.SemVec) == 0 {
		doc.SemVec = GerarVetorSemantico(textoParaVetor, DimensaoPadrao)
	} else {
		doc.SemVec = NormalizarVetor(doc.SemVec)
	}
	if doc.HashSHA256 == "" {
		sum := sha256.Sum256([]byte(doc.Kind + "|" + doc.Title + "|" + doc.Text))
		doc.HashSHA256 = hex.EncodeToString(sum[:])
	}
	if doc.ReputationScore <= 0 {
		doc.ReputationScore = 0.5
	}
	if doc.QCPassRate <= 0 {
		doc.QCPassRate = 0.5
	}

	tagsBytes, err := json.Marshal(doc.Tags)
	if err != nil {
		return fmt.Errorf("vetores: serializar tags: %w", err)
	}
	numBytes := []byte("{}")
	if doc.NumVec != nil {
		numBytes, err = json.Marshal(doc.NumVec)
		if err != nil {
			return fmt.Errorf("vetores: serializar num_vec: %w", err)
		}
	}
	var clusterVal any
	if doc.ClusterID != nil {
		clusterVal = *doc.ClusterID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("vetores: iniciar transacao upsert: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		INSERT INTO corpus_docs (
			id, source_repo, kind, title, text, file_path, hash_sha256,
			tags_json, sem_vec, num_vec_json, cluster_id, reputation_score, qc_pass_rate, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			source_repo = excluded.source_repo,
			kind = excluded.kind,
			title = excluded.title,
			text = excluded.text,
			file_path = excluded.file_path,
			hash_sha256 = excluded.hash_sha256,
			tags_json = excluded.tags_json,
			sem_vec = excluded.sem_vec,
			num_vec_json = excluded.num_vec_json,
			cluster_id = COALESCE(excluded.cluster_id, corpus_docs.cluster_id),
			reputation_score = excluded.reputation_score,
			qc_pass_rate = excluded.qc_pass_rate,
			updated_at = CURRENT_TIMESTAMP
	`, doc.ID, doc.SourceRepo, doc.Kind, doc.Title, doc.Text, doc.FilePath, doc.HashSHA256,
		string(tagsBytes), CodificarFloat32(doc.SemVec), string(numBytes), clusterVal,
		clamp01(doc.ReputationScore), clamp01(doc.QCPassRate))
	if err != nil {
		return fmt.Errorf("vetores: upsert corpus_docs %s: %w", doc.ID, err)
	}

	if _, err := tx.Exec(`DELETE FROM corpus_fts WHERE id = ?`, doc.ID); err != nil {
		return fmt.Errorf("vetores: limpar fts %s: %w", doc.ID, err)
	}
	if _, err := tx.Exec(
		`INSERT INTO corpus_fts (id, title, text, tags, kind) VALUES (?, ?, ?, ?, ?)`,
		doc.ID, doc.Title, doc.Text, strings.Join(doc.Tags, " "), doc.Kind,
	); err != nil {
		return fmt.Errorf("vetores: inserir fts %s: %w", doc.ID, err)
	}

	return tx.Commit()
}

// IndexarDiretorios lê skills, processos, schemas e anticorpos do LegoLoop e recalcula vetores e reputação.
func (s *Store) IndexarDiretorios(raiz string) (int, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("vetores: store fechado")
	}
	absRaiz, err := filepath.Abs(raiz)
	if err != nil {
		return 0, fmt.Errorf("vetores: caminho raiz: %w", err)
	}
	repoName := filepath.Base(absRaiz)

	type spec struct {
		path string
		kind string
		id   string
		tags []string
	}
	var alvos []spec

	adicionarGlob := func(pattern, kind string, extraTags []string) {
		matches, _ := filepath.Glob(filepath.Join(absRaiz, pattern))
		sort.Strings(matches)
		for _, m := range matches {
			rel, _ := filepath.Rel(absRaiz, m)
			relSlash := filepath.ToSlash(rel)
			base := strings.TrimSuffix(filepath.Base(m), filepath.Ext(m))
			id := kind + ":" + strings.TrimSuffix(base, ".processo")
			if kind == "skill" {
				id = "skill:" + filepath.Base(filepath.Dir(m))
			} else if parent := filepath.Base(filepath.Dir(m)); parent != "processos" && parent != "schemas" {
				id = kind + ":" + parent + "/" + strings.TrimSuffix(base, ".processo")
			}
			alvos = append(alvos, spec{path: m, kind: kind, id: id, tags: append([]string{kind, relSlash}, extraTags...)})
		}
	}

	adicionarGlob(filepath.Join("skills", "*", "SKILL.md"), "skill", []string{"habilidade"})
	adicionarGlob(filepath.Join("processos", "*.processo.json"), "processo", []string{"orquestracao"})
	adicionarGlob(filepath.Join("processos", "*", "*.json"), "processo", []string{"dag"})
	adicionarGlob(filepath.Join("schemas", "*.json"), "schema", []string{"contrato"})
	for _, raizFile := range []struct {
		rel  string
		kind string
		id   string
	}{
		{"pipeline.dag.json", "processo", "processo:pipeline.dag"},
		{"anticorpos.v1.json", "anticorpo", "anticorpo:anticorpos.v1"},
		{"docs/PROCESSOS_CANONIZADOS.md", "processo", "processo:canonizados"},
	} {
		full := filepath.Join(absRaiz, filepath.FromSlash(raizFile.rel))
		if _, err := os.Stat(full); err == nil {
			alvos = append(alvos, spec{path: full, kind: raizFile.kind, id: raizFile.id, tags: []string{raizFile.kind, raizFile.rel}})
		}
	}

	total := 0
	for _, alvo := range alvos {
		raw, err := os.ReadFile(alvo.path)
		if err != nil {
			continue
		}
		conteudo := string(raw)
		if len(conteudo) > 24000 {
			conteudo = conteudo[:24000]
		}
		rel, _ := filepath.Rel(absRaiz, alvo.path)
		title := extrairTituloDocumento(alvo.id, conteudo)

		taxa, _ := s.TaxasReais(alvo.id)
		rating := reputation.ScorePiece(alvo.id, title, conteudo, taxa.Sucessos, taxa.Total)
		qcRate := 0.5
		if taxa.Total > 0 {
			qcRate = clamp01(taxa.QCMedio*0.6 + taxa.PassRate*0.4)
		}

		doc := Documento{
			ID:              alvo.id,
			SourceRepo:      repoName,
			Kind:            alvo.kind,
			Title:           title,
			Text:            conteudo,
			FilePath:        filepath.ToSlash(rel),
			Tags:            alvo.tags,
			ReputationScore: clamp01(rating.TotalScore),
			QCPassRate:      qcRate,
		}
		if err := s.UpsertDocumento(doc); err != nil {
			return total, err
		}
		total++
	}
	return total, nil
}

// RegistrarTelemetria grava um evento real de execução/QC e atualiza score histórico no corpus.
func (s *Store) RegistrarTelemetria(ev EventoTelemetria) error {
	if s == nil || s.db == nil {
		return errors.New("vetores: store fechado")
	}
	ev.TargetID = strings.TrimSpace(ev.TargetID)
	if ev.TargetID == "" {
		return errors.New("vetores: target_id vazio na telemetria")
	}
	if ev.TargetKind == "" {
		ev.TargetKind = "processo"
	}
	if ev.CreatedAt == "" {
		ev.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	metricsBytes := []byte("{}")
	if ev.Metrics != nil {
		var err error
		metricsBytes, err = json.Marshal(ev.Metrics)
		if err != nil {
			return fmt.Errorf("vetores: serializar metrics telemetria: %w", err)
		}
	}
	succInt := 0
	if ev.Success {
		succInt = 1
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	if ev.EventID == "" {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%v|%.4f|%d", ev.TargetID, ev.CreatedAt, ev.Success, ev.QCScore, s.seq)))
		ev.EventID = "evt-" + hex.EncodeToString(sum[:8])
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("vetores: iniciar transacao telemetria: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		INSERT INTO telemetry_events (
			event_id, target_id, target_kind, repo, success, qc_score, duration_s, credits_used, metrics_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(event_id) DO NOTHING
	`, ev.EventID, ev.TargetID, ev.TargetKind, ev.Repo, succInt, clamp01(ev.QCScore), ev.DurationS, ev.CreditsUsed, string(metricsBytes), ev.CreatedAt)
	if err != nil {
		return fmt.Errorf("vetores: inserir telemetria: %w", err)
	}

	// Fecha o loop atualizando reputação e taxa real de QC caso o documento já exista no índice.
	var title, text string
	errDoc := tx.QueryRow(`SELECT title, text FROM corpus_docs WHERE id = ?`, ev.TargetID).Scan(&title, &text)
	if errDoc == nil {
		var total, sucessos int
		var avgQC float64
		if err := tx.QueryRow(`
			SELECT COUNT(*), COALESCE(SUM(success), 0), COALESCE(AVG(qc_score), 0.5)
			FROM telemetry_events WHERE target_id = ?
		`, ev.TargetID).Scan(&total, &sucessos, &avgQC); err == nil && total > 0 {
			passRate := float64(sucessos) / float64(total)
			rating := reputation.ScorePiece(ev.TargetID, title, text, sucessos, total)
			qcPass := clamp01(avgQC*0.6 + passRate*0.4)
			if _, err := tx.Exec(
				`UPDATE corpus_docs SET reputation_score = ?, qc_pass_rate = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
				clamp01(rating.TotalScore), qcPass, ev.TargetID,
			); err != nil {
				return fmt.Errorf("vetores: atualizar reputacao via telemetria: %w", err)
			}
		}
	} else if !errors.Is(errDoc, sql.ErrNoRows) {
		return fmt.Errorf("vetores: consultar documento para telemetria: %w", errDoc)
	}

	return tx.Commit()
}

// TaxasReais consulta histórico agregado de sucessos e QC médio de um target_id.
func (s *Store) TaxasReais(targetID string) (TaxaTelemetria, error) {
	if s == nil || s.db == nil {
		return TaxaTelemetria{}, errors.New("vetores: store fechado")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var out TaxaTelemetria
	out.TargetID = targetID
	err := s.db.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(success), 0), COALESCE(AVG(qc_score), 0)
		FROM telemetry_events WHERE target_id = ?
	`, targetID).Scan(&out.Total, &out.Sucessos, &out.QCMedio)
	if err != nil {
		return TaxaTelemetria{}, fmt.Errorf("vetores: taxas reais: %w", err)
	}
	if out.Total > 0 {
		out.PassRate = float64(out.Sucessos) / float64(out.Total)
	}
	return out, nil
}

// BuscarHibrido executa busca ranqueada unindo FTS5/BM25, cosseno de vetores semânticos L2 e reputação/telemetria.
func (s *Store) BuscarHibrido(query string, opts BuscaOpcoes) ([]BuscaHit, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("vetores: store fechado")
	}
	if opts.TopK <= 0 {
		opts.TopK = 5
	}
	modo := strings.ToLower(strings.TrimSpace(opts.Modo))
	if modo == "" {
		modo = "hibrido"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	docs, err := s.carregarDocumentosLocked(opts.Kind, opts.SourceRepo)
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, nil
	}

	bm25Scores := map[string]float64{}
	if modo != "vetorial" {
		bm25Scores = s.buscarBM25Locked(query, len(docs))
	}

	qVec := GerarVetorSemantico(query, DimensaoPadrao)
	hits := make([]BuscaHit, 0, len(docs))
	for _, doc := range docs {
		cos := math.Max(0, Cosseno(qVec, doc.SemVec))
		bm25 := bm25Scores[doc.ID]
		prior := clamp01(0.60*doc.ReputationScore + 0.40*doc.QCPassRate)

		var finalScore float64
		switch modo {
		case "bm25":
			if bm25 <= 0 {
				continue
			}
			finalScore = bm25
		case "vetorial":
			finalScore = cos
		default: // hibrido
			finalScore = 0.52*cos + 0.33*bm25 + 0.15*prior
		}

		hits = append(hits, BuscaHit{
			Documento:       doc,
			Score:           math.Round(finalScore*10000) / 10000,
			ScoreBM25:       math.Round(bm25*10000) / 10000,
			ScoreVetorial:   math.Round(cos*10000) / 10000,
			ScoreTelemetria: math.Round(prior*10000) / 10000,
		})
	}

	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if hits[i].ScoreVetorial != hits[j].ScoreVetorial {
			return hits[i].ScoreVetorial > hits[j].ScoreVetorial
		}
		return hits[i].ID < hits[j].ID
	})

	if len(hits) > opts.TopK {
		hits = hits[:opts.TopK]
	}
	return hits, nil
}

// ClusterizarSemantico agrupa os documentos em k clusters semânticos via K-Means determinístico
// e persiste os centroides e member_ids no SQLite.
func (s *Store) ClusterizarSemantico(k int) ([]ResumoCluster, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("vetores: store fechado")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	docs, err := s.carregarDocumentosLocked("", "")
	if err != nil {
		return nil, err
	}
	if len(docs) == 0 {
		return nil, errors.New("vetores: nenhum documento indexado para clusterizar")
	}
	if k <= 0 {
		k = int(math.Max(2, math.Round(math.Sqrt(float64(len(docs))))))
	}
	if k > len(docs) {
		k = len(docs)
	}

	points := make([][]float64, len(docs))
	textos := make([]string, len(docs))
	for i, d := range docs {
		vec := make([]float64, len(d.SemVec))
		for j, v := range d.SemVec {
			vec[j] = float64(v)
		}
		points[i] = vec
		textos[i] = d.Title + " " + strings.Join(d.Tags, " ") + " " + d.Text
	}

	res, err := KMeans(points, k, 35)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("vetores: iniciar transacao clusters: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM clusters WHERE space = 'semantic'`); err != nil {
		return nil, fmt.Errorf("vetores: limpar clusters antigos: %w", err)
	}

	out := make([]ResumoCluster, 0, res.K)
	for cid := 0; cid < res.K; cid++ {
		var memberIDs []string
		for i, a := range res.Assignments {
			if a == cid {
				memberIDs = append(memberIDs, docs[i].ID)
			}
		}
		if len(memberIDs) == 0 {
			continue
		}
		topTerms := TopTermosCluster(textos, res.Assignments, cid, 5)
		label := fmt.Sprintf("cluster-%d", cid)
		if len(topTerms) > 0 {
			maxTerms := 3
			if len(topTerms) < maxTerms {
				maxTerms = len(topTerms)
			}
			label = strings.Join(topTerms[:maxTerms], "-")
		}

		cJSON, _ := json.Marshal(res.Centroids[cid])
		tJSON, _ := json.Marshal(topTerms)
		mJSON, _ := json.Marshal(memberIDs)
		if _, err := tx.Exec(`
			INSERT INTO clusters (cluster_id, space, label, size, centroid_json, top_terms_json, member_ids_json, updated_at)
			VALUES (?, 'semantic', ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		`, cid, label, len(memberIDs), string(cJSON), string(tJSON), string(mJSON)); err != nil {
			return nil, fmt.Errorf("vetores: inserir cluster %d: %w", cid, err)
		}

		for _, mid := range memberIDs {
			if _, err := tx.Exec(`UPDATE corpus_docs SET cluster_id = ? WHERE id = ?`, cid, mid); err != nil {
				return nil, fmt.Errorf("vetores: atualizar cluster_id de %s: %w", mid, err)
			}
		}

		out = append(out, ResumoCluster{
			ClusterID: cid,
			Space:     "semantic",
			Label:     label,
			Size:      len(memberIDs),
			Centroid:  res.Centroids[cid],
			TopTerms:  topTerms,
			MemberIDs: memberIDs,
		})
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("vetores: commit clusters: %w", err)
	}
	return out, nil
}

// Status retorna contagem consolidada de documentos, clusters e eventos de telemetria.
func (s *Store) Status() (map[string]any, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("vetores: store fechado")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	var docs, clusters, events int
	var avgRep, avgQC float64
	_ = s.db.QueryRow(`SELECT COUNT(*), COALESCE(AVG(reputation_score), 0), COALESCE(AVG(qc_pass_rate), 0) FROM corpus_docs`).Scan(&docs, &avgRep, &avgQC)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM clusters`).Scan(&clusters)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM telemetry_events`).Scan(&events)

	byKind := map[string]int{}
	rows, err := s.db.Query(`SELECT kind, COUNT(*) FROM corpus_docs GROUP BY kind ORDER BY kind`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var c int
			if scanErr := rows.Scan(&k, &c); scanErr == nil {
				byKind[k] = c
			}
		}
	}

	return map[string]any{
		"schema_version":  SchemaVersion,
		"db_path":         s.path,
		"documents":       docs,
		"documents_kind":  byKind,
		"clusters":        clusters,
		"telemetry_count": events,
		"avg_reputation":  math.Round(avgRep*10000) / 10000,
		"avg_qc_pass":     math.Round(avgQC*10000) / 10000,
	}, nil
}

// ExportarEnvelopeV1 exporta o estado atual no formato estrito schemas/vetor_indice.v1.json.
func (s *Store) ExportarEnvelopeV1() (EnvelopeV1, error) {
	if s == nil || s.db == nil {
		return EnvelopeV1{}, errors.New("vetores: store fechado")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	docs, err := s.carregarDocumentosLocked("", "")
	if err != nil {
		return EnvelopeV1{}, err
	}
	clusters, err := s.carregarClustersLocked()
	if err != nil {
		return EnvelopeV1{}, err
	}
	events, err := s.carregarTelemetriaLocked(200)
	if err != nil {
		return EnvelopeV1{}, err
	}
	return EnvelopeV1{
		SchemaVersion: SchemaVersion,
		Embedding: map[string]any{
			"method":        "hash-ngram-l2-v1",
			"dim":           DimensaoPadrao,
			"l2_normalized": true,
		},
		Documents:       docs,
		Clusters:        clusters,
		TelemetryEvents: events,
	}, nil
}

func (s *Store) carregarDocumentosLocked(kind, sourceRepo string) ([]Documento, error) {
	q := `SELECT id, source_repo, kind, title, text, file_path, hash_sha256, tags_json, sem_vec, num_vec_json, cluster_id, reputation_score, qc_pass_rate FROM corpus_docs WHERE 1=1`
	var args []any
	if strings.TrimSpace(kind) != "" {
		q += ` AND kind = ?`
		args = append(args, kind)
	}
	if strings.TrimSpace(sourceRepo) != "" {
		q += ` AND source_repo = ?`
		args = append(args, sourceRepo)
	}
	q += ` ORDER BY id`

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("vetores: consultar documentos: %w", err)
	}
	defer rows.Close()

	var docs []Documento
	for rows.Next() {
		var d Documento
		var tagsJSON, numJSON string
		var vecBlob []byte
		var cid sql.NullInt64
		if err := rows.Scan(&d.ID, &d.SourceRepo, &d.Kind, &d.Title, &d.Text, &d.FilePath, &d.HashSHA256, &tagsJSON, &vecBlob, &numJSON, &cid, &d.ReputationScore, &d.QCPassRate); err != nil {
			return nil, fmt.Errorf("vetores: ler linha documento: %w", err)
		}
		_ = json.Unmarshal([]byte(tagsJSON), &d.Tags)
		d.SemVec = DecodificarFloat32(vecBlob)
		if numJSON != "" && numJSON != "{}" {
			var nv AssinaturaNumerica
			if json.Unmarshal([]byte(numJSON), &nv) == nil {
				d.NumVec = &nv
			}
		}
		if cid.Valid {
			v := int(cid.Int64)
			d.ClusterID = &v
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

func (s *Store) carregarClustersLocked() ([]ResumoCluster, error) {
	rows, err := s.db.Query(`SELECT cluster_id, space, label, size, centroid_json, top_terms_json, member_ids_json FROM clusters ORDER BY space, cluster_id`)
	if err != nil {
		return nil, fmt.Errorf("vetores: consultar clusters: %w", err)
	}
	defer rows.Close()
	var out []ResumoCluster
	for rows.Next() {
		var c ResumoCluster
		var cJSON, tJSON, mJSON string
		if err := rows.Scan(&c.ClusterID, &c.Space, &c.Label, &c.Size, &cJSON, &tJSON, &mJSON); err != nil {
			return nil, fmt.Errorf("vetores: scan cluster: %w", err)
		}
		_ = json.Unmarshal([]byte(cJSON), &c.Centroid)
		_ = json.Unmarshal([]byte(tJSON), &c.TopTerms)
		_ = json.Unmarshal([]byte(mJSON), &c.MemberIDs)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) carregarTelemetriaLocked(limit int) ([]EventoTelemetria, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT event_id, target_id, target_kind, repo, success, qc_score, duration_s, credits_used, metrics_json, created_at
		FROM telemetry_events ORDER BY created_at DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("vetores: consultar telemetria: %w", err)
	}
	defer rows.Close()
	events := []EventoTelemetria{}
	for rows.Next() {
		var e EventoTelemetria
		var succ int
		var mJSON string
		if err := rows.Scan(&e.EventID, &e.TargetID, &e.TargetKind, &e.Repo, &succ, &e.QCScore, &e.DurationS, &e.CreditsUsed, &mJSON, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("vetores: scan telemetria: %w", err)
		}
		e.Success = succ == 1
		if mJSON != "" && mJSON != "{}" {
			_ = json.Unmarshal([]byte(mJSON), &e.Metrics)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *Store) buscarBM25Locked(query string, limit int) map[string]float64 {
	out := map[string]float64{}
	tokens := Tokenizar(query)
	if len(tokens) == 0 {
		return out
	}
	var parts []string
	seen := map[string]bool{}
	for _, t := range tokens {
		if seen[t] {
			continue
		}
		seen[t] = true
		parts = append(parts, t+"*")
	}
	ftsQuery := strings.Join(parts, " OR ")
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(`
		SELECT id, bm25(corpus_fts, 3.0, 1.0, 2.0) AS rank
		FROM corpus_fts
		WHERE corpus_fts MATCH ?
		ORDER BY rank ASC
		LIMIT ?
	`, ftsQuery, limit)
	if err != nil {
		return out
	}
	defer rows.Close()

	type rawHit struct {
		id  string
		mag float64
	}
	var raw []rawHit
	maxMag := 0.0
	for rows.Next() {
		var id string
		var rank float64
		if rows.Scan(&id, &rank) == nil {
			mag := math.Abs(rank)
			if mag == 0 {
				mag = 0.01
			}
			if mag > maxMag {
				maxMag = mag
			}
			raw = append(raw, rawHit{id: id, mag: mag})
		}
	}
	if maxMag <= 0 {
		return out
	}
	for _, r := range raw {
		out[r.id] = clamp01(r.mag / maxMag)
	}
	return out
}

func extrairTituloDocumento(fallbackID, content string) string {
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "# "))
		}
	}
	var obj map[string]any
	if json.Unmarshal([]byte(content), &obj) == nil {
		for _, key := range []string{"name", "title", "id"} {
			if v, ok := obj[key].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return fallbackID
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
