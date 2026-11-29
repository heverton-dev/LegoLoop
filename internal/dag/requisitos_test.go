package dag_test

import (
	"errors"
	"testing"

	"github.com/heverton-dev/LegoLoop/internal/dag"
)

func TestParse_RequisitosValidos(t *testing.T) {
	raw := []byte(`{
		"name": "teste-com-requisitos",
		"requisitos": [
			{
				"nome": "ffmpeg",
				"obrigatorio": true,
				"deteccao": { "tipo": "binario_no_path", "alvo": "ffmpeg" },
				"instalacao": {
					"windows": "winget install ffmpeg",
					"linux": "apt install ffmpeg",
					"macos": "brew install ffmpeg"
				}
			}
		],
		"entradas": [
			{ "artefato": "script.json", "produzido_por": "roteiro", "comando": "legoloop executar" }
		],
		"nodes": [
			{ "id": "n1", "type": "skill", "ref": "minha-skill", "routing": {"mode": "manual", "model": "sonnet"}, "output": { "artifact": "a.txt", "gate": "file_exists('a.txt')" } }
		]
	}`)

	d, err := dag.Parse(raw)
	if err != nil {
		t.Fatalf("esperava sucesso no Parse, obteve: %v", err)
	}
	if len(d.Requisitos) != 1 || d.Requisitos[0].Nome != "ffmpeg" {
		t.Errorf("requisito não populado corretamente: %+v", d.Requisitos)
	}
	if len(d.Entradas) != 1 || d.Entradas[0].Artefato != "script.json" {
		t.Errorf("entrada não populada corretamente: %+v", d.Entradas)
	}
}

func TestParse_RequisitosInvalidos_DevolveErrRequisitoInvalido(t *testing.T) {
	casos := []struct {
		nome string
		json string
	}{
		{
			nome: "nome_vazio",
			json: `{"name":"x","requisitos":[{"nome":"","obrigatorio":true,"deteccao":{"tipo":"bin","alvo":"x"},"instalacao":{"windows":"w","linux":"l","macos":"m"}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
		{
			nome: "tipo_deteccao_vazio",
			json: `{"name":"x","requisitos":[{"nome":"f","obrigatorio":true,"deteccao":{"tipo":"","alvo":"x"},"instalacao":{"windows":"w","linux":"l","macos":"m"}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
		{
			nome: "alvo_deteccao_vazio",
			json: `{"name":"x","requisitos":[{"nome":"f","obrigatorio":true,"deteccao":{"tipo":"bin","alvo":""},"instalacao":{"windows":"w","linux":"l","macos":"m"}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
		{
			nome: "instalacao_windows_vazia",
			json: `{"name":"x","requisitos":[{"nome":"f","obrigatorio":true,"deteccao":{"tipo":"bin","alvo":"x"},"instalacao":{"windows":"","linux":"l","macos":"m"}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
		{
			nome: "instalacao_linux_vazia",
			json: `{"name":"x","requisitos":[{"nome":"f","obrigatorio":true,"deteccao":{"tipo":"bin","alvo":"x"},"instalacao":{"windows":"w","linux":"","macos":"m"}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
		{
			nome: "instalacao_macos_vazia",
			json: `{"name":"x","requisitos":[{"nome":"f","obrigatorio":true,"deteccao":{"tipo":"bin","alvo":"x"},"instalacao":{"windows":"w","linux":"l","macos":""}}],"nodes":[{"id":"n1","type":"skill","ref":"s","routing":{"mode":"manual","model":"sonnet"},"output":{"artifact":"a.txt"}}]}`,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			_, err := dag.Parse([]byte(tc.json))
			if err == nil {
				t.Fatalf("esperava erro para caso %s, mas passou", tc.nome)
			}
			if !errors.Is(err, dag.ErrRequisitoInvalido) {
				t.Fatalf("esperava ErrRequisitoInvalido, obteve: %v", err)
			}
		})
	}
}
