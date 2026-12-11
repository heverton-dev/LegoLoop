package runtimev5

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// NosAbertos lista, em ordem, os nós com estado aberto de todas as execuções gravadas em dir/.legoloop.
// Cada item tem a forma "execução:nó". Pasta ausente dá lista vazia e arquivo de estado ilegível é ignorado,
// porque a guarda de parada nunca pode travar a sessão por causa de lixo no disco.
func NosAbertos(dir string) ([]string, error) {
	execucoes, err := execucoesEm(dir)
	if err != nil {
		return nil, err
	}
	var abertos []string
	for _, ex := range execucoes {
		for id, st := range ex.Nos {
			if st.Estado == NoAberto {
				abertos = append(abertos, ex.RunID+":"+id)
			}
		}
	}
	sort.Strings(abertos)
	return abertos, nil
}

// execucoesEm lê todos os arquivos execucao-*.json de dir/.legoloop. Pasta ausente dá lista vazia e
// arquivo ilegível é pulado.
func execucoesEm(dir string) ([]Execucao, error) {
	pasta := filepath.Join(dir, ".legoloop")
	entradas, err := os.ReadDir(pasta)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var lista []Execucao
	for _, e := range entradas {
		n := e.Name()
		if !strings.HasPrefix(n, "execucao-") || !strings.HasSuffix(n, ".json") {
			continue
		}
		if ex, ok := lerExecucaoArquivo(filepath.Join(pasta, n)); ok {
			lista = append(lista, ex)
		}
	}
	return lista, nil
}

// lerExecucaoArquivo lê um arquivo de estado e diz se ele é válido.
func lerExecucaoArquivo(caminho string) (Execucao, bool) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Execucao{}, false
	}
	var ex Execucao
	return ex, json.Unmarshal(dados, &ex) == nil
}
