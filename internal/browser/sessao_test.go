package browser

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type sessaoFalsa struct {
	navURL   string
	navErr   error
	evalResp string
	evalErr  error
	fechou   bool
}

func (s *sessaoFalsa) Navegar(_ context.Context, destino string) error {
	s.navURL = destino
	return s.navErr
}

func (s *sessaoFalsa) AnexarArquivos(_ context.Context, _ string, _ []string) error {
	return nil
}

func (s *sessaoFalsa) Avaliar(_ context.Context, _ string) (string, error) {
	return s.evalResp, s.evalErr
}

func (s *sessaoFalsa) Fechar() error {
	s.fechou = true
	return nil
}

func TestVerificarSessaoAutenticadoGravaRecibo(t *testing.T) {
	home := t.TempDir()
	saida := t.TempDir()
	if err := SalvarEstado(home, EstadoNavegador{
		PerfilDiretorio: "Profile 4",
		PerfilNome:      "Claudia",
		Porta:           9222,
	}); err != nil {
		t.Fatal(err)
	}
	sess := &sessaoFalsa{evalResp: "OK"}
	fixo := time.Date(2026, 12, 1, 16, 0, 0, 0, time.UTC)

	recibo, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home:     home,
		DirSaida: saida,
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "http://127.0.0.1:9222", nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return sess, nil
		},
		Agora: func() time.Time { return fixo },
	})
	if err != nil {
		t.Fatalf("VerificarSessao falhou: %v", err)
	}
	if !recibo.Autenticado || recibo.Status != "pronto" {
		t.Fatalf("recibo inesperado: %+v", recibo)
	}
	if recibo.PerfilDiretorio != "Profile 4" || recibo.PerfilNome != "Claudia" {
		t.Fatalf("perfil nao herdado do estado salvo: %+v", recibo)
	}
	if recibo.SchemaVersion != SchemaReciboSessao || recibo.VerificadoEm != "2026-12-01T16:00:00Z" {
		t.Fatalf("metadados do recibo inesperados: %+v", recibo)
	}
	if !sess.fechou || sess.navURL != URLVerificacaoPadrao {
		t.Fatalf("sessao nao navegou/fechou corretamente: nav=%q fechou=%v", sess.navURL, sess.fechou)
	}

	raw, err := os.ReadFile(filepath.Join(saida, "BROWSER_SESSION.json"))
	if err != nil {
		t.Fatalf("BROWSER_SESSION.json nao gravado: %v", err)
	}
	var salvo ReciboSessao
	if err := json.Unmarshal(raw, &salvo); err != nil {
		t.Fatalf("JSON invalido em BROWSER_SESSION.json: %v", err)
	}
	if !salvo.Autenticado || salvo.Status != "pronto" || salvo.CDPURL != "http://127.0.0.1:9222" {
		t.Fatalf("recibo salvo divergente: %+v", salvo)
	}
}

func TestVerificarSessaoBloqueadaRetornaErroEGravaRecibo(t *testing.T) {
	home := t.TempDir()
	saida := t.TempDir()
	abriu := false
	var perfilAberto string

	recibo, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home:            home,
		DirSaida:        saida,
		PerfilDiretorio: "Profile 2",
		PerfilNome:      "Trabalho",
		URLAlvo:         "https://gemini.google.com/app",
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "", ErrNavegadorFechado
		},
		AbrirNavegador: func(_ context.Context, opts OpcoesAbertura) error {
			abriu = true
			perfilAberto = opts.PerfilDiretorio
			return nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return &sessaoFalsa{evalResp: "BLOQUEADO"}, nil
		},
	})
	if !errors.Is(err, ErrSessaoBloqueada) {
		t.Fatalf("esperado ErrSessaoBloqueada, obtido: %v", err)
	}
	if !abriu || perfilAberto != "Profile 2" {
		t.Fatalf("deveria abrir navegador com Profile 2: abriu=%v perfil=%q", abriu, perfilAberto)
	}
	if recibo.Autenticado || recibo.Status != "login_necessario" {
		t.Fatalf("recibo bloqueado inesperado: %+v", recibo)
	}
	if _, statErr := os.Stat(filepath.Join(saida, "BROWSER_SESSION.json")); statErr != nil {
		t.Fatalf("BROWSER_SESSION.json deveria ser gravado mesmo bloqueado: %v", statErr)
	}
}

func TestVerificarSessaoErrosConexaoENavegacao(t *testing.T) {
	home := t.TempDir()
	if _, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home: home,
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "", ErrNavegadorFechado
		},
		AbrirNavegador: func(_ context.Context, _ OpcoesAbertura) error {
			return ErrNavegadorNaoEncontrado
		},
	}); !errors.Is(err, ErrNavegadorNaoEncontrado) {
		t.Fatalf("esperado ErrNavegadorNaoEncontrado, obtido: %v", err)
	}

	if _, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home: home,
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "http://127.0.0.1:9222", nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return nil, errors.New("falha ws")
		},
	}); err == nil {
		t.Fatalf("esperado erro de conexao CDP")
	}

	if _, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home: home,
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "http://127.0.0.1:9222", nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return &sessaoFalsa{navErr: errors.New("nav err")}, nil
		},
	}); err == nil {
		t.Fatalf("esperado erro de navegacao")
	}

	if _, err := VerificarSessao(context.Background(), OpcoesVerificacao{
		Home: home,
		ResolverCDP: func(_ context.Context, _ []string) (string, error) {
			return "http://127.0.0.1:9222", nil
		},
		ConectarAlvo: func(_ context.Context, _, _ string) (SessaoCDP, error) {
			return &sessaoFalsa{evalErr: errors.New("eval err")}, nil
		},
	}); err == nil {
		t.Fatalf("esperado erro de avaliacao")
	}
}

func TestConectarAlvoCDPWebSocketHermetico(t *testing.T) {
	srv := iniciarServidorCDPFalso(t)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sess, err := ConectarAlvoCDP(ctx, srv.URL, "https://gemini.google.com/app")
	if err != nil {
		t.Fatalf("ConectarAlvoCDP falhou: %v", err)
	}
	defer sess.Fechar()

	if err := sess.Navegar(ctx, "https://gemini.google.com/app"); err != nil {
		t.Fatalf("Navegar falhou: %v", err)
	}
	val, err := sess.Avaliar(ctx, "1+1")
	if err != nil || val != "OK" {
		t.Fatalf("Avaliar inesperado: val=%q err=%v", val, err)
	}
	if err := sess.AnexarArquivos(ctx, `input[type="file"]`, []string{"a.txt"}); err != nil {
		t.Fatalf("AnexarArquivos falhou: %v", err)
	}
	if dl, ok := sess.(interface {
		DefinirPastaDownload(context.Context, string) error
	}); !ok {
		t.Fatalf("SessaoCDP concreta deveria suportar DefinirPastaDownload")
	} else if err := dl.DefinirPastaDownload(ctx, t.TempDir()); err != nil {
		t.Fatalf("DefinirPastaDownload falhou: %v", err)
	}
}

func TestAguardarPortaCDP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/json/version" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	if got := AguardarPortaCDP(context.Background(), []string{srv.URL}, time.Second); got != srv.URL {
		t.Fatalf("esperado %q, obtido %q", srv.URL, got)
	}
	ctxCancel, cancel := context.WithCancel(context.Background())
	cancel()
	if got := AguardarPortaCDP(ctxCancel, []string{"http://127.0.0.1:1"}, time.Second); got != "" {
		t.Fatalf("esperado vazio com contexto cancelado, obtido %q", got)
	}
}

func iniciarServidorCDPFalso(t *testing.T) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/devtools/page/1"
		switch r.URL.Path {
		case "/json/list":
			_ = json.NewEncoder(w).Encode([]map[string]string{
				{"type": "page", "url": "https://gemini.google.com/app", "webSocketDebuggerUrl": wsURL},
			})
		case "/json/new":
			_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": wsURL})
		case "/devtools/page/1":
			servirWSCdpFalso(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	return srv
}

func servirWSCdpFalso(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	accept := base64.StdEncoding.EncodeToString(h[:])
	hj, ok := w.(http.Hijacker)
	if !ok {
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
	_ = rw.Flush()
	for {
		msg, err := lerQuadroClienteWS(rw.Reader)
		if err != nil {
			return
		}
		var req struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
		}
		if json.Unmarshal(msg, &req) != nil {
			continue
		}
		resp := responderMetodoCDP(req.ID, req.Method)
		_ = escreverQuadroServidorWS(conn, resp)
	}
}

func responderMetodoCDP(id int, metodo string) []byte {
	var result any = map[string]any{}
	switch metodo {
	case "Runtime.evaluate":
		result = map[string]any{"result": map[string]any{"value": "OK"}}
	case "DOM.getDocument":
		result = map[string]any{"root": map[string]any{"nodeId": 1}}
	case "DOM.querySelector":
		result = map[string]any{"nodeId": 2}
	}
	b, _ := json.Marshal(map[string]any{"id": id, "result": result})
	return b
}

func lerQuadroClienteWS(r *bufio.Reader) ([]byte, error) {
	if _, err := r.ReadByte(); err != nil {
		return nil, err
	}
	b2, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	n := int64(b2 & 0x7F)
	if n == 126 {
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return nil, err
		}
		n = int64(binary.BigEndian.Uint16(ext[:]))
	}
	var mask [4]byte
	if _, err := io.ReadFull(r, mask[:]); err != nil {
		return nil, err
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	for i := range buf {
		buf[i] ^= mask[i%4]
	}
	return buf, nil
}

func escreverQuadroServidorWS(w io.Writer, dados []byte) error {
	hdr := []byte{0x81}
	n := len(dados)
	if n < 126 {
		hdr = append(hdr, byte(n))
	} else {
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	}
	_, err := w.Write(append(hdr, dados...))
	return err
}

func TestCDPBordasProtocoloEWebSocket(t *testing.T) {
	if got := alinharHostWS("http://[::1]:9222", "ws://127.0.0.1:9222/devtools/page/1"); !strings.Contains(got, "[::1]:9222") {
		t.Fatalf("alinharHostWS IPv6 falhou: %q", got)
	}
	if got := alinharHostWS("://invalida", "ws://127.0.0.1:9222/x"); got != "ws://127.0.0.1:9222/x" {
		t.Fatalf("alinharHostWS URL invalida falhou: %q", got)
	}
	if got := extrairHostAlvo("://invalida"); got != "" {
		t.Fatalf("extrairHostAlvo invalida deveria ser vazio, obtido %q", got)
	}
	if err := (&clienteCDP{}).Fechar(); err != nil {
		t.Fatalf("Fechar com conn nil nao deveria falhar: %v", err)
	}

	// Cabecalhos WS para 125, 200 e 70000 bytes
	if h := montarCabecalhoWS(10); len(h) != 2 {
		t.Fatalf("cabecalho WS pequeno inesperado: %d", len(h))
	}
	if h := montarCabecalhoWS(200); len(h) != 4 {
		t.Fatalf("cabecalho WS medio inesperado: %d", len(h))
	}
	if h := montarCabecalhoWS(70000); len(h) != 10 {
		t.Fatalf("cabecalho WS grande inesperado: %d", len(h))
	}

	// Leitura de tamanhos 126 e 127
	var b126 [2]byte
	binary.BigEndian.PutUint16(b126[:], 300)
	if n, err := lerTamanhoQuadroWS(bufio.NewReader(strings.NewReader(string(b126[:]))), 126); err != nil || n != 300 {
		t.Fatalf("lerTamanhoQuadroWS 126 falhou: n=%d err=%v", n, err)
	}
	var b127 [8]byte
	binary.BigEndian.PutUint64(b127[:], 70000)
	if n, err := lerTamanhoQuadroWS(bufio.NewReader(strings.NewReader(string(b127[:]))), 127); err != nil || n != 70000 {
		t.Fatalf("lerTamanhoQuadroWS 127 falhou: n=%d err=%v", n, err)
	}
	if _, err := lerTamanhoQuadroWS(bufio.NewReader(strings.NewReader("")), 126); err == nil {
		t.Fatalf("esperado erro EOF em lerTamanhoQuadroWS 126")
	}
	if _, err := lerTamanhoQuadroWS(bufio.NewReader(strings.NewReader("")), 127); err == nil {
		t.Fatalf("esperado erro EOF em lerTamanhoQuadroWS 127")
	}

	// abrirAbaCDP via /json/new + erros HTTP/JSON/vazio
	var srvNew *httptest.Server
	modo := "ok"
	srvNew = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/json/list":
			_ = json.NewEncoder(w).Encode([]map[string]string{})
		case "/json/new":
			switch modo {
			case "ok":
				_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": "ws://127.0.0.1:9222/p/2"})
			case "500":
				w.WriteHeader(http.StatusInternalServerError)
			case "badjson":
				_, _ = w.Write([]byte("{ruim"))
			case "vazio":
				_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": ""})
			}
		}
	}))
	defer srvNew.Close()

	ctx := context.Background()
	if ws, err := abrirAbaCDP(ctx, srvNew.URL, "https://exemplo.com"); err != nil || ws == "" {
		t.Fatalf("abrirAbaCDP /json/new falhou: ws=%q err=%v", ws, err)
	}
	for _, m := range []string{"500", "badjson", "vazio"} {
		modo = m
		if _, err := abrirAbaCDP(ctx, srvNew.URL, "https://exemplo.com"); err == nil {
			t.Fatalf("abrirAbaCDP modo %q deveria falhar", m)
		}
	}
	if _, err := ConectarAlvoCDP(ctx, "http://127.0.0.1:1", "https://exemplo.com"); err == nil {
		t.Fatalf("ConectarAlvoCDP em porta fechada deveria falhar")
	}
	if _, err := abrirWebSocketCDP(ctx, "://invalida"); err == nil {
		t.Fatalf("abrirWebSocketCDP URL invalida deveria falhar")
	}
}

func TestVerificarSessaoComServidorCDPRealEmTeste(t *testing.T) {
	srv := iniciarServidorCDPFalso(t)
	defer srv.Close()

	// Adiciona /json/version ao wrapper para ResolverCDPURL padrao funcionar
	wrapper := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/json/version" {
			w.WriteHeader(http.StatusOK)
			return
		}
		srv.Config.Handler.ServeHTTP(w, r)
	}))
	defer wrapper.Close()

	// Recria servidor com URL propria do wrapper para wsURL bater
	var srvFull *httptest.Server
	srvFull = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvFull.URL, "http") + "/devtools/page/1"
		switch r.URL.Path {
		case "/json/version":
			w.WriteHeader(http.StatusOK)
		case "/json/list":
			_ = json.NewEncoder(w).Encode([]map[string]string{
				{"type": "page", "url": "https://gemini.google.com/app", "webSocketDebuggerUrl": wsURL},
			})
		case "/devtools/page/1":
			servirWSCdpFalso(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srvFull.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	recibo, err := VerificarSessao(ctx, OpcoesVerificacao{
		Home:       t.TempDir(),
		DirSaida:   t.TempDir(),
		Candidatas: []string{srvFull.URL},
	})
	if err != nil || !recibo.Autenticado {
		t.Fatalf("VerificarSessao integrada falhou: recibo=%+v err=%v", recibo, err)
	}
}

func TestCDPErrosHandshakeEResposta(t *testing.T) {
	// Handshake rejeitado (HTTP 400)
	srvRej := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srvRej.Close()
	wsRej := "ws" + strings.TrimPrefix(srvRej.URL, "http") + "/ws"
	if _, err := abrirWebSocketCDP(context.Background(), wsRej); err == nil {
		t.Fatalf("esperado erro de handshake rejeitado")
	}

	// Servidor WS que envia evento ignorado, erro CDP, nodeId=0 e valor nil
	var srvErr *httptest.Server
	srvErr = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvErr.URL, "http") + "/ws"
		if r.URL.Path == "/json/list" {
			_ = json.NewEncoder(w).Encode([]map[string]string{
				{"type": "page", "url": "https://erro.local", "webSocketDebuggerUrl": wsURL},
			})
			return
		}
		key := r.Header.Get("Sec-WebSocket-Key")
		h := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(h[:])
		hj, ok := w.(http.Hijacker)
		if !ok {
			return
		}
		conn, rw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
		_ = rw.Flush()
		for {
			msg, err := lerQuadroClienteWS(rw.Reader)
			if err != nil {
				return
			}
			var req struct {
				ID     int    `json:"id"`
				Method string `json:"method"`
			}
			_ = json.Unmarshal(msg, &req)
			// Envia evento sem ID primeiro para exercitar o continue em aguardarRespostaWS
			_ = escreverQuadroServidorWS(conn, []byte(`{"method":"Page.loadEventFired"}`))
			var resp []byte
			switch req.Method {
			case "Page.navigate":
				resp, _ = json.Marshal(map[string]any{"id": req.ID, "error": map[string]string{"message": "falha nav"}})
			case "Runtime.evaluate":
				resp, _ = json.Marshal(map[string]any{"id": req.ID, "result": map[string]any{"result": map[string]any{"value": nil}}})
			case "DOM.getDocument":
				resp, _ = json.Marshal(map[string]any{"id": req.ID, "result": map[string]any{"root": map[string]any{"nodeId": 1}}})
			case "DOM.querySelector":
				resp, _ = json.Marshal(map[string]any{"id": req.ID, "result": map[string]any{"nodeId": 0}})
			}
			_ = escreverQuadroServidorWS(conn, resp)
		}
	}))
	defer srvErr.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sess, err := ConectarAlvoCDP(ctx, srvErr.URL, "https://erro.local")
	if err != nil {
		t.Fatalf("ConectarAlvoCDP srvErr falhou: %v", err)
	}
	defer sess.Fechar()
	if err := sess.Navegar(ctx, "https://erro.local"); err == nil {
		t.Fatalf("esperado erro CDP em Navegar")
	}
	if val, err := sess.Avaliar(ctx, "null"); err != nil || val != "" {
		t.Fatalf("esperado string vazia para value nil, obtido val=%q err=%v", val, err)
	}
	if err := sess.AnexarArquivos(ctx, "input", []string{"x"}); err == nil {
		t.Fatalf("esperado erro quando nodeId == 0")
	}
}

func TestGarantirPortaEAguardarTimeoutEDirSaidaInvalido(t *testing.T) {
	if got := AguardarPortaCDP(context.Background(), []string{"http://127.0.0.1:1"}, 15*time.Millisecond); got != "" {
		t.Fatalf("esperado vazio apos timeout curto, obtido %q", got)
	}
	abriu := false
	base, err := garantirPortaCDP(context.Background(), OpcoesVerificacao{
		Home:           t.TempDir(),
		Porta:          9222,
		Candidatas:     []string{"http://127.0.0.1:1"},
		EsperaAbertura: 10 * time.Millisecond,
		AbrirNavegador: func(_ context.Context, _ OpcoesAbertura) error {
			abriu = true
			return nil
		},
	})
	if err != nil || !abriu || base != "http://127.0.0.1:1" {
		t.Fatalf("garantirPortaCDP fallback inesperado: base=%q abriu=%v err=%v", base, abriu, err)
	}
	if _, err := finalizarReciboSessao(OpcoesVerificacao{
		Home:     t.TempDir(),
		DirSaida: "\x00invalido",
	}, "http://127.0.0.1:9222", "OK"); err == nil {
		t.Fatalf("esperado erro ao gravar BROWSER_SESSION.json em DirSaida invalido")
	}
}
