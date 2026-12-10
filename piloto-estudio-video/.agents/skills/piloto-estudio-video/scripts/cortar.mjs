// Corta, acelera e desfoca um vídeo bruto a partir de um plano JSON. O original nunca é alterado.
// Uso: node cortar.mjs --plano plano_cortes.json
// plano_cortes.json:
// {
//   "entrada": "bruto/gravacao.mp4",
//   "saida": "assets/resumo.mp4",
//   "segmentos": [ {"de": 12, "ate": 30}, {"de": 95, "ate": 400, "velocidade": 15} ],
//   "desfocar":  [ {"x": 1820, "y": 10, "w": 90, "h": 60}, {"x": 0, "y": 0, "w": 400, "h": 40, "de": 3, "ate": 9} ],
//   "audio": false
// }
// "desfocar" usa píxeis do vídeo original; "de"/"ate" são segundos da SAÍDA (sem eles, o vídeo todo).
import { readFileSync, mkdirSync } from "node:fs";
import path from "node:path";
import { args, duracao, info, must } from "./lib.mjs";

const a = args();
if (!a.plano) { console.error("Falta --plano <ficheiro.json>"); process.exit(1); }
const p = JSON.parse(readFileSync(path.resolve(a.plano), "utf8"));
const entrada = path.resolve(p.entrada), saida = path.resolve(p.saida);
const d = duracao(entrada), v = info(entrada);
const segs = (p.segmentos?.length ? p.segmentos : [{ de: 0, ate: d }]).map((s) => ({
  de: Math.max(0, +s.de), ate: Math.min(d, +s.ate), vel: Math.max(0.25, +(s.velocidade || 1)),
}));
for (const s of segs) if (!(s.ate > s.de)) { console.error(`Segmento inválido: ${JSON.stringify(s)}`); process.exit(1); }
const comAudio = p.audio === true;
const n = segs.length;

let fc = `[0:v]split=${n}${segs.map((_, i) => `[s${i}]`).join("")};`;
segs.forEach((s, i) => { fc += `[s${i}]trim=start=${s.de}:end=${s.ate},setpts=(PTS-STARTPTS)/${s.vel}[v${i}];`; });
if (comAudio) {
  fc += `[0:a]asplit=${n}${segs.map((_, i) => `[t${i}]`).join("")};`;
  segs.forEach((s, i) => {
    const tempos = [];
    let r = s.vel;
    while (r > 100) { tempos.push(100); r /= 100; }
    while (r < 0.5) { tempos.push(0.5); r /= 0.5; }
    tempos.push(r);
    // fades de 12 ms em cada ponta: os cortes não estalam
    const dd = (s.ate - s.de) / s.vel, f = Math.min(0.012, dd / 4);
    fc += `[t${i}]atrim=start=${s.de}:end=${s.ate},asetpts=PTS-STARTPTS,${tempos.map((x) => `atempo=${x}`).join(",")},afade=t=in:d=${f},afade=t=out:st=${(dd - f).toFixed(4)}:d=${f}[a${i}];`;
  });
  fc += segs.map((_, i) => `[v${i}][a${i}]`).join("") + `concat=n=${n}:v=1:a=1[cv][ca];`;
} else {
  fc += segs.map((_, i) => `[v${i}]`).join("") + `concat=n=${n}:v=1:a=0[cv];`;
}
let ult = "[cv]";
(p.desfocar || []).forEach((b, i) => {
  const x = Math.max(0, Math.round(b.x)), y = Math.max(0, Math.round(b.y));
  const w = Math.min(v.width - x, Math.round(b.w)), h = Math.min(v.height - y, Math.round(b.h));
  const quando = b.de !== undefined ? `:enable='between(t,${b.de},${b.ate})'` : "";
  // desfoque forte: o raio é o maior que a caixa permite (letras e caras ficam ilegíveis)
  fc += `${ult}split=2[base${i}][cp${i}];[cp${i}]crop=${w}:${h}:${x}:${y},boxblur=lr='min(w\\,h)/2-1':lp=4:cr='min(cw\\,ch)/2-1':cp=4[bl${i}];[base${i}][bl${i}]overlay=${x}:${y}${quando}[o${i}];`;
  ult = `[o${i}]`;
});
fc += `${ult}fps=30,format=yuv420p[vout]`;

mkdirSync(path.dirname(saida), { recursive: true });
const cmd = ["-hide_banner", "-y", "-i", entrada, "-filter_complex", fc, "-map", "[vout]"];
if (comAudio) cmd.push("-map", "[ca]", "-c:a", "aac", "-b:a", "192k");
cmd.push("-c:v", "libx264", "-crf", "18", "-preset", "veryfast", "-movflags", "+faststart", saida);
console.error(`A cortar ${n} segmento(s)…`);
must("ffmpeg", cmd);
const total = segs.reduce((t, s) => t + (s.ate - s.de) / s.vel, 0);
console.log(JSON.stringify({ ok: true, saida, segundos: +duracao(saida).toFixed(2), esperado: +total.toFixed(2), desfocados: (p.desfocar || []).length }));
