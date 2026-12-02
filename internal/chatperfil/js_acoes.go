package chatperfil

import (
	"fmt"
	"strings"
)

// Os scripts abaixo começam com uma marca /*nome*/ que identifica a ação (os testes usam a marca).
// Todo seletor e todo texto entram como argumento JSON, nunca por concatenação.

// JSEstadoSessao devolve BLOQUEADO (host de login), LOGADO ou SEM_LOGADO (seletor logado ausente).
func JSEstadoSessao(p Perfil) string {
	return fmt.Sprintf(`/*estado-sessao*/((hosts, logado) => {
		const h = location.hostname.toLowerCase();
		if (hosts.some((x) => h === x.toLowerCase() || h.endsWith('.' + x.toLowerCase()))) return "BLOQUEADO";
		return document.querySelector(logado) ? "LOGADO" : "SEM_LOGADO";
	})(%s, %s)`, jsonLista(p.HostsLogin), jsonTexto(p.Seletores.Logado))
}

// JSPreparo clica no primeiro botão cujo texto, em minúsculas, está na lista da ação. Devolve OK ou SEM_BOTAO.
func JSPreparo(a Acao) string {
	textos := []string{}
	for _, t := range a.ClicarTexto {
		if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
			textos = append(textos, t)
		}
	}
	return fmt.Sprintf(`/*preparo*/((textos) => {
		const btn = Array.from(document.querySelectorAll('button, [role="button"]')).find((b) => textos.includes((b.innerText || b.getAttribute('aria-label') || '').trim().toLowerCase()));
		if (!btn) return "SEM_BOTAO";
		btn.click();
		return "OK";
	})(%s)`, jsonLista(textos))
}

// JSEstadoResposta devolve {"texto": última resposta, "gerando": bool}. Gerando vale quando o seletor parar existe.
func JSEstadoResposta(p Perfil) string {
	return fmt.Sprintf(`/*estado-resposta*/((sel, parar) => {
		const nos = document.querySelectorAll(sel);
		const texto = nos.length ? nos[nos.length - 1].innerText.trim() : "";
		return JSON.stringify({texto: texto, gerando: !!parar && !!document.querySelector(parar)});
	})(%s)`, argumentosJSON(p.Seletores.Resposta, p.Seletores.Parar))
}

// JSBaixarZip clica no seletor de download. Devolve OK_DOWNLOAD ou SEM_DOWNLOAD.
func JSBaixarZip(p Perfil) string {
	return fmt.Sprintf(`/*baixar*/((sel) => {
		const b = document.querySelector(sel);
		if (!b) return "SEM_DOWNLOAD";
		b.click();
		return "OK_DOWNLOAD";
	})(%s)`, argumentosJSON(p.Seletores.Download))
}

const jsAuxClicar = `const esp = (ms) => new Promise((r) => setTimeout(r, ms));
		const clicar = async (sel) => { if (!sel) return true; const el = document.querySelector(sel); if (!el) return false; el.click(); await esp(400); return true; };`

func organizacaoOuVazia(p Perfil) Organizacao {
	if p.Organizacao == nil {
		return Organizacao{}
	}
	return *p.Organizacao
}

// JSRenomear abre o menu, escolhe renomear, escreve o título e confirma. Devolve OK_RENOMEADO,
// SEM_MENU, SEM_RENAME ou SEM_INPUT.
func JSRenomear(p Perfil, titulo string) string {
	o := organizacaoOuVazia(p)
	return fmt.Sprintf(`/*renomear*/((menu, renomear, confirmar, titulo) => (async () => {
		%s
		if (!(await clicar(menu))) return "SEM_MENU";
		if (!(await clicar(renomear))) return "SEM_RENAME";
		const ativo = document.activeElement;
		const inp = (ativo && (ativo.tagName === 'INPUT' || ativo.isContentEditable)) ? ativo : document.querySelector('[role="dialog"] input, input[type="text"]');
		if (!inp) return "SEM_INPUT";
		if (inp.isContentEditable) {
			document.execCommand('selectAll', false, null);
			document.execCommand('insertText', false, titulo);
		} else {
			Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(inp, titulo);
		}
		inp.dispatchEvent(new Event('input', {bubbles: true}));
		inp.dispatchEvent(new Event('change', {bubbles: true}));
		await esp(250);
		if (!(await clicar(confirmar))) { inp.dispatchEvent(new KeyboardEvent('keydown', {key: 'Enter', bubbles: true})); await esp(300); }
		return "OK_RENOMEADO";
	})())(%s)`, jsAuxClicar, argumentosJSON(o.Menu, o.Renomear, o.Confirmar, titulo))
}

// JSFixar abre o menu e clica em fixar. Devolve OK_FIXADA, SEM_MENU ou SEM_PIN.
func JSFixar(p Perfil) string {
	o := organizacaoOuVazia(p)
	return fmt.Sprintf(`/*fixar*/((menu, fixar) => (async () => {
		%s
		if (!(await clicar(menu))) return "SEM_MENU";
		if (!(await clicar(fixar))) return "SEM_PIN";
		return "OK_FIXADA";
	})())(%s)`, jsAuxClicar, argumentosJSON(o.Menu, o.Fixar))
}

// JSColarArquivos cola os arquivos na caixa de texto como evento paste. itensJSON é a lista
// [{"nome":..., "b64":...}] já serializada. Devolve OK:<n> ou SEM_CAIXA.
func JSColarArquivos(p Perfil, itensJSON []byte) string {
	return fmt.Sprintf(`/*colar-arquivos*/((caixa, itens) => (async () => {
		const box = document.querySelector(caixa);
		if (!box) return "SEM_CAIXA";
		const dt = new DataTransfer();
		for (const it of itens) {
			const bin = atob(it.b64);
			const arr = new Uint8Array(bin.length);
			for (let i = 0; i < bin.length; i++) arr[i] = bin.charCodeAt(i);
			dt.items.add(new File([arr], it.nome, {type: "text/markdown"}));
		}
		box.focus();
		box.dispatchEvent(new ClipboardEvent("paste", {clipboardData: dt, bubbles: true, cancelable: true}));
		await new Promise((r) => setTimeout(r, 1500));
		return "OK:" + dt.files.length;
	})())(%s, %s)`, jsonTexto(p.Seletores.CaixaTexto), string(itensJSON))
}
