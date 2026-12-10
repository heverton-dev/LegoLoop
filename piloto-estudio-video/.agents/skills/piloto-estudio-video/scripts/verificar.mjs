// Verificação final de um vídeo renderizado, antes de o mostrar.
// Uso: node verificar.mjs --video out/final.mp4 [--parado-max 4] [--movimento-min 60] [--lufs -14] [--sem-som]
// --sem-som: o vídeo é mudo de propósito (insertos, gráficos), a falta de som passa a aviso.
// Mede: duração e formato, partes paradas, percentagem em movimento, pretos, volume (LUFS) e picos,
// e tira uma folha de imagens (20 imagens por folha, o intervalo ajusta-se à duração) para olhares. Escreve VERIFICACAO.md ao lado do vídeo.
import { mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { args, duracao, info, must, run } from "./lib.mjs";

const a = args();
if (!a.video) { console.error("Falta --video <ficheiro>"); process.exit(1); }
const video = path.resolve(a.video);
const paradoMax = +(a["parado-max"] || 4), movMin = +(a["movimento-min"] || 60), alvo = +(a.lufs || -14);
const dur = duracao(video), v = info(video);
const passo = Math.min(2, Math.max(0.25, dur / 20)); // vídeos curtos: imagens mais juntas
const pasta = path.join(path.dirname(video), "verificacao_" + path.basename(video).replace(/\.[^.]+$/, ""));
mkdirSync(pasta, { recursive: true });

// imagem: paradas (≥ 0,5 s, para a % de movimento), pretos e folha de contacto
const r = must("ffmpeg", ["-hide_banner", "-nostats", "-i", video, "-filter_complex",
  `[0:v]split=2[a][b];[a]scale=320:-2,freezedetect=n=0.002:d=0.5,blackdetect=d=0.3:pix_th=0.08,nullsink;[b]fps=1/${passo},scale=400:-2,tile=5x4[f]`,
  "-map", "[f]", "-q:v", "4", "-fps_mode", "passthrough", path.join(pasta, "folha_%02d.jpg")]);
const paradas = [];
for (const m of r.stderr.matchAll(/freeze_(start|end): ([\d.]+)/g)) {
  if (m[1] === "start") paradas.push({ de: +m[2], ate: dur });
  else if (paradas.length) paradas.at(-1).ate = +m[2];
}
const pretos = [...r.stderr.matchAll(/black_start:([\d.]+) black_end:([\d.]+)/g)].map((m) => ({ de: +m[1], ate: +m[2] }));
const tParado = paradas.reduce((t, p) => t + (p.ate - p.de), 0);
const movimento = 100 * (1 - tParado / dur);
const longas = paradas.filter((p) => p.ate - p.de > paradoMax);

// som
const temAudio = run("ffprobe", ["-v", "error", "-select_streams", "a", "-show_entries", "stream=index", "-of", "csv=p=0", video]).stdout.trim() !== "";
let lufs = null, pico = null;
if (temAudio) {
  const s = must("ffmpeg", ["-hide_banner", "-nostats", "-i", video, "-map", "0:a", "-af", "ebur128=peak=true", "-f", "null", "-"]).stderr;
  const resumo = s.slice(s.lastIndexOf("Summary:"));
  lufs = +(resumo.match(/I:\s+(-?[\d.]+) LUFS/) || [])[1];
  pico = +(resumo.match(/Peak:\s+(-?[\d.]+) dBFS/) || [])[1];
}

const linhas = [];
const ok = (c) => (c ? "OK " : "FALHA");
linhas.push(`# Verificação: ${path.basename(video)}`, "");
linhas.push(`- Formato: ${v.width}×${v.height}, ${v.fps.toFixed(2)} fps, ${dur.toFixed(2)} s`);
linhas.push(`- ${ok(longas.length === 0)} Nada parado mais de ${paradoMax} s` + (longas.length ? `: ${longas.map((p) => `${p.de.toFixed(1)}–${p.ate.toFixed(1)} s`).join(", ")}` : ""));
linhas.push(`- ${ok(movimento >= movMin)} Em movimento: ${movimento.toFixed(0)} % (mínimo ${movMin} %)`);
linhas.push(`- ${ok(pretos.length === 0)} Ecrãs pretos: ${pretos.length ? pretos.map((p) => `${p.de.toFixed(1)}–${p.ate.toFixed(1)} s`).join(", ") : "nenhum"}`);
if (temAudio) {
  linhas.push(`- ${ok(Math.abs(lufs - alvo) <= 2)} Volume: ${lufs} LUFS (alvo ${alvo} ± 2)`);
  linhas.push(`- ${ok(pico <= -1)} Pico: ${pico} dBTP (máximo −1)`);
} else linhas.push(a["sem-som"] ? "- AVISO Sem som (pedido mudo)" : "- FALHA Sem som");
linhas.push("", `Folhas para olhar (uma imagem a cada ${passo.toFixed(2)} s, 5 × 4 por folha): ${pasta}`);
linhas.push("Olha para todas antes de dizer que está pronto: texto cortado, legendas tapadas, contas ou e-mails visíveis, cenas repetidas.");
const md = linhas.join("\n") + "\n";
writeFileSync(path.join(path.dirname(video), "VERIFICACAO.md"), md);
console.log(md);
