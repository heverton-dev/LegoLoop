package v5

import "testing"

func TestOndasGrafo(t *testing.T) {
	casos := []struct {
		nome   string
		codigo error
	}{
		{"onda_igual_a_dependencia", ErrV5Onda}, {"workers_1_com_paralelo", ErrV5Onda},
		{"ciclo", ErrV5Ciclo}, {"cluster_morto", ErrV5Referencia},
		{"id_no_invalido", ErrV5Estrutura}, {"eval_sem_guardrail", ErrV5Estrutura},
	}
	for _, k := range casos {
		exigeCodigo(t, k.nome, Validar(casoPorNome(t, k.nome), Opcoes{}), k.codigo)
	}
}

func TestReferenciasExtras(t *testing.T) {
	casos := map[string]func(map[string]any){
		"cluster inexistente":     func(r map[string]any) { no(r, 1)["cluster_id"] = "fantasma" },
		"dependência inexistente": func(r map[string]any) { no(r, 2)["depends_on"] = []any{"n99_x"} },
		"saída vazia":             func(r map[string]any) { no(r, 2)["output_contracts"] = []any{} },
	}
	for nome, f := range casos {
		if len(Validar(mutar(t, f), Opcoes{}).Erros) == 0 {
			t.Errorf("%s: esperava reprovação", nome)
		}
	}
	comGuardrail := func(r map[string]any) {
		no(r, 1)["execution_type"] = "async_sandbox_eval"
		no(r, 1)["safety_guardrail"] = "read-only no_auto_mutation"
	}
	exigeAprovado(t, "eval com guardrail", Validar(mutar(t, comGuardrail), Opcoes{}))
}
