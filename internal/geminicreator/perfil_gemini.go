package geminicreator

import (
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/heverton-dev/LegoLoop/internal/chatperfil"
)

//go:embed perfil_gemini.json
var perfilGeminiFS embed.FS

// IDPerfilGemini é o id do perfil embutido. O alvo chrome sem --perfil usa este perfil.
const IDPerfilGemini = "gemini"

// PerfilGemini devolve o perfil embutido do Gemini Web: seletores, preparo do modo executor,
// organização da conversa e hosts de login. O DriverChrome opera esse perfil com os mesmos
// seletores; um teste confere que os dois não se afastam.
func PerfilGemini() (chatperfil.Perfil, error) {
	raw, err := perfilGeminiFS.ReadFile("perfil_gemini.json")
	if err != nil {
		return chatperfil.Perfil{}, err
	}
	return chatperfil.Decodificar(raw)
}

// driverDoPerfil escolhe o driver do alvo chrome. Vazio e "gemini" usam o DriverChrome; outro
// id vem do armaém de perfis (chat-perfil mapear).
func driverDoPerfil(cfg Config) (Driver, error) {
	id := strings.TrimSpace(cfg.Perfil)
	if id == "" || id == IDPerfilGemini {
		return &DriverChrome{Porta: cfg.PortaCDP}, nil
	}
	dir := cfg.DirPerfis
	if dir == "" {
		var err error
		if dir, err = chatperfil.DirPadrao(); err != nil {
			return nil, err
		}
	}
	p, err := chatperfil.NovoArmazem(dir).Carregar(id)
	switch {
	case errors.Is(err, chatperfil.ErrPerfilNaoEncontrado):
		return nil, fmt.Errorf("%w: perfil %q fora do armaém; rode chat-perfil mapear", ErrEntradaInvalida, id)
	case err != nil:
		return nil, fmt.Errorf("%w: perfil %q: %v", ErrEntradaInvalida, id, err)
	}
	return NovoDriverPerfil(p, DepsDriver{Porta: cfg.PortaCDP}), nil
}
