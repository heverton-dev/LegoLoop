package geminicreator

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

// dialogoFalso registra a ordem dos prompts e devolve uma resposta nova a cada espera.
type dialogoFalso struct {
	enviados     []string
	anteriores   []string
	erroEnviar   error
	erroAguardar error
	falhaNoEnvio int // número do envio que falha (base 1); 0 não falha
}

func (f *dialogoFalso) Enviar(_ context.Context, prompt string) error {
	f.enviados = append(f.enviados, prompt)
	if f.falhaNoEnvio > 0 && len(f.enviados) == f.falhaNoEnvio {
		return f.erroEnviar
	}
	return nil
}

func (f *dialogoFalso) Aguardar(_ context.Context, _ time.Duration, anterior string) (string, error) {
	f.anteriores = append(f.anteriores, anterior)
	if f.erroAguardar != nil {
		return "", f.erroAguardar
	}
	return fmt.Sprintf("resposta-%d", len(f.enviados)), nil
}

func ptrInt(n int) *int { return &n }

func TestMotorRodadasGrupoPadraoComRodadasEFinais(t *testing.T) {
	f := &dialogoFalso{}
	sol := Solicitacao{
		RodadasAprimoramento: 2,
		PromptsPorRodada:     []string{"ideias", "implementar"},
		PromptsFinais:        []string{"final"},
	}
	resposta, res := "inicial", &ResultadoItem{}
	if err := ExecutarRodadas(context.Background(), f, sol, &resposta, res); err != nil {
		t.Fatal(err)
	}
	quer := []string{"ideias", "implementar", "ideias", "implementar", "final"}
	if !reflect.DeepEqual(f.enviados, quer) || res.RodadasExecutadas != 2 || resposta != "resposta-5" {
		t.Fatalf("enviados=%v rodadas=%d resposta=%s", f.enviados, res.RodadasExecutadas, resposta)
	}
	if f.anteriores[0] != "inicial" || f.anteriores[1] != "resposta-1" {
		t.Fatalf("a espera deve receber a resposta anterior: %v", f.anteriores)
	}
}

func TestMotorRodadasGruposComRodadasEIteracoesProprias(t *testing.T) {
	f := &dialogoFalso{}
	sol := Solicitacao{RodadasAprimoramento: 1, GruposPrompts: []GrupoPrompt{
		{Prompt: "direto", Rodadas: ptrInt(2)},
		{Prompt: "base", PromptsPorRodada: []ItemPrompt{{Prompt: "a", Iteracoes: ptrInt(2)}, {Prompt: "  "}}, PromptsFinais: []ItemPrompt{{Prompt: "z"}}},
	}}
	resposta, res := "", &ResultadoItem{}
	if err := ExecutarRodadas(context.Background(), f, sol, &resposta, res); err != nil {
		t.Fatal(err)
	}
	quer := []string{"direto", "direto", "base", "a", "a", "z"}
	if !reflect.DeepEqual(f.enviados, quer) || res.RodadasExecutadas != 3 {
		t.Fatalf("enviados=%v rodadas=%d", f.enviados, res.RodadasExecutadas)
	}
}

func TestMotorRodadasSemPromptsUsaOsPadroes(t *testing.T) {
	f := &dialogoFalso{}
	resposta, res := "", &ResultadoItem{}
	if err := ExecutarRodadas(context.Background(), f, Solicitacao{RodadasAprimoramento: 1}, &resposta, res); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.enviados, []string{PromptSolicitarIdeias, PromptImplementarIdeias}) {
		t.Fatalf("enviados=%v", f.enviados)
	}
}

func TestMotorRodadasPropagaErros(t *testing.T) {
	boom := errors.New("boom")
	sol := Solicitacao{RodadasAprimoramento: 2, PromptsPorRodada: []string{"a"}, PromptsFinais: []string{"z"}}
	casos := map[string]*dialogoFalso{
		"envio":  {erroEnviar: boom, falhaNoEnvio: 2},
		"espera": {erroAguardar: boom},
	}
	for nome, f := range casos {
		resposta, res := "", &ResultadoItem{}
		if err := ExecutarRodadas(context.Background(), f, sol, &resposta, res); !errors.Is(err, boom) {
			t.Fatalf("%s: esperava boom, obteve %v", nome, err)
		}
	}
	direto := Solicitacao{GruposPrompts: []GrupoPrompt{{Prompt: "d", Rodadas: ptrInt(1)}}}
	resposta, res := "", &ResultadoItem{}
	if err := ExecutarRodadas(context.Background(), &dialogoFalso{erroAguardar: boom}, direto, &resposta, res); !errors.Is(err, boom) {
		t.Fatalf("prompt direto: esperava boom, obteve %v", err)
	}
}
