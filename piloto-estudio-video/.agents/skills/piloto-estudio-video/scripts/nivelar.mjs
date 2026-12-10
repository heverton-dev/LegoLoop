// Nivela uma voz (ou qualquer áudio) para o volume certo do YouTube, sem distorcer.
// Uso: node nivelar.mjs --entrada voz/take.wav --saida estudio/assets/voz.wav [--lufs -14] [--pico -1.5]
// Duas passagens: mede primeiro, depois aplica (fica a ±0,5 LUFS do alvo, em vez de ~2 LUFS abaixo).
import path from "node:path";
import { mkdirSync } from "node:fs";
import { args, must } from "./lib.mjs";

const a = args();
if (!a.entrada || !a.saida) { console.error("Uso: --entrada <áudio> --saida <wav> [--lufs -14] [--pico -1.5]"); process.exit(1); }
const ent = path.resolve(a.entrada), sai = path.resolve(a.saida);
const I = +(a.lufs || -14), TP = +(a.pico || -1.5);
mkdirSync(path.dirname(sai), { recursive: true });

const m = must("ffmpeg", ["-hide_banner", "-nostats", "-i", ent, "-af", `loudnorm=I=${I}:TP=${TP}:LRA=20:print_format=json`, "-f", "null", "-"]).stderr;
const j = JSON.parse(m.slice(m.lastIndexOf("{"), m.lastIndexOf("}") + 1));
const filtro = `loudnorm=I=${I}:TP=${TP}:LRA=20:measured_I=${j.input_i}:measured_TP=${j.input_tp}:measured_LRA=${j.input_lra}:measured_thresh=${j.input_thresh}:offset=${j.target_offset}:linear=true`;
must("ffmpeg", ["-v", "error", "-y", "-i", ent, "-af", filtro, "-ar", "48000", sai]);
const f = must("ffmpeg", ["-hide_banner", "-nostats", "-i", sai, "-af", "ebur128=peak=true", "-f", "null", "-"]).stderr;
const r = f.slice(f.lastIndexOf("Summary:"));
console.log(JSON.stringify({ ok: true, saida: sai, antes_lufs: +j.input_i, depois_lufs: +(r.match(/I:\s+(-?[\d.]+)/) || [])[1], pico_dbtp: +(r.match(/Peak:\s+(-?[\d.]+)/) || [])[1] }));
