'use strict';
const MSG_VAZIO = 'Nenhuma iteração a ser feita • Aplicação 100% funcional e aprovada no Studio Gate.';
const DADOS = JSON.parse(document.getElementById('dados').textContent);
const CHAVE = 'legoloop-caderno:' + DADOS.slug + ':' + ROUND_ID;
const qs = (s, r) => (r || document).querySelector(s);
const qsa = (s, r) => Array.from((r || document).querySelectorAll(s));
let limpezaPendente = 0;

function carregar() {
  try {
    const est = JSON.parse(localStorage.getItem(CHAVE));
    return est && est.folhas ? est : { folhas: {} };
  } catch (e) {
    return { folhas: {} };
  }
}

function salvar(est) {
  try {
    localStorage.setItem(CHAVE, JSON.stringify(est));
    return true;
  } catch (e) {
    return false;
  }
}

function esc(t) {
  return String(t).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

function limpar(t) {
  return String(t).replace(new RegExp('\\s*[' + String.fromCharCode(8211, 8212) + ']\\s*', 'g'), ' • ');
}

function avisar(msg) {
  const el = qs('#toast');
  el.textContent = msg;
  el.classList.add('visivel');
  clearTimeout(avisar.timer);
  avisar.timer = setTimeout(() => el.classList.remove('visivel'), 3000);
}

function mostrar(id) {
  const folhas = qsa('.folha');
  folhas.forEach((f) => f.classList.toggle('ativa', f.id === id));
  qsa('.rotas button').forEach((b) => {
    if (b.dataset.folha === id) b.setAttribute('aria-current', 'page');
    else b.removeAttribute('aria-current');
  });
  const pos = folhas.findIndex((f) => f.id === id) + 1;
  qs('#contador').textContent = 'Folha ' + pos + ' de ' + folhas.length;
  qs('main').scrollTop = 0;
}

function folhaAtual() {
  const ids = qsa('.folha').map((f) => f.id);
  return Math.max(0, ids.indexOf((qs('.folha.ativa') || {}).id));
}

function irPara(delta) {
  const ids = qsa('.folha').map((f) => f.id);
  const i = Math.min(ids.length - 1, Math.max(0, folhaAtual() + delta));
  mostrar(ids[i]);
}

function alternar(botao) {
  const folha = botao.closest('.folha');
  qsa('.alternador .btn', folha).forEach((b) => b.setAttribute('aria-pressed', String(b === botao)));
  qsa('.print', folha).forEach((p) => { p.hidden = p.dataset.vp !== botao.dataset.vp; });
}

function abrirLightbox(img) {
  const lb = qs('#lightbox');
  qs('img', lb).src = img.src;
  qs('img', lb).alt = img.alt;
  lb.classList.add('aberto');
  qs('.fechar', lb).focus();
}

function fecharLightbox() {
  qs('#lightbox').classList.remove('aberto');
}

function estadoDaFolha(est, id) {
  if (!est.folhas[id]) est.folhas[id] = { decisao: '', nota: '', incluir: false };
  return est.folhas[id];
}

function itens(est) {
  const lista = DADOS.pendencias.map((p) => ({ rota: p.rota, texto: p.texto }));
  DADOS.folhas.forEach((f) => {
    const e = est.folhas[f.id] || {};
    if (e.decisao === 'iteracao') lista.push({ rota: f.rota.caminho, texto: 'O auditor marcou esta rota como Requer Iteração.' });
    if (e.incluir && String(e.nota || '').trim()) lista.push({ rota: f.rota.caminho, texto: String(e.nota).trim() });
  });
  return lista;
}

function montarPrompt(lista) {
  if (lista.length === 0) return MSG_VAZIO;
  const linhas = ['Rodada ' + ROUND_ID + ' do ' + DADOS.nome + '. Corrija os itens abaixo e gere o caderno de novo.', ''];
  lista.forEach((it, i) => linhas.push((i + 1) + '. [' + (it.rota || 'app') + '] ' + limpar(it.texto)));
  linhas.push('', 'Regras: escreva o teste que falha antes de corrigir; rode os gates; use o separador • e nunca o travessão.');
  linhas.push('Ao final, rode: ' + DADOS.comando);
  return linhas.join('\n');
}

function montarPlano(lista) {
  if (lista.length === 0) return '<p>' + esc(MSG_VAZIO) + '</p>';
  const grupos = {};
  lista.forEach((it) => { (grupos[it.rota || 'app'] = grupos[it.rota || 'app'] || []).push(it); });
  const nano = '<ul><li>Nanoticket: escrever o teste que falha</li><li>Nanoticket: corrigir o código mínimo</li><li>Nanoticket: rodar os gates e gerar o caderno</li></ul>';
  const epicos = Object.keys(grupos).map((rota) => {
    const micro = grupos[rota].map((it) => '<li><strong>Microticket</strong> ' + esc(limpar(it.texto)) + nano + '</li>').join('');
    return '<li><strong>Épico</strong> ' + esc(rota) + '<ul>' + micro + '</ul></li>';
  }).join('');
  return '<ul class="arvore"><li><strong>Iniciativa</strong> Fechar a rodada ' + esc(ROUND_ID) + ' do ' + esc(DADOS.nome) + '<ul>' + epicos + '</ul></li></ul>';
}

function renderizarPlano(est) {
  const lista = itens(est);
  const prompt = montarPrompt(lista);
  qs('#prompt-final').textContent = prompt;
  qs('#prompt-final').dataset.vazio = String(lista.length === 0);
  qs('#plano-arvore').innerHTML = montarPlano(lista);
  qs('#btn-copiar').disabled = lista.length === 0;
}

function renderizarFolha(est, folha) {
  const e = est.folhas[folha.id] || { decisao: '', nota: '', incluir: false };
  const ta = qs('textarea', document.getElementById(folha.id));
  if (ta && ta !== document.activeElement) ta.value = e.nota || '';
  const texto = { aprovada: 'Aprovada nesta rodada.', iteracao: 'Requer iteração nesta rodada.' }[e.decisao] || 'Sem decisão nesta rodada.';
  qs('[data-estado]', document.getElementById(folha.id)).textContent = texto + (e.incluir ? ' Anotação incluída no prompt.' : '');
  qsa('[data-acao="aprovada"],[data-acao="iteracao"]', document.getElementById(folha.id)).forEach((b) => {
    b.setAttribute('aria-pressed', String(b.dataset.acao === e.decisao));
  });
}

function renderizar(est) {
  DADOS.folhas.forEach((f) => renderizarFolha(est, f));
  renderizarPlano(est);
}

function agirNoPainel(botao) {
  const folha = botao.closest('.folha');
  const est = carregar();
  const e = estadoDaFolha(est, folha.id);
  const acao = botao.dataset.acao;
  if (acao === 'ver-prompt') { mostrar('plano'); return; }
  if (acao === 'aprovada' || acao === 'iteracao') e.decisao = acao;
  if (acao === 'incluir') {
    e.nota = qs('textarea', folha).value.trim();
    if (!e.nota) { avisar('Escreva a anotação antes de incluir no prompt.'); return; }
    e.incluir = true;
    avisar('Anotação incluída no prompt.');
  }
  if (!salvar(est)) avisar('Este navegador bloqueou o armazenamento local. A decisão vale só nesta página.');
  renderizar(est);
}

function selecionarTexto(el) {
  const faixa = document.createRange();
  faixa.selectNodeContents(el);
  const sel = window.getSelection();
  sel.removeAllRanges();
  sel.addRange(faixa);
}

function copiarLegado(texto) {
  const ta = document.createElement('textarea');
  ta.value = texto;
  ta.setAttribute('readonly', '');
  ta.className = 'copia-oculta';
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand('copy'); } catch (e) { ok = false; }
  ta.remove();
  return ok;
}

function copiar(texto) {
  if (navigator.clipboard && window.isSecureContext) {
    return navigator.clipboard.writeText(texto).then(() => true).catch(() => copiarLegado(texto));
  }
  return Promise.resolve(copiarLegado(texto));
}

function copiarPrompt() {
  const alvo = qs('#prompt-final');
  copiar(alvo.textContent).then((ok) => {
    if (ok) { avisar('Prompt copiado.'); return; }
    selecionarTexto(alvo);
    avisar('Não foi possível copiar sozinho. O texto está selecionado: use Ctrl+C.');
  });
}

function limparRodada(botao) {
  const agora = Date.now();
  if (agora - limpezaPendente > 4000) {
    limpezaPendente = agora;
    botao.textContent = 'Confirmar limpeza da rodada';
    return;
  }
  limpezaPendente = 0;
  botao.textContent = 'Limpar rodada';
  try { localStorage.removeItem(CHAVE); } catch (e) { /* sem armazenamento: nada a limpar */ }
  renderizar({ folhas: {} });
  avisar('Rodada ' + ROUND_ID + ' limpa.');
}

document.addEventListener('click', (ev) => {
  const alvo = ev.target.closest('button, #lightbox');
  if (!alvo) return;
  if (alvo.id === 'lightbox') { fecharLightbox(); return; }
  if (alvo.classList.contains('fechar')) fecharLightbox();
  else if (alvo.dataset.folha) mostrar(alvo.dataset.folha);
  else if (alvo.dataset.vp) alternar(alvo);
  else if (alvo.classList.contains('zoom')) abrirLightbox(qs('img', alvo));
  else if (alvo.dataset.acao) agirNoPainel(alvo);
  else if (alvo.id === 'btn-copiar') copiarPrompt();
  else if (alvo.id === 'btn-limpar') limparRodada(alvo);
  else if (alvo.id === 'btn-imprimir') window.print();
});

document.addEventListener('input', (ev) => {
  if (!ev.target.matches('.painel textarea')) return;
  const est = carregar();
  const e = estadoDaFolha(est, ev.target.closest('.folha').id);
  e.nota = ev.target.value;
  salvar(est);
  if (e.incluir) renderizarPlano(est);
});

document.addEventListener('keydown', (ev) => {
  if (ev.key === 'Escape') { fecharLightbox(); return; }
  if (qs('#lightbox').classList.contains('aberto')) {
    if (ev.key === 'Tab') { ev.preventDefault(); qs('#lightbox .fechar').focus(); }
    return;
  }
  if (ev.target.matches('textarea, input')) return;
  if (ev.key === 'ArrowRight') irPara(1);
  if (ev.key === 'ArrowLeft') irPara(-1);
});

renderizar(carregar());
mostrar('capa');
