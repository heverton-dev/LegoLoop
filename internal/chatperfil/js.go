package chatperfil

import "fmt"

// JSColetarElementos devolve o script que lista os elementos relevantes da página como JSON.
// O script não recebe texto de usuário. A pontuação dos candidatos roda em Go (Mapear).
func JSColetarElementos() string {
	return "(async () => {\n" + jsColetaAuxiliares() + jsColetaSonda() + jsColetaMapa() + jsColetaLimpeza() + "\t})()"
}

// jsColetaAuxiliares define os ajudantes do coletor: escape, visibilidade, id estável e seletor.
func jsColetaAuxiliares() string {
	return `		const esc = (v) => String(v).replace(/"/g, '\\"');
		const visivel = (el) => { const r = el.getBoundingClientRect(); const s = getComputedStyle(el); return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'; };
		const idEstavel = (id) => !!id && !/^(_r_|:r|radix-|headlessui-|react-aria)/i.test(id) && !/\d{3,}/.test(id);
		const seletor = (el) => {
			const tag = el.tagName.toLowerCase();
			const autor = el.getAttribute('data-message-author-role');
			if (autor) return '[data-message-author-role="' + esc(autor) + '"]';
			if (el.hasAttribute('data-chatgpt-assistant-response')) return '[data-chatgpt-assistant-response]';
			if (idEstavel(el.id)) return '#' + CSS.escape(el.id);
			const testid = el.getAttribute('data-testid');
			if (testid) return tag + '[data-testid="' + esc(testid) + '"]';
			const aria = el.getAttribute('aria-label');
			if (aria) return tag + '[aria-label="' + esc(aria) + '"]';
			if (el.type === 'file') return 'input[type="file"]';
			if (el.isContentEditable) return tag + '[contenteditable="true"]';
			if (el.hasAttribute('download')) return tag + '[download]';
			const role = el.getAttribute('role');
			return role ? tag + '[role="' + esc(role) + '"]' : tag;
		};
		const alvos = 'textarea, input, button, a, [role="button"], [role="textbox"], [contenteditable="true"], [data-message-author-role], [data-chatgpt-assistant-response], [data-testid]';
`
}

// jsColetaSonda digita uma sonda na caixa vazia: o botão Enviar só existe com texto.
func jsColetaSonda() string {
	return `		const caixa = Array.from(document.querySelectorAll('textarea, [contenteditable="true"]')).find((el) => visivel(el));
		let sonda = false;
		if (caixa && !(caixa.value || caixa.innerText || '').trim()) {
			caixa.focus();
			if (caixa.isContentEditable) { document.execCommand('insertText', false, 'sonda'); } else { caixa.value = 'sonda'; }
			caixa.dispatchEvent(new InputEvent('input', {bubbles: true}));
			sonda = true;
			await new Promise((r) => setTimeout(r, 500));
		}
`
}

// jsColetaMapa lista os elementos relevantes como JSON.
func jsColetaMapa() string {
	return `		const coleta = JSON.stringify(Array.from(document.querySelectorAll(alvos)).slice(0, 400).map((el) => ({
			seletor: seletor(el),
			tag: el.tagName.toLowerCase(),
			role: el.getAttribute('role') || '',
			tipo: el.getAttribute('type') || '',
			aria: el.getAttribute('aria-label') || '',
			texto: (el.innerText || '').trim().slice(0, 40),
			testid: el.getAttribute('data-testid') || '',
			id: el.id || '',
			dica: el.getAttribute('placeholder') || el.getAttribute('title') || '',
			autor: el.getAttribute('data-message-author-role') || (el.hasAttribute('data-chatgpt-assistant-response') ? 'assistant' : ''),
			editavel: !!el.isContentEditable,
			visivel: visivel(el),
			baixar: el.hasAttribute('download') || /\.zip(\?|$)/i.test(el.getAttribute('href') || ''),
		})));
`
}

// jsColetaLimpeza apaga a sonda e devolve a coleta.
func jsColetaLimpeza() string {
	return `		if (sonda) {
			caixa.focus();
			if (caixa.isContentEditable) { document.execCommand('selectAll', false, null); document.execCommand('delete', false, null); } else { caixa.value = ''; }
			caixa.dispatchEvent(new InputEvent('input', {bubbles: true}));
		}
		return coleta;
`
}

// JSEnviarPrompt monta o script que escreve texto na caixa do perfil e clica em enviar.
// Seletores e texto entram como argumentos JSON, nunca por concatenação. O script devolve
// OK, SEM_CAIXA ou SEM_BOTAO.
func JSEnviarPrompt(p Perfil, texto string) string {
	args := argumentosJSON(p.Seletores.CaixaTexto, p.Seletores.Enviar, texto)
	return fmt.Sprintf(`/*enviar*/((caixa, enviar, texto) => (async () => {
		const esperarCaixa = async () => {
			for (let i = 0; i < 30; i++) {
				const achada = document.querySelector(caixa);
				if (achada) return achada;
				await new Promise((r) => setTimeout(r, 500));
			}
			return null;
		};
		const box = await esperarCaixa();
		if (!box) return "SEM_CAIXA";
		box.focus();
		if (box.isContentEditable) {
			document.execCommand("selectAll", false, null);
			document.execCommand("insertText", false, texto);
		} else {
			box.value = texto;
		}
		box.dispatchEvent(new InputEvent('input', {bubbles: true}));
		await new Promise((r) => setTimeout(r, 600));
		const btn = document.querySelector(enviar);
		if (!btn) return "SEM_BOTAO";
		btn.click();
		return "OK";
	})())(%s)`, args)
}

// JSUltimaResposta monta o script que devolve o texto da última resposta do chat (vazio se não há).
func JSUltimaResposta(p Perfil) string {
	args := argumentosJSON(p.Seletores.Resposta)
	return fmt.Sprintf(`((sel) => {
		const nos = document.querySelectorAll(sel);
		return nos.length ? nos[nos.length - 1].innerText.trim() : "";
	})(%s)`, args)
}
