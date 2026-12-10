// "Ver" um vídeo comprido antes de o editar: folhas de contacto, cortes de cena, esperas paradas e silêncios.
// Uso: node ver.mjs --video bruto/gravacao.mp4 [--cada 5]
// Escreve em .estudio/ver/<nome>/: folha_001.jpg… (4×4 imagens cada) e ver.json
import { mkdirSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { args, duracao, must, run } from "./lib.mjs";

const a = args();
if (!a.video) { console.error("Falta --video <ficheiro>"); process.exit(1); }
const video = path.resolve(a.video);
const dur = duracao(video);
const cada = a.cada ? +a.cada : Math.max(1, Math.round(dur / 160)); // ~160 imagens no máximo (10 folhas)
const nome = path.basename(video).replace(/\.[^.]+$/, "");
const out = path.resolve(".estudio", "ver", nome);
mkdirSync(out, { recursive: true });

const temAudio = run("ffprobe", ["-v", "error", "-select_streams", "a", "-show_entries", "stream=index", "-of", "csv=p=0", video]).stdout.trim() !== "";
const fc = `[0:v]split=2[a][b];[a]fps=1/${cada},scale=480:-2,tile=4x4[folha];` +
  `[b]scale=320:-2,split=2[c][d];[c]freezedetect=n=0.003:d=3,nullsink;[d]select='gt(scene,0.30)',showinfo,nullsink`;
const cmd = ["-hide_banner", "-nostats", "-i", video, "-filter_complex", fc, "-map", "[folha]", "-q:v", "4", "-fps_mode", "passthrough",
  path.join(out, "folha_%03d.jpg")];
if (temAudio) cmd.push("-map", "0:a", "-af", "silencedetect=noise=-35dB:d=0.6", "-f", "null", "-");
console.error(`A ver ${path.basename(video)} (${dur.toFixed(0)} s)…`);
const r = must("ffmpeg", cmd);
const log = r.stderr;

const paradas = [];
for (const m of log.matchAll(/freeze_(start|end): ([\d.]+)/g)) {
  if (m[1] === "start") paradas.push({ de: +(+m[2]).toFixed(1), ate: null });
  else if (paradas.length) paradas.at(-1).ate = +(+m[2]).toFixed(1);
}
if (paradas.length && paradas.at(-1).ate === null) paradas.at(-1).ate = +dur.toFixed(1);
const cortes = [...log.matchAll(/Parsed_showinfo.*?pts_time:([\d.]+)/g)].map((m) => +(+m[1]).toFixed(2));
const silencios = [];
for (const m of log.matchAll(/silence_(start|end): ([\d.]+)/g)) {
  if (m[1] === "start") silencios.push({ de: +(+m[2]).toFixed(2), ate: null });
  else if (silencios.length) silencios.at(-1).ate = +(+m[2]).toFixed(2);
}
const folhas = readdirSync(out).filter((f) => f.startsWith("folha_")).sort().map((f) => path.join(out, f));
const res = {
  video, duracao: +dur.toFixed(2), folhas,
  como_ler: `Cada folha tem 16 imagens (4 linhas × 4 colunas, da esquerda para a direita). A imagem k (a contar de 0 em todas as folhas) é o segundo k × ${cada}. Folha 1 linha 1 coluna 1 = 0 s.`,
  esperas_paradas: paradas.map((p) => ({ ...p, dura: +(p.ate - p.de).toFixed(1) })),
  cortes_de_cena: cortes,
  silencios: temAudio ? silencios : "sem áudio",
};
writeFileSync(path.join(out, "ver.json"), JSON.stringify(res, null, 1));
console.log(JSON.stringify({ ...res, folhas: `${folhas.length} folhas em ${out}`, cortes_de_cena: `${cortes.length} cortes (lista em ver.json)` }, null, 1));
