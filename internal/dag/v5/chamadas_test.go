package v5

import "testing"

func TestChamadasIdentidade(t *testing.T) {
	exigeCodigo(t, "legacy_id_duplicado", Validar(casoPorNome(t, "legacy_id_duplicado"), Opcoes{}), ErrV5Duplicado)
	exigeCodigo(t, "mcp_call_sem_campos", Validar(casoPorNome(t, "mcp_call_sem_campos"), Opcoes{}), ErrV5Chamada)
	exigeAprovado(t, "subprocess_zero", Validar(casoPorNome(t, "subprocess_zero"), Opcoes{}))
}

func mcpNo2(m any) func(r map[string]any) {
	return func(r map[string]any) {
		no(r, 1)["execution_type"] = "mcp_call"
		no(r, 1)["mcp_call"] = m
	}
}

func TestChamadasMCP(t *testing.T) {
	ruins := map[string]any{
		"server vazio":  map[string]any{"server": "", "tool": "t"},
		"tool ausente":  map[string]any{"server": "s"},
		"não objeto":    "s/t",
		"server número": map[string]any{"server": 1, "tool": "t"},
	}
	for nome, m := range ruins {
		exigeCodigo(t, nome, Validar(mutar(t, mcpNo2(m)), Opcoes{}), ErrV5Chamada)
	}
	exigeAprovado(t, "mcp válido", Validar(mutar(t, mcpNo2(map[string]any{"server": "ws", "tool": "bash"})), Opcoes{}))
}

func TestIDsDuplicados(t *testing.T) {
	duplicado := func(r map[string]any) { no(r, 2)["id"] = "n02_core_transform_a" }
	exigeCodigo(t, "id repetido", Validar(mutar(t, duplicado), Opcoes{}), ErrV5Duplicado)
	unico := func(r map[string]any) { no(r, 1)["legacy_id"] = "A"; no(r, 2)["legacy_id"] = "B" }
	exigeAprovado(t, "legacy_id únicos", Validar(mutar(t, unico), Opcoes{}))
}
