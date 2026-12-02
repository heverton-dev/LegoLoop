package studioarchitect

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

// nomePacote devolve studio-<slug>.zip (AC-TAXONOMY-001).
func nomePacote(slug string) string { return "studio-" + slug + ".zip" }

// arquivosDoProcesso lista os artefatos que o Processo grava na raiz de dest.
// Eles descrevem o trabalho e nunca entram no pacote.
func arquivosDoProcesso() []string {
	return []string{"porte.json", "especificacao.md", "especificacao.json", "fundacao.json", "fatias.json", "gate.json", "visual.json"}
}

// obrigatorios lista os arquivos que o pacote exige na raiz do zip, além de web/.
func obrigatorios() []string {
	return []string{"Dockerfile", "docker-stack.yml", "go.mod", "studio-app.json", ".env.example", "AGENTS.md", "build.bat", "build.sh", "COMO_INSTALAR.md"}
}

// gateLido reúne o gate.json validado, o momento dele e a hora de gravação do arquivo.
type gateLido struct {
	res       ResultadoGate
	momento   time.Time
	gravadoEm time.Time
}

// Empacotar executa a última parte do nó n05: com o gate aprovado e atual, grava
// dest/studio-<slug>.zip sem pasta wrapper e sem os artefatos do Processo, e
// registra o pacote em gate.json. O zip é determinístico: ordem alfabética e a
// data do gate em todas as entradas.
func Empacotar(cfg Config) (string, error) {
	if !slugValido(cfg.Slug) {
		return "", fmt.Errorf("%w: %q", ErrSlugInvalido, cfg.Slug)
	}
	gate, err := lerGateAprovado(cfg)
	if err != nil {
		return "", err
	}
	if c := checarProibidos(cfg.Dest); c.Status != statusAprovado {
		return "", fmt.Errorf("%w: %s", ErrArquivoProibido, c.Detalhe)
	}
	nome := nomePacote(cfg.Slug)
	arqs, err := listarPacote(cfg.Dest, nome)
	if err != nil {
		return "", err
	}
	if err := validarConteudo(cfg.Dest, arqs, gate.gravadoEm); err != nil {
		return "", err
	}
	if err := gravarZip(cfg.Dest, nome, arqs, gate.momento); err != nil {
		return "", err
	}
	gate.res.Pacote = nome
	if err := gravarJSON(cfg.Dest, arquivoGate, gate.res); err != nil {
		return "", err
	}
	return nome, nil
}

// lerGateAprovado lê gate.json e recusa o que não prova um gate aprovado.
func lerGateAprovado(cfg Config) (gateLido, error) {
	st, err := os.Stat(filepath.Join(cfg.Dest, arquivoGate))
	if err != nil {
		return gateLido{}, fmt.Errorf("%w: %s: %w", ErrGateReprovado, arquivoGate, err)
	}
	raw, err := lerDentro(cfg.Dest, arquivoGate)
	if err != nil {
		return gateLido{}, fmt.Errorf("%w: %s: %w", ErrGateReprovado, arquivoGate, err)
	}
	var res ResultadoGate
	if err := json.Unmarshal(raw, &res); err != nil {
		return gateLido{}, fmt.Errorf("%w: %s inválido: %v", ErrGateReprovado, arquivoGate, err)
	}
	if p := problemaGate(res, cfg.Slug); p != "" {
		return gateLido{}, fmt.Errorf("%w: %s", ErrGateReprovado, p)
	}
	momento, _ := time.Parse(time.RFC3339, res.Timestamp)
	return gateLido{res: res, momento: momento, gravadoEm: st.ModTime()}, nil
}

// problemaGate devolve o defeito do gate ou texto vazio se ele prova aprovação.
func problemaGate(res ResultadoGate, slug string) string {
	switch {
	case res.Slug != slug:
		return fmt.Sprintf("gate.json é do slug %q", res.Slug)
	case res.Status != statusAprovado:
		return "status " + res.Status
	case len(res.Checks) == 0:
		return "gate.json sem checks"
	}
	for _, c := range res.Checks {
		if c.Status != statusAprovado && c.Status != statusDispensado {
			return fmt.Sprintf("check %s com status %q", c.ID, c.Status)
		}
		if c.Status == statusDispensado && c.Detalhe == "" {
			return "dispensa sem motivo em " + c.ID
		}
	}
	if _, err := time.Parse(time.RFC3339, res.Timestamp); err != nil {
		return "timestamp fora de RFC 3339"
	}
	return ""
}

// excluidoDoPacote reconhece o que fica fora do zip: artefatos do Processo na raiz,
// o próprio zip e o temporário dele.
func excluidoDoPacote(rel, nomeZip string) bool {
	return rel == nomeZip || rel == nomeZip+".tmp" || slices.Contains(arquivosDoProcesso(), rel)
}

// listarPacote lista os arquivos regulares do pacote em ordem alfabética, com
// barra normal, sem entrar em .git nem em node_modules.
func listarPacote(dest, nomeZip string) ([]string, error) {
	var arqs []string
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(dest, p)
		rel = filepath.ToSlash(rel)
		if d.Type().IsRegular() && !excluidoDoPacote(rel, nomeZip) {
			arqs = append(arqs, rel)
		}
		return nil
	})
	sort.Strings(arqs)
	return arqs, err
}

// validarConteudo exige os arquivos obrigatórios e nenhum arquivo alterado depois do gate.
func validarConteudo(dest string, arqs []string, gateEm time.Time) error {
	if falta := arquivosFaltando(arqs); len(falta) > 0 {
		return fmt.Errorf("%w: %s", ErrPacoteIncompleto, strings.Join(falta, ", "))
	}
	if velhos := alteradosDepois(dest, arqs, gateEm); len(velhos) > 0 {
		return fmt.Errorf("%w: alterado depois do gate: %s", ErrGateDesatualizado, strings.Join(limitar(velhos, limiteAchados), ", "))
	}
	return nil
}

func arquivosFaltando(arqs []string) []string {
	tem := map[string]bool{}
	comWeb := false
	for _, a := range arqs {
		tem[a] = true
		comWeb = comWeb || strings.HasPrefix(a, "web/")
	}
	var falta []string
	for _, o := range obrigatorios() {
		if !tem[o] {
			falta = append(falta, o)
		}
	}
	if !comWeb {
		falta = append(falta, "web/")
	}
	return falta
}

// alteradosDepois lista os arquivos com data de modificação posterior à do gate.json.
func alteradosDepois(dest string, arqs []string, gateEm time.Time) []string {
	var velhos []string
	for _, a := range arqs {
		st, err := os.Stat(filepath.Join(dest, filepath.FromSlash(a)))
		if err != nil || st.ModTime().After(gateEm) {
			velhos = append(velhos, a)
		}
	}
	return velhos
}

// gravarZip monta o zip em memória e o grava com temp e rename.
func gravarZip(dest, nome string, arqs []string, mod time.Time) error {
	var buf bytes.Buffer
	if err := escreverZip(&buf, dest, arqs, mod); err != nil {
		return err
	}
	return gravarBytes(dest, nome, buf.Bytes())
}

// escreverZip escreve cada arquivo de arqs com o nome relativo, sem pasta wrapper.
func escreverZip(w io.Writer, dest string, arqs []string, mod time.Time) error {
	zw := zip.NewWriter(w)
	for _, rel := range arqs {
		raw, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		h := &zip.FileHeader{Name: rel, Method: zip.Deflate, Modified: mod.UTC()}
		h.SetMode(0o644)
		cw, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := cw.Write(raw); err != nil {
			return err
		}
	}
	return zw.Close()
}
