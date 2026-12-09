package studioaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/heverton-dev/LegoLoop/internal/studioarchitect"
)

// ConfigEstresse reune a entrada da auditoria de estresse.
type ConfigEstresse struct {
	Dest         string // projeto extraído, com Dockerfile e go.mod
	DirRecibos   string // recebe AUDITORIA_ESTRESSE.json; vazio usa <Dest>/auditoria
	Slug         string
	SHA256Pacote string
	Tier         int           // 1 a 3; zero lê porte.json
	Timeout      time.Duration // prazo total; padrão 2 minutos
	Requisicoes  int           // padrão 200
	Conexoes     int           // padrão 20
	P95Max       time.Duration // padrão 250 ms
	SemSQLite    string        // motivo que dispensa o backup do Tier 2 sem sqlite3
	Agora        func() time.Time
}

// DepsEstresse reune as bordas. Servir sobe o app com DATA_DIR em dados e devolve a função que o mata.
type DepsEstresse struct {
	Servir func(ctx context.Context, dest, dados string) (string, func(), error)
	HTTP   *http.Client
	SQLite SQLite // nulo usa o sqlite3 do PATH
}

// RodarEstresse sobe o app, mede os cinco checks (sobe-200, rotas-manifesto, carga, reinicio e
// backup-restauracao), mata o processo no fim e grava AUDITORIA_ESTRESSE.json. Tudo roda sob o prazo
// total: app que nunca responde reprova e é morto dentro do prazo (AC-NF.3).
func RodarEstresse(ctx context.Context, cfg ConfigEstresse, d DepsEstresse) (r Recibo, err error) {
	if err := validarSlug(cfg.Slug); err != nil {
		return Recibo{}, err
	}
	cfg = comPadroesEstresse(cfg)
	d.HTTP = clienteHTTP(d.HTTP)
	if d.Servir == nil {
		d.Servir = studioarchitect.ServirRealComDados(studioarchitect.ExecutorGo)
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	dados, err := os.MkdirTemp("", "studioaudit-dados-")
	if err != nil {
		return Recibo{}, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dados)) }()
	tier, errTier := tierDe(cfg)
	if tier == 1 {
		if err := semearTier1(dados, cfg.Slug); err != nil {
			return Recibo{}, err
		}
	}
	sobe, rotas, carga, base := checksDoApp(ctx, cfg, d, dados, tier)
	checks := []Check{sobe, rotas, carga, checarReinicio(ctx, cfg, d, dados, tier, errTier, base), checarBackup(ctx, cfg, d, dados, tier, errTier)}
	r, err = NovoRecibo(TipoEstresse, cfg.Slug, cfg.SHA256Pacote, checks, cfg.Agora())
	if err != nil {
		return Recibo{}, err
	}
	if err = GravarRecibo(cfg.DirRecibos, r); err == nil && r.Status == StatusReprovado {
		err = ErrAuditoriaReprovada
	}
	return r, err
}

func comPadroesEstresse(c ConfigEstresse) ConfigEstresse {
	if c.Agora == nil {
		c.Agora = time.Now
	}
	if c.DirRecibos == "" {
		c.DirRecibos = filepath.Join(c.Dest, "auditoria")
	}
	if c.Requisicoes <= 0 {
		c.Requisicoes = 200
	}
	if c.Conexoes <= 0 {
		c.Conexoes = 20
	}
	if c.P95Max <= 0 {
		c.P95Max = 250 * time.Millisecond
	}
	if c.Timeout <= 0 {
		c.Timeout = 2 * time.Minute
	}
	return c
}

func tierDe(cfg ConfigEstresse) (int, error) {
	if cfg.Tier >= 1 && cfg.Tier <= 3 {
		return cfg.Tier, nil
	}
	return lerTierDoPorte(cfg.Dest)
}

// checksDoApp sobe o app uma vez, roda os três checks de HTTP, registra a foto dos dados e o mata.
func checksDoApp(ctx context.Context, cfg ConfigEstresse, d DepsEstresse, dados string, tier int) (Check, Check, Check, any) {
	url, parar, err := d.Servir(ctx, cfg.Dest, dados)
	if err == nil {
		defer parar()
		err = esperarApp(ctx, d.HTTP, url)
	}
	if err != nil {
		det := "o app não subiu: " + err.Error()
		return reprovado("sobe-200", det), reprovado("rotas-manifesto", det), reprovado("carga", det), nil
	}
	sobe, rotas := checarSobe(ctx, d.HTTP, url), checarRotas(ctx, d.HTTP, url, cfg.Dest)
	carga := checarCarga(ctx, d.HTTP, url, cfg)
	base, _ := fotoDosDados(ctx, d, dados, cfg.Slug, tier)
	return sobe, rotas, carga, base
}

func statusDe200(ctx context.Context, cli *http.Client, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := cli.Do(req)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, resp.Body.Close()
}

func checarSobe(ctx context.Context, cli *http.Client, url string) Check {
	const id = "sobe-200"
	for _, caminho := range []string{"/", "/health", "/ready"} {
		codigo, err := statusDe200(ctx, cli, url+caminho)
		if err != nil {
			return reprovado(id, "GET "+caminho+" falhou: "+err.Error())
		}
		if codigo != http.StatusOK {
			return reprovado(id, fmt.Sprintf("GET %s devolveu %d (esperado 200)", caminho, codigo))
		}
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: "GET /, /health e /ready com 200"}
}

// checarRotas faz GET em cada rota GET do manifesto e aceita 2xx, 401 e 403.
func checarRotas(ctx context.Context, cli *http.Client, url, dest string) Check {
	const id = "rotas-manifesto"
	raw, err := os.ReadFile(filepath.Join(dest, "studio-app.json"))
	if err != nil {
		return reprovado(id, "studio-app.json ausente")
	}
	var m operacaoManifesto
	if err := json.Unmarshal(raw, &m); err != nil {
		return reprovado(id, "studio-app.json inválido: "+err.Error())
	}
	n := 0
	for _, op := range m.Operations {
		if op.Method != http.MethodGet {
			continue
		}
		caminho := m.API.BasePath + regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(op.Path, "1")
		codigo, err := statusDe200(ctx, cli, url+caminho)
		if err != nil {
			return reprovado(id, "GET "+caminho+" falhou: "+err.Error())
		}
		if !(codigo >= 200 && codigo < 300 || codigo == 401 || codigo == 403) {
			return reprovado(id, fmt.Sprintf("GET %s %d (esperado 2xx, 401 ou 403)", caminho, codigo))
		}
		n++
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: fmt.Sprintf("%d rotas GET conferidas", n)}
}

// checarCarga dispara as requisições com as conexões simultâneas em / e /health: zero 5xx e p95 dentro do limite.
func checarCarga(ctx context.Context, cli *http.Client, url string, cfg ConfigEstresse) Check {
	const id = "carga"
	durs := make([]time.Duration, cfg.Requisicoes)
	falhas := make([]bool, cfg.Requisicoes)
	var wg sync.WaitGroup
	fila := make(chan int)
	for w := 0; w < cfg.Conexoes; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range fila {
				caminho := "/"
				if i%2 == 1 {
					caminho = "/health"
				}
				inicio := time.Now()
				codigo, err := statusDe200(ctx, cli, url+caminho)
				durs[i], falhas[i] = time.Since(inicio), err != nil || codigo >= 500
			}
		}()
	}
	for i := 0; i < cfg.Requisicoes; i++ {
		fila <- i
	}
	close(fila)
	wg.Wait()
	return avaliarCarga(durs, falhas, cfg)
}

func avaliarCarga(durs []time.Duration, falhas []bool, cfg ConfigEstresse) Check {
	const id = "carga"
	n5xx := 0
	for _, f := range falhas {
		if f {
			n5xx++
		}
	}
	ordenadas := append([]time.Duration(nil), durs...)
	sort.Slice(ordenadas, func(i, j int) bool { return ordenadas[i] < ordenadas[j] })
	p95 := ordenadas[(len(ordenadas)*95+99)/100-1]
	detalhe := fmt.Sprintf("%d requisições com %d conexões: %d com 5xx ou erro, p95 %s (limite %s)", cfg.Requisicoes, cfg.Conexoes, n5xx, p95.Round(time.Millisecond), cfg.P95Max)
	if n5xx > 0 || p95 > cfg.P95Max {
		causa := "p95 acima do limite"
		if n5xx > 0 {
			causa = "respostas 5xx"
		}
		return reprovado(id, causa+": "+detalhe)
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: detalhe}
}

// fotoDosDados lê o estado dos dados: o JSON do Tier 1 ou a contagem de linhas do Tier 2.
func fotoDosDados(ctx context.Context, d DepsEstresse, dados, slug string, tier int) (any, error) {
	if tier == 2 {
		db, err := bancoDoTier2(dados)
		if err != nil {
			return nil, err
		}
		sql := d.SQLite
		if sql == nil {
			sql = SQLiteCLI{}
		}
		return sql.Contagens(ctx, db)
	}
	return lerDadosTier1(dados, slug)
}

// checarReinicio reinicia o app três vezes com a mesma pasta de dados e confere que os dados continuam iguais.
func checarReinicio(ctx context.Context, cfg ConfigEstresse, d DepsEstresse, dados string, tier int, errTier error, base any) Check {
	const id = "reinicio"
	switch {
	case errTier != nil:
		return reprovado(id, errTier.Error())
	case tier == 3:
		return Check{ID: id, Status: StatusDispensado, Detalhe: "o reinício com dados vale só nos Tiers 1 e 2"}
	case base == nil:
		return reprovado(id, "sem foto dos dados antes do reinício: o app não subiu ou não gravou dados")
	}
	for i := 1; i <= 3; i++ {
		if err := reiniciarUmaVez(ctx, cfg, d, dados, tier, base); err != nil {
			if errors.Is(err, ErrSQLiteAusente) && cfg.SemSQLite != "" {
				return Check{ID: id, Status: StatusDispensado, Detalhe: "sqlite3 ausente; motivo: " + cfg.SemSQLite}
			}
			return reprovado(id, fmt.Sprintf("reinício %d: %v", i, err))
		}
	}
	return Check{ID: id, Status: StatusAprovado, Detalhe: "3 reinícios com os dados intactos"}
}

func reiniciarUmaVez(ctx context.Context, cfg ConfigEstresse, d DepsEstresse, dados string, tier int, base any) error {
	url, parar, err := d.Servir(ctx, cfg.Dest, dados)
	if err != nil {
		return err
	}
	defer parar()
	if err := esperarApp(ctx, d.HTTP, url); err != nil {
		return err
	}
	if codigo, err := statusDe200(ctx, d.HTTP, url+"/health"); err != nil || codigo != http.StatusOK {
		return fmt.Errorf("/health devolveu %d depois do reinício (%v)", codigo, err)
	}
	atual, err := fotoDosDados(ctx, d, dados, cfg.Slug, tier)
	switch {
	case err != nil:
		return err
	case !reflect.DeepEqual(base, atual):
		return errors.New("os dados mudaram depois do reinício")
	}
	return nil
}
