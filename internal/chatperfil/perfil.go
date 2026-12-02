// Package chatperfil descreve chats web (ChatGPT, Claude, Gemini e outros) como perfis
// declarativos: URL, recursos, seletores, passos de preparo e hosts de login. O perfil
// alimenta o driver genérico do studio-creator e nunca guarda senha, cookie ou token.
package chatperfil

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
)

var (
	// ErrPerfilInvalido sinaliza perfil que viola o contrato chat_perfil.v1.
	ErrPerfilInvalido = errors.New("chatperfil: perfil invalido")
	// ErrURLInsegura sinaliza url fora de https ou com host privado.
	ErrURLInsegura = errors.New("chatperfil: url deve usar https e host publico")
	// ErrSeletorAmbiguo sinaliza mais de um candidato para um seletor.
	ErrSeletorAmbiguo = errors.New("chatperfil: mais de um candidato; confirme com o operador")
	// ErrFumacaFalhou sinaliza teste de fumaça reprovado.
	ErrFumacaFalhou = errors.New("chatperfil: teste de fumaca falhou")
	// ErrPerfilNaoEncontrado sinaliza perfil ausente do armazém.
	ErrPerfilNaoEncontrado = errors.New("chatperfil: perfil nao encontrado")
)

// SchemaPerfil é a versão do contrato de perfil.
const SchemaPerfil = "chat_perfil.v1"

// Perfil descreve um chat web.
type Perfil struct {
	SchemaVersion string       `json:"schema_version"`
	ID            string       `json:"id"`
	Nome          string       `json:"nome"`
	URL           string       `json:"url"`
	Recursos      Recursos     `json:"recursos"`
	Seletores     Seletores    `json:"seletores"`
	Organizacao   *Organizacao `json:"organizacao,omitempty"`
	Preparo       []Acao       `json:"preparo,omitempty"`
	HostsLogin    []string     `json:"hosts_login,omitempty"`
	LimiteChars   int          `json:"limite_caracteres,omitempty"`
	EsperaRespSeg int          `json:"espera_resposta_seg"`
	Fumaca        *TesteFumaca `json:"teste_fumaca,omitempty"`
	MapeadoEm     string       `json:"mapeado_em,omitempty"`
}

// Recursos declara o que o chat suporta.
type Recursos struct {
	AnexarArquivo    bool `json:"anexar_arquivo"`
	BaixarZip        bool `json:"baixar_zip"`
	RenomearConversa bool `json:"renomear_conversa"`
	ModeloVisivel    bool `json:"modelo_visivel"`
}

// Seletores guarda os seletores CSS usados pelo driver.
type Seletores struct {
	CaixaTexto string `json:"caixa_texto"`
	Enviar     string `json:"enviar"`
	Parar      string `json:"parar,omitempty"`
	Resposta   string `json:"resposta"`
	Logado     string `json:"logado"`
	Anexo      string `json:"anexo,omitempty"`
	Download   string `json:"download,omitempty"`
}

// Organizacao guarda os seletores para renomear e fixar a conversa.
type Organizacao struct {
	Menu      string `json:"menu,omitempty"`
	Renomear  string `json:"renomear"`
	Confirmar string `json:"confirmar,omitempty"`
	Fixar     string `json:"fixar,omitempty"`
}

// Acao clica no primeiro botão cujo texto, em minúsculas, está na lista.
type Acao struct {
	ClicarTexto   []string `json:"clicar_texto"`
	TentativasMax int      `json:"tentativas_max"`
}

// TesteFumaca registra o resultado do teste de fumaça.
type TesteFumaca struct {
	Status    string `json:"status"`
	Em        string `json:"em"`
	DuracaoMs int64  `json:"duracao_ms"`
	Conta     string `json:"conta,omitempty"`
}

// Decodificar lê um perfil em JSON estrito (campo desconhecido reprova) e o valida.
func Decodificar(raw []byte) (Perfil, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p Perfil
	if err := dec.Decode(&p); err != nil {
		return Perfil{}, fmt.Errorf("%w: %v", ErrPerfilInvalido, err)
	}
	if dec.More() {
		return Perfil{}, fmt.Errorf("%w: texto após o JSON", ErrPerfilInvalido)
	}
	if err := Validar(p); err != nil {
		return Perfil{}, err
	}
	return p, nil
}

func invalido(formato string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrPerfilInvalido, fmt.Sprintf(formato, a...))
}

// Validar confere o contrato do perfil.
func Validar(p Perfil) error {
	if p.SchemaVersion != SchemaPerfil {
		return invalido("schema_version deve ser %s", SchemaPerfil)
	}
	if !IDValido(p.ID) {
		return invalido("id %q deve ter 2 a 32 caracteres de a-z, 0-9 e hifen", p.ID)
	}
	if strings.TrimSpace(p.Nome) == "" {
		return invalido("nome vazio")
	}
	if err := validarURL(p.URL); err != nil {
		return err
	}
	if p.EsperaRespSeg < 30 || p.EsperaRespSeg > 1800 {
		return invalido("espera_resposta_seg %d fora de 30 a 1800", p.EsperaRespSeg)
	}
	if p.LimiteChars < 0 {
		return invalido("limite_caracteres negativo")
	}
	if err := validarSeletores(p); err != nil {
		return err
	}
	return validarPreparoEHosts(p)
}

// IDValido aceita 2 a 32 caracteres de a-z, 0-9 e hifen.
func IDValido(id string) bool {
	return regexp.MustCompile(`^[a-z0-9-]{2,32}$`).MatchString(id) && !strings.Contains(id, "..")
}

func validarSeletores(p Perfil) error {
	s := p.Seletores
	obrigatorios := map[string]string{"caixa_texto": s.CaixaTexto, "enviar": s.Enviar, "resposta": s.Resposta, "logado": s.Logado}
	for _, nome := range []string{"caixa_texto", "enviar", "resposta", "logado"} {
		if strings.TrimSpace(obrigatorios[nome]) == "" {
			return invalido("seletor %s obrigatório", nome)
		}
	}
	if p.Recursos.AnexarArquivo && strings.TrimSpace(s.Anexo) == "" {
		return invalido("anexar_arquivo exige seletores.anexo")
	}
	if p.Recursos.BaixarZip && strings.TrimSpace(s.Download) == "" {
		return invalido("baixar_zip exige seletores.download")
	}
	if p.Recursos.RenomearConversa && (p.Organizacao == nil || strings.TrimSpace(p.Organizacao.Renomear) == "") {
		return invalido("renomear_conversa exige organizacao.renomear")
	}
	return nil
}

func validarPreparoEHosts(p Perfil) error {
	for i, a := range p.Preparo {
		vazio := true
		for _, t := range a.ClicarTexto {
			vazio = vazio && strings.TrimSpace(t) == ""
		}
		if vazio {
			return invalido("preparo[%d] sem clicar_texto", i)
		}
		if a.TentativasMax < 1 || a.TentativasMax > 40 {
			return invalido("preparo[%d].tentativas_max %d fora de 1 a 40", i, a.TentativasMax)
		}
	}
	host := regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)
	for _, h := range p.HostsLogin {
		if !host.MatchString(strings.ToLower(h)) {
			return invalido("hosts_login %q inválido", h)
		}
	}
	return nil
}

// ValidarURL confere que a url usa https, tem host público e não traz credencial.
func ValidarURL(raw string) error { return validarURL(raw) }

// validarURL exige https, host público e nenhuma credencial na url.
func validarURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return fmt.Errorf("%w: %q", ErrURLInsegura, raw)
	}
	if hostPrivado(strings.ToLower(u.Hostname())) {
		return fmt.Errorf("%w: host privado %q", ErrURLInsegura, u.Hostname())
	}
	if chave := chaveDeCredencial(u); chave != "" {
		return fmt.Errorf("%w: a query traz o par %q, que parece credencial", ErrURLInsegura, chave)
	}
	return nil
}

// chaveDeCredencial devolve a primeira chave da query com nome de credencial. O fragmento sempre conta.
func chaveDeCredencial(u *url.URL) string {
	if u.Fragment != "" {
		return "#fragmento"
	}
	for chave := range u.Query() {
		baixa := strings.ToLower(chave)
		for _, parte := range []string{"token", "key", "secret", "pass", "pwd", "senha", "auth", "session", "cookie", "jwt", "sid"} {
			if strings.Contains(baixa, parte) {
				return chave
			}
		}
	}
	return ""
}

func hostPrivado(h string) bool {
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") || strings.HasSuffix(h, ".localdomain") {
		return true
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}
