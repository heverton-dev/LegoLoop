package fechar

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// minChavesProsa separa a prosa real do stub: a prosa do modelo tem 14 chaves.
const minChavesProsa = 3

// slugCurto tira o prefixo da marca: o dossiê usa o nome sem "legoloop-".
func slugCurto(slug string) string {
	return strings.TrimPrefix(slug, "legoloop-")
}

// exigirDossie aceita só o PDF deste Processo: AAAA-MM-DD_DOSSIE_<slug>.pdf em docs/dossies.
func exigirDossie(repoDir, slug string) (string, error) {
	dir := filepath.Join(repoDir, "docs", "dossies")
	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}_DOSSIE_` + regexp.QuoteMeta(slugCurto(slug)) + `\.pdf$`)
	entradas, _ := os.ReadDir(dir)
	var achado string
	for _, e := range entradas {
		if !e.IsDir() && re.MatchString(e.Name()) && e.Name() > achado {
			achado = e.Name()
		}
	}
	if achado != "" {
		return filepath.Join(dir, achado), nil
	}
	alvo := filepath.Join(dir, "<data>_DOSSIE_"+slugCurto(slug)+".pdf")
	return alvo, erroAusente(repoDir, "dossiê PDF", alvo)
}

// exigirProsa aceita só a prosa deste Processo: AAAA-MM-DD_PROSA_<slug>.json em docs/dags.
// Recusa a prosa que não é objeto JSON ou que tem menos de minChavesProsa chaves.
func exigirProsa(repoDir, slug string) (string, error) {
	dir := filepath.Join(repoDir, "docs", "dags")
	re := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}_PROSA_` + regexp.QuoteMeta(slugCurto(slug)) + `\.json$`)
	entradas, _ := os.ReadDir(dir)
	var achado string
	for _, e := range entradas {
		if !e.IsDir() && re.MatchString(e.Name()) && e.Name() > achado {
			achado = e.Name()
		}
	}
	if achado == "" {
		alvo := filepath.Join(dir, "<data>_PROSA_"+slugCurto(slug)+".json")
		return alvo, erroAusente(repoDir, "prosa do dossiê", alvo)
	}
	caminho := filepath.Join(dir, achado)
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return caminho, erroAusente(repoDir, "prosa do dossiê", caminho)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(dados, &obj); err != nil {
		return caminho, erroStub(repoDir, "prosa do dossiê", caminho, "JSON inválido")
	}
	if len(obj) < minChavesProsa {
		return caminho, erroStub(repoDir, "prosa do dossiê", caminho, fmt.Sprintf("%d chaves, mínimo %d", len(obj), minChavesProsa))
	}
	return caminho, nil
}

// fecharDossie exige o PDF e, com Auditor, o audita (o Auditor é o verificador do dossiê).
func fecharDossie(d *Deps, slug string) (string, error) {
	pdf, err := exigirDossie(d.RepoDir, slug)
	if err != nil {
		return pdf, err
	}
	if d.Auditor == nil {
		return pdf, nil
	}
	if ok, err := d.Auditor(pdf); err != nil || !ok {
		return pdf, fmt.Errorf("%w: auditoria do dossiê %s (ok=%v, err=%v)", ErrPortaoFalhou, relativo(d.RepoDir, pdf), ok, err)
	}
	return pdf, nil
}

func fecharProsa(d *Deps, slug string) (string, error) {
	return exigirProsa(d.RepoDir, slug)
}
