package v5

// Verificadores escritos à mão para os padrões do schema v5.3, sem regexp global.

func ehMinuscula(r byte) bool { return r >= 'a' && r <= 'z' }

func ehDigito(r byte) bool { return r >= '0' && r <= '9' }

// dagIDValido confere ^[a-z0-9][a-z0-9-]*$ com ao menos 3 caracteres.
func dagIDValido(s string) bool {
	if len(s) < 3 || s[0] == '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !ehMinuscula(s[i]) && !ehDigito(s[i]) && s[i] != '-' {
			return false
		}
	}
	return true
}

// versaoValida confere ^5\.[3-9]\.[0-9]+$.
func versaoValida(s string) bool {
	if len(s) < 5 || s[:2] != "5." || s[2] < '3' || s[2] > '9' || s[3] != '.' {
		return false
	}
	return soDigitos(s[4:])
}

func soDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !ehDigito(s[i]) {
			return false
		}
	}
	return true
}

// idNoValido confere ^n[0-9]{2,3}_[a-z0-9_]+$.
func idNoValido(s string) bool {
	if len(s) < 5 || s[0] != 'n' {
		return false
	}
	d := 1
	for d < len(s) && ehDigito(s[d]) {
		d++
	}
	if n := d - 1; n < 2 || n > 3 || d >= len(s)-1 || s[d] != '_' {
		return false
	}
	for i := d + 1; i < len(s); i++ {
		if !ehMinuscula(s[i]) && !ehDigito(s[i]) && s[i] != '_' {
			return false
		}
	}
	return true
}
