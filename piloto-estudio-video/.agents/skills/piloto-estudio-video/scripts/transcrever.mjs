// Transcreve uma voz em português com tempos por palavra e corrige para português de Portugal.
// Uso (na pasta do projeto HyperFrames):
//   node transcrever.mjs --audio assets/voz.wav [--guiao texto.txt] [--modelo small] [--lingua pt]
// Escreve: assets/palavras.json  [{id,text,start,end}]   (pronto para legendas palavra a palavra)
//          assets/legendas.srt                              (para o YouTube)
// Com --guiao, as palavras escritas são as do guião (grafia certa, números por extenso como foram ditos)
// e os tempos são os da voz. Sem guião, aplica só a correção de grafia BR → PT de Portugal.
import { existsSync, readFileSync, writeFileSync, mkdirSync } from "node:fs";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { args, duracao, hyperframes, IS_WIN, pastaWhisper, procura, SKILL_DIR, tempo } from "./lib.mjs";

const a = args();
if (!a.audio) { console.error("Falta --audio <ficheiro>"); process.exit(1); }
const audio = path.resolve(a.audio);
const modelo = a.modelo || "small";
const lingua = a.lingua || "pt";
const projeto = process.cwd();

// 1. whisper no Windows
const env = { ...process.env };
// (também quando a variável existe mas aponta para um ficheiro que já não está lá)
if (IS_WIN && !(env.HYPERFRAMES_WHISPER_PATH && existsSync(env.HYPERFRAMES_WHISPER_PATH))) {
  let exe = procura(pastaWhisper(), "whisper-cli.exe");
  if (!exe) {
    const r = spawnSync(process.execPath, [path.join(SKILL_DIR, "scripts", "instalar-whisper.mjs")], { encoding: "utf8" });
    if (r.status !== 0) { console.error(r.stderr); process.exit(1); }
    exe = r.stdout.trim().split("\n").pop();
  }
  env.HYPERFRAMES_WHISPER_PATH = exe;
}

// 2. transcrição (HyperFrames + whisper, no teu computador, grátis)
console.error(`A transcrever com whisper ${modelo} (${lingua})… pode demorar 1–2× a duração do áudio.`);
const r = hyperframes(["transcribe", audio, "--engine", "whisper", "--model", modelo, "--language", lingua, "--json"],
  { cwd: projeto, env, encoding: "utf8", maxBuffer: 1 << 28 });
let caminho = null;
for (const linha of (r.stdout || "").trim().split("\n").reverse()) {
  try { const j = JSON.parse(linha); if (j.transcriptPath) { caminho = j.transcriptPath; break; } } catch {}
}
if (r.status !== 0 || !caminho || !existsSync(caminho)) {
  console.error((r.stderr || "").split("\n").slice(-12).join("\n"));
  console.error("A transcrição falhou. Vê a mensagem acima (Fix: …).");
  process.exit(1);
}
const dur = duracao(audio);
let palavras = JSON.parse(readFileSync(caminho, "utf8"))
  .filter((w) => w.text && w.text.trim() && w.start < dur - 0.05 && !/^[♪�\[\(]/.test(w.text.trim()));

// 3. correção para português de Portugal
const BR_PT = {
  "câmera": "câmara", "câmeras": "câmaras", "clipe": "clip", "clipes": "clips", "registro": "registo",
  "registros": "registos", "contato": "contacto", "contatos": "contactos", "econômico": "económico",
  "econômica": "económica", "gênero": "género", "fenômeno": "fenómeno", "prêmio": "prémio",
  "acadêmico": "académico", "polêmica": "polémica", "quilômetros": "quilómetros", "antônio": "António",
  "tênis": "ténis", "bebê": "bebé", "eletrônico": "eletrónico", "eletrônica": "eletrónica",
  "tecnológico": "tecnológico", "anônimo": "anónimo", "gênio": "génio", "vídeo-game": "videojogo",
};
const norm = (s) => s.toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/[^\p{L}\p{N}]/gu, "");

function grafiaPT(t) {
  const m = t.match(/^([^\p{L}\p{N}]*)([\p{L}\p{N}-]+)([^\p{L}\p{N}]*)$/u);
  if (!m) return t;
  const certo = BR_PT[m[2].toLowerCase()];
  if (!certo) return t;
  const c = m[2][0] === m[2][0].toUpperCase() ? certo[0].toUpperCase() + certo.slice(1) : certo;
  return m[1] + c + m[3];
}

function lev(x, y) {
  const d = Array.from({ length: x.length + 1 }, (_, i) => [i]);
  for (let j = 1; j <= y.length; j++) d[0][j] = j;
  for (let i = 1; i <= x.length; i++) for (let j = 1; j <= y.length; j++)
    d[i][j] = Math.min(d[i - 1][j] + 1, d[i][j - 1] + 1, d[i - 1][j - 1] + (x[i - 1] === y[j - 1] ? 0 : 1));
  return d[x.length][y.length];
}
function parecido(x, y) {
  if (x === y) return 2;
  if (!x || !y) return -1;
  return 1 - lev(x, y) / Math.max(x.length, y.length) >= 0.6 ? 1 : -1;
}

// Alinha as palavras do guião com as da voz (Needleman-Wunsch): o texto vem do guião, o tempo da voz.
function alinhar(guiao, voz) {
  const n = guiao.length, m = voz.length, G = -1;
  const gN = guiao.map(norm), vN = voz.map((w) => norm(w.text));
  const S = new Int32Array((n + 1) * (m + 1)), B = new Uint8Array((n + 1) * (m + 1));
  const I = (i, j) => i * (m + 1) + j;
  for (let i = 1; i <= n; i++) { S[I(i, 0)] = i * G; B[I(i, 0)] = 1; }
  for (let j = 1; j <= m; j++) { S[I(0, j)] = j * G; B[I(0, j)] = 2; }
  for (let i = 1; i <= n; i++) for (let j = 1; j <= m; j++) {
    const d = S[I(i - 1, j - 1)] + parecido(gN[i - 1], vN[j - 1]), u = S[I(i - 1, j)] + G, l = S[I(i, j - 1)] + G;
    if (d >= u && d >= l) { S[I(i, j)] = d; B[I(i, j)] = 0; }
    else if (u >= l) { S[I(i, j)] = u; B[I(i, j)] = 1; }
    else { S[I(i, j)] = l; B[I(i, j)] = 2; }
  }
  const par = new Array(n).fill(null); // índice da palavra da voz para cada palavra do guião
  const extra = new Array(n).fill(null).map(() => []); // palavras da voz a mais, coladas à palavra do guião seguinte
  let i = n, j = m, iguais = 0;
  while (i > 0 || j > 0) {
    const b = i > 0 && j > 0 ? B[I(i, j)] : i > 0 ? 1 : 2;
    if (b === 0) { par[i - 1] = j - 1; if (gN[i - 1] === vN[j - 1]) iguais++; i--; j--; }
    else if (b === 1) i--;
    else { if (i > 0) extra[i - 1].push(j - 1); j--; }
  }
  const out = guiao.map((t, k) => {
    const idx = [...extra[k], ...(par[k] !== null ? [par[k]] : [])].sort((p, q) => p - q);
    return idx.length ? { text: t, start: voz[idx[0]].start, end: voz[idx[idx.length - 1]].end } : { text: t, start: null, end: null };
  });
  // palavras do guião que a voz não disse ou que o whisper não ouviu: tempo repartido entre vizinhas
  for (let k = 0; k < out.length; k++) {
    if (out[k].start !== null) continue;
    let f = k; while (f < out.length && out[f].start === null) f++;
    const t0 = k > 0 ? out[k - 1].end : 0, t1 = f < out.length ? out[f].start : (voz.at(-1)?.end ?? t0);
    const passo = (t1 - t0) / (f - k);
    for (let q = k; q < f; q++) { out[q].start = t0 + passo * (q - k); out[q].end = t0 + passo * (q - k + 1); }
  }
  return { out, cobertura: iguais / Math.max(1, n) };
}

let nota;
if (a.guiao) {
  const texto = readFileSync(path.resolve(a.guiao), "utf8").replace(/\s+/g, " ").trim().split(" ").filter(Boolean);
  const { out, cobertura } = alinhar(texto, palavras);
  nota = `Texto do guião alinhado com a voz: ${(cobertura * 100).toFixed(0)}% das palavras iguais.`;
  if (cobertura < 0.6) nota += " AVISO: menos de 60%, o guião pode não ser o desta voz. Confirma antes de usar.";
  palavras = out;
} else {
  palavras = palavras.map((w) => ({ ...w, text: grafiaPT(w.text) }));
  nota = "Sem guião: só corrigi a grafia BR → PT. Lê as legendas antes de usar (nomes próprios, números).";
}
palavras = palavras.map((w, k) => ({ id: `w${k}`, text: w.text, start: +(+w.start).toFixed(3), end: +(+w.end).toFixed(3) }));

// 4. escrever
mkdirSync(path.join(projeto, "assets"), { recursive: true });
writeFileSync(path.join(projeto, "assets", "palavras.json"), JSON.stringify(palavras, null, 1));
const blocos = [];
let cur = [];
for (const w of palavras) {
  cur.push(w);
  const fim = /[.!?…:]$/.test(w.text) || cur.length >= 7;
  if (fim) { blocos.push(cur); cur = []; }
}
if (cur.length) blocos.push(cur);
const srt = blocos.map((b, k) => `${k + 1}\n${tempo(b[0].start)} --> ${tempo(b.at(-1).end)}\n${b.map((w) => w.text).join(" ")}\n`).join("\n");
writeFileSync(path.join(projeto, "assets", "legendas.srt"), srt);
console.log(JSON.stringify({ ok: true, palavras: palavras.length, duracao: +dur.toFixed(2), ficheiro: "assets/palavras.json", srt: "assets/legendas.srt", nota }));
