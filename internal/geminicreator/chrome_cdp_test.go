package geminicreator

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClienteCDPLoopbackCompleto(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	go servirWSFalso(t, ln)

	wsURL := fmt.Sprintf("ws://%s/devtools/page/1", ln.Addr().String())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/json/new") {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": wsURL})
	}))
	defer srv.Close()

	sess, err := conectarAlvoCDP(context.Background(), srv.URL, "https://gemini.google.com/app")
	if err != nil {
		t.Fatalf("conectarAlvoCDP: %v", err)
	}
	defer func() { _ = sess.Fechar() }()

	if err := sess.Navegar(context.Background(), "https://gemini.google.com/app"); err != nil {
		t.Fatalf("Navegar: %v", err)
	}
	if err := sess.AnexarArquivos(context.Background(), `input[type="file"]`, []string{"a.md", "b.md", "c.md"}); err != nil {
		t.Fatalf("AnexarArquivos: %v", err)
	}
	val, err := sess.Avaliar(context.Background(), "1+1")
	if err != nil || val != "OK" {
		t.Fatalf("Avaliar: val=%q err=%v", val, err)
	}
}

func servirWSFalso(t *testing.T, ln net.Listener) {
	t.Helper()
	conn, err := ln.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	r := bufio.NewReader(conn)
	for {
		l, err := r.ReadString('\n')
		if err != nil || strings.TrimSpace(l) == "" {
			break
		}
	}
	_, _ = conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"))
	for {
		msg, err := lerQuadroClienteMascarado(r)
		if err != nil {
			return
		}
		var req struct {
			ID     int    `json:"id"`
			Method string `json:"method"`
		}
		_ = json.Unmarshal(msg, &req)
		res := montarRespostaCDPFalsa(req.ID, req.Method)
		raw, _ := json.Marshal(res)
		escreverQuadroServidor(conn, raw)
	}
}

func lerQuadroClienteMascarado(r *bufio.Reader) ([]byte, error) {
	if _, err := r.ReadByte(); err != nil {
		return nil, err
	}
	b2, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	n := int(b2 & 0x7F)
	if n == 126 {
		hi, _ := r.ReadByte()
		lo, _ := r.ReadByte()
		n = int(hi)<<8 | int(lo)
	}
	mask := make([]byte, 4)
	for i := 0; i < 4; i++ {
		mask[i], err = r.ReadByte()
		if err != nil {
			return nil, err
		}
	}
	buf := make([]byte, n)
	for i := 0; i < n; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		buf[i] = b ^ mask[i%4]
	}
	return buf, nil
}

func escreverQuadroServidor(conn net.Conn, dados []byte) {
	hdr := []byte{0x81}
	if len(dados) < 126 {
		hdr = append(hdr, byte(len(dados)))
	} else {
		hdr = append(hdr, 126, byte(len(dados)>>8), byte(len(dados)))
	}
	_, _ = conn.Write(append(hdr, dados...))
}

func montarRespostaCDPFalsa(id int, metodo string) map[string]any {
	switch metodo {
	case "DOM.getDocument":
		return map[string]any{"id": id, "result": map[string]any{"root": map[string]any{"nodeId": 1}}}
	case "DOM.querySelector":
		return map[string]any{"id": id, "result": map[string]any{"nodeId": 42}}
	case "Runtime.evaluate":
		return map[string]any{"id": id, "result": map[string]any{"result": map[string]any{"value": "OK"}}}
	default:
		return map[string]any{"id": id, "result": map[string]any{}}
	}
}

func TestNovoDriverEDetectarGeminiExe(t *testing.T) {
	d1, err := NovoDriver(Config{Alvo: AlvoChrome, PortaCDP: 9222})
	if err != nil || d1 == nil {
		t.Fatalf("NovoDriver chrome: %v", err)
	}
	d2, err := NovoDriver(Config{Alvo: AlvoGeminiApp})
	if err != nil || d2 == nil {
		t.Fatalf("NovoDriver gemini-app: %v", err)
	}
	if _, err := NovoDriver(Config{Alvo: Alvo("x")}); err == nil {
		t.Fatalf("esperava erro para alvo invalido")
	}
	fakeLocal := t.TempDir()
	alvo := filepath.Join(fakeLocal, "Google", "Gemini", "Gemini.exe")
	_ = os.MkdirAll(filepath.Dir(alvo), 0o755)
	_ = os.WriteFile(alvo, []byte("exe"), 0o600)
	t.Setenv("LOCALAPPDATA", fakeLocal)
	achado, err := DetectarGeminiExe()
	if err != nil || achado != alvo {
		t.Fatalf("DetectarGeminiExe: achado=%q err=%v", achado, err)
	}
}
