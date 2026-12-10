package v5

// obj é um objeto JSON lido como árvore genérica.
type obj = map[string]any

func objeto(m obj, k string) (obj, bool) {
	v, ok := m[k].(map[string]any)
	return v, ok
}

func lista(m obj, k string) ([]any, bool) {
	v, ok := m[k].([]any)
	return v, ok
}

func texto(m obj, k string) (string, bool) {
	v, ok := m[k].(string)
	return v, ok
}

func booleano(m obj, k string) (bool, bool) {
	v, ok := m[k].(bool)
	return v, ok
}

// inteiro lê um número JSON sem parte fracionária.
func inteiro(m obj, k string) (int, bool) {
	f, ok := m[k].(float64)
	if !ok || f != float64(int64(f)) || f > 1e9 || f < -1e9 {
		return 0, false
	}
	return int(f), true
}

func textoOuVazio(m obj, k string) string {
	s, _ := texto(m, k)
	return s
}
