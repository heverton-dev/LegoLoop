package browser

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// SessaoCDP abstrai os comandos CDP necessarios para operar uma aba do navegador.
type SessaoCDP interface {
	Navegar(ctx context.Context, destino string) error
	AnexarArquivos(ctx context.Context, seletor string, arquivos []string) error
	Avaliar(ctx context.Context, expressao string) (string, error)
	Fechar() error
}

type clienteCDP struct {
	conn net.Conn
	r    *bufio.Reader
	seq  int
	// prazoPadrao vale quando o contexto não traz prazo (zero usa 45 segundos).
	prazoPadrao time.Duration
}

// ConectarAlvoCDP localiza ou cria uma aba na porta CDP e abre a sessao WebSocket.
func ConectarAlvoCDP(ctx context.Context, baseCDP, destinoURL string) (SessaoCDP, error) {
	wsURL, err := abrirAbaCDP(ctx, baseCDP, destinoURL)
	if err != nil {
		return nil, err
	}
	wsURL = alinharHostWS(baseCDP, wsURL)
	return abrirWebSocketCDP(ctx, wsURL)
}

// AguardarPortaCDP sonda as URLs CDP ate que uma responda ou o prazo expire.
func AguardarPortaCDP(ctx context.Context, candidatas []string, espera time.Duration) string {
	prazo := time.Now().Add(espera)
	for time.Now().Before(prazo) {
		if ctx.Err() != nil {
			return ""
		}
		if base, err := ResolverCDPURL(ctx, nil, candidatas); err == nil {
			return base
		}
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(250 * time.Millisecond):
		}
	}
	return ""
}

func alinharHostWS(baseCDP, wsURL string) string {
	bu, err1 := url.Parse(baseCDP)
	wu, err2 := url.Parse(wsURL)
	if err1 != nil || err2 != nil {
		return wsURL
	}
	if bu.Hostname() == "::1" && wu.Hostname() == "127.0.0.1" && bu.Port() == wu.Port() {
		wu.Host = bu.Host
		return wu.String()
	}
	return wsURL
}

func abrirAbaCDP(ctx context.Context, baseCDP, destinoURL string) (string, error) {
	if ws := buscarAbaExistenteCDP(ctx, baseCDP, destinoURL); ws != "" {
		return ws, nil
	}
	endpoint := strings.TrimRight(baseCDP, "/") + "/json/new?" + destinoURL
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, nil)
	if err != nil {
		return "", err
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return "", fmt.Errorf("cdp: abrir aba: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("cdp: status HTTP %d ao abrir aba", resp.StatusCode)
	}
	var alvo struct {
		WS string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&alvo); err != nil {
		return "", fmt.Errorf("cdp: decodificar aba: %w", err)
	}
	if strings.TrimSpace(alvo.WS) == "" {
		return "", fmt.Errorf("cdp: webSocketDebuggerUrl ausente")
	}
	return alvo.WS, nil
}

func buscarAbaExistenteCDP(ctx context.Context, baseCDP, destinoURL string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseCDP, "/")+"/json/list", nil)
	if err != nil {
		return ""
	}
	resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var abas []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
		WS   string `json:"webSocketDebuggerUrl"`
	}
	if json.NewDecoder(resp.Body).Decode(&abas) != nil {
		return ""
	}
	hostAlvo := extrairHostAlvo(destinoURL)
	for _, a := range abas {
		if a.Type == "page" && a.WS != "" && (hostAlvo == "" || strings.Contains(a.URL, hostAlvo)) {
			return a.WS
		}
	}
	return ""
}

func extrairHostAlvo(destinoURL string) string {
	u, err := url.Parse(strings.TrimSpace(destinoURL))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func abrirWebSocketCDP(ctx context.Context, wsURL string) (*clienteCDP, error) {
	u, err := url.Parse(wsURL)
	if err != nil {
		return nil, err
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", u.Host)
	if err != nil {
		return nil, fmt.Errorf("cdp: conectar websocket: %w", err)
	}
	if err := handshakeWS(conn, u); err != nil {
		conn.Close()
		return nil, err
	}
	return &clienteCDP{conn: conn, r: bufio.NewReader(conn)}, nil
}

func handshakeWS(conn net.Conn, u *url.URL) error {
	chave := make([]byte, 16)
	if _, err := rand.Read(chave); err != nil {
		return err
	}
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		u.RequestURI(), u.Host, base64.StdEncoding.EncodeToString(chave))
	if _, err := conn.Write([]byte(req)); err != nil {
		return err
	}
	r := bufio.NewReader(conn)
	linha, err := r.ReadString('\n')
	if err != nil || !strings.Contains(linha, "101") {
		return fmt.Errorf("cdp: handshake websocket rejeitado: %q %v", strings.TrimSpace(linha), err)
	}
	for {
		hdr, err := r.ReadString('\n')
		if err != nil {
			return err
		}
		if strings.TrimSpace(hdr) == "" {
			return nil
		}
	}
}

func (c *clienteCDP) Fechar() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *clienteCDP) Navegar(ctx context.Context, destino string) error {
	_, err := c.chamar(ctx, "Page.navigate", map[string]any{"url": destino})
	return err
}

// DefinirPastaDownload direciona downloads do Chrome CDP para a pasta especificada.
func (c *clienteCDP) DefinirPastaDownload(ctx context.Context, dir string) error {
	_, err := c.chamar(ctx, "Page.setDownloadBehavior", map[string]any{
		"behavior":     "allow",
		"downloadPath": dir,
	})
	return err
}

func (c *clienteCDP) AnexarArquivos(ctx context.Context, seletor string, arquivos []string) error {
	docRaw, err := c.chamar(ctx, "DOM.getDocument", map[string]any{"depth": -1})
	if err != nil {
		return err
	}
	var doc struct {
		Root struct {
			NodeID int `json:"nodeId"`
		} `json:"root"`
	}
	if err := json.Unmarshal(docRaw, &doc); err != nil {
		return err
	}
	qRaw, err := c.chamar(ctx, "DOM.querySelector", map[string]any{
		"nodeId":   doc.Root.NodeID,
		"selector": seletor,
	})
	if err != nil {
		return err
	}
	var q struct {
		NodeID int `json:"nodeId"`
	}
	if err := json.Unmarshal(qRaw, &q); err != nil || q.NodeID == 0 {
		return fmt.Errorf("cdp: input de arquivo nao encontrado (%s)", seletor)
	}
	_, err = c.chamar(ctx, "DOM.setFileInputFiles", map[string]any{
		"nodeId": q.NodeID,
		"files":  arquivos,
	})
	return err
}

func (c *clienteCDP) Avaliar(ctx context.Context, expressao string) (string, error) {
	raw, err := c.chamar(ctx, "Runtime.evaluate", map[string]any{
		"expression":    expressao,
		"returnByValue": true,
		"awaitPromise":  true,
	})
	if err != nil {
		return "", err
	}
	var res struct {
		Result struct {
			Value any `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", err
	}
	if res.Result.Value == nil {
		return "", nil
	}
	return fmt.Sprint(res.Result.Value), nil
}

func (c *clienteCDP) chamar(ctx context.Context, metodo string, params map[string]any) (json.RawMessage, error) {
	dl, ok := ctx.Deadline()
	if !ok {
		prazo := c.prazoPadrao
		if prazo <= 0 {
			prazo = 45 * time.Second
		}
		dl = time.Now().Add(prazo)
	}
	if dErr := c.conn.SetDeadline(dl); dErr != nil {
		return nil, dErr
	}
	c.seq++
	id := c.seq
	payload, err := json.Marshal(map[string]any{"id": id, "method": metodo, "params": params})
	if err != nil {
		return nil, err
	}
	if err := escreverQuadroWS(c.conn, payload); err != nil {
		return nil, err
	}
	return c.aguardarRespostaWS(id, metodo)
}

func (c *clienteCDP) aguardarRespostaWS(id int, metodo string) (json.RawMessage, error) {
	for {
		msg, err := lerQuadroWS(c.r)
		if err != nil {
			return nil, err
		}
		var env struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(msg, &env) != nil || env.ID != id {
			continue
		}
		if env.Error != nil {
			return nil, fmt.Errorf("cdp %s: %s", metodo, env.Error.Message)
		}
		return env.Result, nil
	}
}

func escreverQuadroWS(w io.Writer, dados []byte) error {
	hdr := montarCabecalhoWS(len(dados))
	mask := make([]byte, 4)
	if _, err := rand.Read(mask); err != nil {
		return err
	}
	out := make([]byte, len(hdr)+4+len(dados))
	copy(out, hdr)
	copy(out[len(hdr):], mask)
	for i, b := range dados {
		out[len(hdr)+4+i] = b ^ mask[i%4]
	}
	_, err := w.Write(out)
	return err
}

func montarCabecalhoWS(n int) []byte {
	hdr := []byte{0x81}
	switch {
	case n < 126:
		return append(hdr, byte(0x80|n))
	case n < 65536:
		return append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		return append(append(hdr, 0x80|127), b[:]...)
	}
}

func lerQuadroWS(r *bufio.Reader) ([]byte, error) {
	if _, err := r.ReadByte(); err != nil {
		return nil, err
	}
	b2, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	tamanho, err := lerTamanhoQuadroWS(r, int64(b2&0x7F))
	if err != nil {
		return nil, err
	}
	buf := make([]byte, tamanho)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func lerTamanhoQuadroWS(r *bufio.Reader, base int64) (int64, error) {
	switch base {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, err
		}
		return int64(binary.BigEndian.Uint16(ext[:])), nil
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return 0, err
		}
		return int64(binary.BigEndian.Uint64(ext[:])), nil
	default:
		return base, nil
	}
}
