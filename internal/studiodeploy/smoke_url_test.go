package studiodeploy

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestSmokeRecusaURLComUsuarioESenha(t *testing.T) {
	cfg := ConfigSmoke{Slug: "agenda", URL: "https://usuario:segredo@agenda.exemplo.com/", Servico: "agenda_agenda", DirSaida: t.TempDir()}
	_, err := Smoke(context.Background(), cfg, DepsSmoke{SSH: (&sshGravador{}).runner(), Destino: "root@vps"})
	if !errors.Is(err, ErrSmokeEntrada) || strings.Contains(err.Error(), "segredo") {
		t.Fatalf("erro não pode citar a senha: %v", err)
	}
}

func TestURLSemSegredoCortaQueryEFragmento(t *testing.T) {
	u, err := url.Parse("https://agenda.exemplo.com/app?token=x&key=y#frag")
	if err != nil {
		t.Fatal(err)
	}
	if got := urlSemSegredo(u); got != "https://agenda.exemplo.com/app" {
		t.Fatalf("url limpa: %s", got)
	}
}
