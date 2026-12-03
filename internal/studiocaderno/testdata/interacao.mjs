// Teste de interacao do caderno no navegador real. Uso: node interacao.mjs CADERNO.html RAIZ_DO_REPO [CHROME]
// Sai com 0 quando todas as afirmacoes passam. Qualquer falha derruba o processo com a mensagem.
import assert from 'node:assert/strict';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [, , arquivo, raiz, chrome] = process.argv;
const { chromium } = await import(pathToFileURL(path.join(raiz, 'tools', 'webqa', 'node_modules', 'playwright', 'index.mjs')).href);
const TRAVESSAO = String.fromCharCode(8212);
const MEIA_RISCA = String.fromCharCode(8211);
const erros = [];

async function abrir(browser, largura, altura) {
  const ctx = await browser.newContext({ viewport: { width: largura, height: altura } });
  // sem navigator.clipboard: obriga o caminho de fallback do file://
  await ctx.addInitScript(() => { Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true }); });
  const page = await ctx.newPage();
  page.on('pageerror', (e) => erros.push('pageerror: ' + e.message));
  page.on('dialog', async (d) => { erros.push('dialogo nativo: ' + d.type()); await d.dismiss(); });
  await page.goto(pathToFileURL(arquivo).href);
  return page;
}

async function cabecalhoEPagina(page, rotulo) {
  const m = await page.evaluate(() => ({
    titulo: document.title,
    favicon: !!document.querySelector('link[rel="icon"][type="image/svg+xml"]'),
    logo: !!document.querySelector('#topo .logo svg'),
    pesoNome: [getComputedStyle(document.querySelector('.nome b')).fontWeight, getComputedStyle(document.querySelector('.nome i')).fontWeight],
    fixo: getComputedStyle(document.querySelector('#topo')).position,
    larguraPagina: document.documentElement.scrollWidth <= window.innerWidth,
    alturaPagina: document.documentElement.scrollHeight <= window.innerHeight + 1,
    medidas: [document.documentElement.scrollWidth, window.innerWidth, document.documentElement.scrollHeight, window.innerHeight, document.body.scrollWidth, document.querySelector('#topo').scrollWidth],
    imprimir: !!document.querySelector('#btn-imprimir'),
  }));
  assert.match(m.titulo, /•/, rotulo + ': o title usa o separador circular');
  assert.ok(m.favicon && m.logo && m.imprimir, rotulo + ': favicon, logo e botao de imprimir');
  assert.deepEqual(m.pesoNome, ['900', '300'], rotulo + ': nome 900/300');
  assert.equal(m.fixo, 'sticky', rotulo + ': cabecalho fixo');
  assert.ok(m.larguraPagina && m.alturaPagina, rotulo + ': a pagina cabe em 100dvh sem rolagem (scrollW, innerW, scrollH, innerH, bodyW, topoW): ' + m.medidas);
}

async function navegacao(page) {
  const total = await page.locator('.folha').count();
  assert.equal(await page.locator('#contador').innerText(), 'Folha 1 de ' + total);
  await page.locator('.rotas button[data-folha="f1"]').click();
  assert.equal(await page.locator('.folha.ativa').getAttribute('id'), 'f1');
  assert.equal(await page.locator('#contador').innerText(), 'Folha 2 de ' + total);
  await page.keyboard.press('ArrowRight');
  assert.equal(await page.locator('.folha.ativa').getAttribute('id'), 'f2', 'seta para a direita avanca');
  await page.keyboard.press('ArrowLeft');
  await page.locator('.rotas button[data-folha="capa"]').click();
  assert.match(await page.locator('#capa').innerText(), /Passo a Passo para Inicialização Local/);
  await page.locator('.rotas button[data-folha="f1"]').click();
}

async function grade(page) {
  const g = await page.locator('#f1 .folha-grid').evaluate((el) => ({
    gap: getComputedStyle(el).columnGap,
    colunas: getComputedStyle(el).gridTemplateColumns.split(' ').length,
    larguras: Array.from(el.children).map((c) => Math.round(c.getBoundingClientRect().width)),
  }));
  assert.equal(g.gap, '20px');
  assert.equal(g.colunas, 2);
  assert.ok(Math.abs(g.larguras[0] - g.larguras[1]) <= 1, 'colunas 1fr 1fr alinhadas: ' + g.larguras);
}

async function alternadorELightbox(page) {
  const mobile = page.locator('#f1 .print[data-vp="mobile"]');
  const desktop = page.locator('#f1 .print[data-vp="desktop"]');
  assert.ok(await desktop.isVisible() && !(await mobile.isVisible()), 'abre em Desktop 1280px');
  await page.locator('#f1 button[data-vp="mobile"]').click();
  assert.ok(await mobile.isVisible() && !(await desktop.isVisible()), 'alterna para Mobile 390px');
  await page.locator('#f1 button[data-vp="desktop"]').click();
  await page.locator('#f1 .print[data-vp="desktop"] .zoom').click();
  assert.ok(await page.locator('#lightbox.aberto').isVisible(), 'o clique no print abre o lightbox');
  await page.keyboard.press('Escape');
  assert.ok(!(await page.locator('#lightbox.aberto').count()), 'Esc fecha o lightbox');
  await page.locator('#f1 .print[data-vp="desktop"] .zoom').click();
  await page.locator('#lightbox').click({ position: { x: 5, y: 5 } });
  assert.ok(!(await page.locator('#lightbox.aberto').count()), 'clicar no fundo fecha o lightbox');
}

async function auditoria(page) {
  const vazio = await page.locator('#prompt-final').innerText();
  assert.match(vazio, /Nenhuma iteração a ser feita • Aplicação 100% funcional e aprovada no Studio Gate\./);
  assert.ok(await page.locator('#btn-copiar').isDisabled(), 'sem pendencia o Copiar Prompt fica desabilitado');
  await page.locator('#f1 [data-acao="incluir"]').click();
  assert.match(await page.locator('#toast').innerText(), /Escreva a anota/, 'incluir sem texto avisa e nao inclui');
  await page.locator('#f1 [data-acao="iteracao"]').click();
  await page.locator('#f1 textarea').fill('Ajustar o foco do cabecalho ' + TRAVESSAO + ' urgente');
  await page.locator('#f1 [data-acao="incluir"]').click();
  await page.locator('#f1 [data-acao="ver-prompt"]').click();
  assert.equal(await page.locator('.folha.ativa').getAttribute('id'), 'plano');
  const prompt = await page.locator('#prompt-final').innerText();
  assert.match(prompt, /Rodada r1 do /);
  assert.match(prompt, /Ajustar o foco do cabecalho • urgente/, 'o travessao vira o separador circular');
  assert.ok(!prompt.includes(TRAVESSAO), 'o prompt nao tem travessao');
  assert.ok(await page.locator('#btn-copiar').isEnabled(), 'com anotacao o Copiar Prompt habilita');
  assert.match(await page.locator('#plano-arvore').innerText(), /Iniciativa[\s\S]*Épico[\s\S]*Microticket[\s\S]*Nanoticket/);
}

async function copiarEPersistir(page) {
  await page.locator('#btn-copiar').click();
  assert.equal(await page.locator('#toast').innerText(), 'Prompt copiado.', 'fallback do file:// copia sem navigator.clipboard');
  const chave = await page.evaluate(() => Object.keys(localStorage).find((k) => k.startsWith('legoloop-caderno:')));
  assert.match(chave, /^legoloop-caderno:[a-z0-9-]+:r1$/, 'estado versionado por rodada');
  await page.reload();
  await page.locator('.rotas button[data-folha="f1"]').click();
  assert.match(await page.locator('#f1 textarea').inputValue(), /Ajustar o foco/, 'a anotacao sobrevive ao reload');
  assert.match(await page.locator('#f1 [data-estado]').innerText(), /Requer iteração.*incluída no prompt/);
  assert.equal(await page.locator('#f1 [data-acao="iteracao"]').getAttribute('aria-pressed'), 'true');
}

async function limparRodada(page) {
  await page.locator('.rotas button[data-folha="plano"]').click();
  await page.locator('#btn-limpar').click();
  assert.match(await page.locator('#btn-limpar').innerText(), /Confirmar/, 'limpar pede confirmacao no proprio botao');
  await page.locator('#btn-limpar').click();
  assert.equal(await page.evaluate((k) => localStorage.getItem(k), await page.evaluate(() => Object.keys(localStorage).find((x) => x.startsWith('legoloop-caderno:')) || 'x')), null);
  assert.match(await page.locator('#prompt-final').innerText(), /^Nenhuma itera/);
  assert.ok(await page.locator('#btn-copiar').isDisabled());
}

async function semTravessaoNaTela(page) {
  const texto = await page.evaluate(() => document.body.innerText);
  assert.ok(!texto.includes(TRAVESSAO) && !texto.includes(MEIA_RISCA), 'nenhum travessao visivel');
}

async function mobileFolhas(page) {
  for (const id of ['f1', 'plano']) {
    await page.locator('.rotas button[data-folha="' + id + '"]').click();
    const m = await page.evaluate((alvo) => ({
      pagina: document.documentElement.scrollWidth <= window.innerWidth,
      colunas: getComputedStyle(document.querySelector('#' + alvo + ' .folha-grid, #' + alvo + ' .cartao')).gridTemplateColumns.split(' ').length,
      conteudo: document.querySelector('#' + alvo).getBoundingClientRect().width <= window.innerWidth,
    }), id);
    assert.ok(m.pagina && m.conteudo, 'mobile: a folha ' + id + ' nao estoura a largura');
    if (id === 'f1') assert.equal(m.colunas, 1, 'mobile: a grade vira uma coluna');
  }
}

const browser = await chromium.launch({ headless: true, executablePath: chrome || undefined });
try {
  const desktop = await abrir(browser, 1280, 800);
  await cabecalhoEPagina(desktop, 'desktop');
  await navegacao(desktop);
  await grade(desktop);
  await alternadorELightbox(desktop);
  await auditoria(desktop);
  await copiarEPersistir(desktop);
  await limparRodada(desktop);
  await semTravessaoNaTela(desktop);
  const mobile = await abrir(browser, 390, 844);
  await cabecalhoEPagina(mobile, 'mobile');
  await mobileFolhas(mobile);
  assert.deepEqual(erros, [], 'sem erro de pagina nem dialogo nativo');
  console.log('interacao ok');
} finally {
  await browser.close();
}
