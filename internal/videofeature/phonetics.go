package videofeature

import "strings"

// NormalizePTBR aplica substituicoes foneticas deterministicas para evitar
// soletracao truncada ou alucinacoes no sintetizador neural PT-BR.
func NormalizePTBR(text string) string {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" {
		return ""
	}
	rules := [][2]string{
		{"QR Code Pix EMVCo", "código Pix oficial"},
		{"Pix EMVCo", "código Pix oficial"},
		{"EMVCo", "oficial do Banco Central"},
		{"QR Code", "código visual"},
		{"WhatsApp", "Uátis Ápi"},
		{"URL /r/", "link público do grupo "},
		{"/r/", "link público "},
		{"URL", "endereço"},
		{"KPIs", "indicadores"},
		{"KPI", "indicador"},
	}
	for _, rule := range rules {
		cleaned = strings.ReplaceAll(cleaned, rule[0], rule[1])
	}
	return strings.Join(strings.Fields(cleaned), " ")
}
