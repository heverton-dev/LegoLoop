package mcp

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const arquivoDAGProcesso = "pipe" + "line.dag.json"
const arquivoTriagemProcesso = "triagem.json"

type dagResumo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Nodes       []struct {
		ID         string   `json:"id"`
		Name       string   `json:"name"`
		Ref        string   `json:"ref"`
		ContextIn  []string `json:"context_in"`
		ContextOut []string `json:"context_out"`
		Output     struct {
			Artifact string `json:"artifact"`
		} `json:"output"`
	} `json:"nodes"`
}

type triagemResumo struct {
	Processo string `json:"processo"`
	Regras   []struct {
		ComandosCLI []string `json:"comandos_cli"`
	} `json:"regras_deterministicas"`
	Etapas []struct {
		ID            string   `json:"id"`
		PalavrasChave []string `json:"palavras_chave"`
		SlashCommand  string   `json:"slash_command"`
		FlagCLI       string   `json:"flag_cli"`
	} `json:"etapas"`
}

func indexarDiretorioProcessos(root string, destino map[string]SkillItem) error {
	entradas, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	for _, ent := range entradas {
		if !ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
			continue
		}
		dir := filepath.Join(root, ent.Name())
		dagPath := filepath.Join(dir, arquivoDAGProcesso)
		if _, stErr := os.Stat(dagPath); stErr != nil {
			continue
		}
		item, err := lerProcessoIndexado(dir, dagPath)
		if err != nil || item.ID == "" {
			continue
		}
		mesclarProcesso(destino, item)
	}
	return nil
}

func lerProcessoIndexado(dir, dagPath string) (SkillItem, error) {
	bruto, err := os.ReadFile(dagPath)
	if err != nil {
		return SkillItem{}, err
	}
	var doc dagResumo
	if err := json.Unmarshal(bruto, &doc); err != nil {
		return SkillItem{}, err
	}
	slug := strings.TrimSpace(doc.ID)
	if slug == "" {
		slug = filepath.Base(dir)
	}
	nome := strings.TrimSpace(doc.Name)
	if nome == "" {
		nome = slug
	}
	etapas, subs, artefatos := extrairMetadadosDAG(doc)
	chaves, comandos := lerTriagemProcesso(filepath.Join(dir, arquivoTriagemProcesso))
	return SkillItem{
		ID:            slug,
		Nome:          nome,
		Tier:          "Ouro",
		Natureza:      "Processo Canônico",
		Categoria:     "processo",
		Resumo:        strings.TrimSpace(doc.Description),
		DAGPath:       dagPath,
		Etapas:        etapas,
		PalavrasChave: chaves,
		Comandos:      comandos,
		Subprocessos:  subs,
		Artefatos:     artefatos,
	}, nil
}

func extrairMetadadosDAG(doc dagResumo) ([]string, []string, []string) {
	var etapas, subs, artefatos []string
	for _, n := range doc.Nodes {
		rotulo := strings.TrimSpace(n.ID + " " + n.Name)
		if rotulo != "" {
			etapas = append(etapas, rotulo)
		}
		if ref := strings.TrimSpace(n.Ref); ref != "" {
			subs = append(subs, ref)
		}
		artefatos = append(artefatos, n.ContextIn...)
		artefatos = append(artefatos, n.ContextOut...)
		if art := strings.TrimSpace(n.Output.Artifact); art != "" {
			artefatos = append(artefatos, art)
		}
	}
	return unificarTextos(etapas), unificarTextos(subs), unificarTextos(artefatos)
}

func lerTriagemProcesso(caminho string) ([]string, []string) {
	bruto, err := os.ReadFile(caminho)
	if err != nil {
		return nil, nil
	}
	var tri triagemResumo
	if err := json.Unmarshal(bruto, &tri); err != nil {
		return nil, nil
	}
	var chaves, comandos []string
	for _, r := range tri.Regras {
		comandos = append(comandos, r.ComandosCLI...)
	}
	for _, et := range tri.Etapas {
		chaves = append(chaves, et.PalavrasChave...)
		if s := strings.TrimSpace(et.SlashCommand); s != "" {
			comandos = append(comandos, s)
		}
		if f := strings.TrimSpace(et.FlagCLI); f != "" {
			comandos = append(comandos, f)
		}
	}
	return unificarTextos(chaves), unificarTextos(comandos)
}

func mesclarProcesso(destino map[string]SkillItem, proc SkillItem) {
	atual, existe := destino[proc.ID]
	if !existe {
		destino[proc.ID] = proc
		return
	}
	if strings.TrimSpace(atual.Resumo) == "" {
		atual.Resumo = proc.Resumo
	}
	atual.DAGPath = proc.DAGPath
	atual.Etapas = unificarTextos(append(atual.Etapas, proc.Etapas...))
	atual.PalavrasChave = unificarTextos(append(atual.PalavrasChave, proc.PalavrasChave...))
	atual.Comandos = unificarTextos(append(atual.Comandos, proc.Comandos...))
	atual.Subprocessos = unificarTextos(append(atual.Subprocessos, proc.Subprocessos...))
	atual.Artefatos = unificarTextos(append(atual.Artefatos, proc.Artefatos...))
	destino[proc.ID] = atual
}

func unificarTextos(lista []string) []string {
	var res []string
	vistos := make(map[string]bool, len(lista))
	for _, s := range lista {
		limpo := strings.TrimSpace(s)
		if limpo == "" || vistos[limpo] {
			continue
		}
		vistos[limpo] = true
		res = append(res, limpo)
	}
	return res
}

func renderizarResumoProcesso(item SkillItem) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", item.Nome)
	if item.Resumo != "" {
		fmt.Fprintf(&b, "%s\n\n", item.Resumo)
	}
	if item.DAGPath != "" {
		fmt.Fprintf(&b, "- DAG: `%s`\n", item.DAGPath)
	}
	if len(item.Comandos) > 0 {
		fmt.Fprintf(&b, "- Comandos: %s\n", strings.Join(item.Comandos, ", "))
	}
	if len(item.Subprocessos) > 0 {
		fmt.Fprintf(&b, "- Subprocessos: %s\n", strings.Join(item.Subprocessos, ", "))
	}
	if len(item.Etapas) > 0 {
		b.WriteString("\n## Etapas\n")
		for _, et := range item.Etapas {
			fmt.Fprintf(&b, "- %s\n", et)
		}
	}
	return b.String()
}

func calcularAssinaturaFontes(skillDirs, processoDirs []string) string {
	var registros []string
	for _, root := range skillDirs {
		registros = append(registros, coletarAssinaturaSkills(root)...)
	}
	for _, root := range processoDirs {
		registros = append(registros, coletarAssinaturaProcessos(root)...)
	}
	sort.Strings(registros)
	h := sha256.New()
	for _, r := range registros {
		h.Write([]byte(r))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func coletarAssinaturaSkills(root string) []string {
	var reg []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(d.Name(), "SKILL.md") {
			if info, iErr := d.Info(); iErr == nil {
				reg = append(reg, fmt.Sprintf("S|%s|%d|%d", path, info.Size(), info.ModTime().UnixNano()))
			}
		}
		return nil
	})
	if err != nil {
		return nil
	}
	return reg
}

func coletarAssinaturaProcessos(root string) []string {
	var reg []string
	entradas, err := os.ReadDir(root)
	if err != nil {
		return reg
	}
	for _, ent := range entradas {
		if !ent.IsDir() || strings.HasPrefix(ent.Name(), ".") {
			continue
		}
		for _, nome := range []string{arquivoDAGProcesso, arquivoTriagemProcesso} {
			p := filepath.Join(root, ent.Name(), nome)
			if info, stErr := os.Stat(p); stErr == nil {
				reg = append(reg, fmt.Sprintf("P|%s|%d|%d", p, info.Size(), info.ModTime().UnixNano()))
			}
		}
	}
	return reg
}
