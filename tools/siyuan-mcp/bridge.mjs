// Ponte stdio -> HTTP para o MCP do SiYuan (Streamable HTTP em 127.0.0.1:6806/mcp).
// O proxy lazy do LegoLoop so fala stdio; esta ponte traduz cada linha JSON-RPC em um POST.
// O token vem de SIYUAN_PESSOAL_TOKEN_API (ambiente) ou do .env da raiz do LegoLoop.
// O token nunca e impresso nem gravado no registro de MCPs.
import fs from 'node:fs';
import path from 'node:path';
import readline from 'node:readline';
import { fileURLToPath } from 'node:url';

const aqui = path.dirname(fileURLToPath(import.meta.url));
const URL_MCP = process.env.SIYUAN_MCP_URL || 'http://127.0.0.1:6806/mcp';
const VAR = 'SIYUAN_PESSOAL_TOKEN_API';
let sessao = null;

function lerToken() {
  if (process.env[VAR]) return process.env[VAR].trim();
  const arq = process.env.LEGOLOOP_ENV || path.resolve(aqui, '..', '..', '.env');
  const texto = fs.readFileSync(arq, 'utf8');
  for (const linha of texto.split(/\r?\n/)) {
    const m = linha.match(new RegExp('^\\s*' + VAR + '\\s*=\\s*(.*)$'));
    if (m) return m[1].trim().replace(/^["']|["']$/g, '');
  }
  throw new Error(VAR + ' ausente no ambiente e em ' + arq);
}

function doSse(texto, id) {
  let achado = null;
  for (const linha of texto.split(/\r?\n/)) {
    if (!linha.startsWith('data:')) continue;
    try {
      const obj = JSON.parse(linha.slice(5).trim());
      if (obj.id === id) achado = obj;
    } catch { /* ignora linha que nao e JSON */ }
  }
  return achado;
}

async function enviar(msg) {
  const cab = {
    'Content-Type': 'application/json',
    Accept: 'application/json, text/event-stream',
    Authorization: 'Token ' + lerToken(),
  };
  if (sessao) cab['Mcp-Session-Id'] = sessao;
  const r = await fetch(URL_MCP, {
    method: 'POST',
    headers: cab,
    body: JSON.stringify(msg),
    signal: AbortSignal.timeout(120000),
  });
  const s = r.headers.get('mcp-session-id');
  if (s) sessao = s;
  if (!('id' in msg)) return null;
  const texto = await r.text();
  const tipo = r.headers.get('content-type') || '';
  if (tipo.includes('text/event-stream')) return doSse(texto, msg.id);
  return JSON.parse(texto);
}

const rl = readline.createInterface({ input: process.stdin });
// Fila sequencial: o SiYuan exige initialize, initialized e so entao as demais chamadas, em ordem.
let fila = Promise.resolve();
rl.on('line', (linha) => {
  fila = fila.then(() => tratar(linha));
});

async function tratar(linha) {
  if (!linha.trim()) return;
  let msg;
  try {
    msg = JSON.parse(linha);
  } catch {
    return;
  }
  try {
    const resp = await enviar(msg);
    if (resp) process.stdout.write(JSON.stringify(resp) + '\n');
  } catch (e) {
    if ('id' in msg) {
      const erro = { jsonrpc: '2.0', id: msg.id, error: { code: -32000, message: 'ponte siyuan: ' + e.message } };
      process.stdout.write(JSON.stringify(erro) + '\n');
    }
  }
}
