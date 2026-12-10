// Limpa uma gravação de alguém a falar: tira as pausas longas, os "hã/hum" e as frases repetidas
// (fica sempre a última tentativa). Não corta nada: escreve o plano para o cortar.mjs e um relatório.
// Uso (na pasta do projeto, depois do transcrever.mjs SEM --guiao sobre o áudio da gravação):
//   node limpar.mjs --video ../bruto/apresentador.mp4 [--palavras assets/palavras.json]
//        [--pausa 0.45] [--folga 0.12] [--saida assets/limpo.mp4]
// Escreve: plano_limpeza.json (para: node cortar.mjs --plano plano_limpeza.json)
//          assets/palavras_limpas.json (tempos já na linha do vídeo cortado, para as legendas)
//          LIMPEZA.md (o que foi cortado e porquê, com os segundos do original, para rever)
import { readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { args, duracao } from "./lib.mjs";

const a = args();
if (!a.video) { console.error("Falta --video <gravação>"); process.exit(1); }
const video = path.resolve(a.video);
const palavrasF = path.resolve(a.palavras || "assets/palavras.json");
const PAUSA = +(a.pausa || 0.45);   // silêncio maior do que isto encolhe
const FOLGA = +(a.folga || 0.12);   // respiração que fica antes e depois de cada palavra
const dur = duracao(video);
let w = JSON.parse(readFileSync(palavrasF, "utf8")).map((x) => ({ ...x }));

const norm = (s) => s.toLowerCase().normalize("NFD").replace(/[̀-ͯ]/g, "").replace(/[^\p{L}\p{N}]/gu, "");
const MULETAS = new Set(["ha", "haa", "haaa", "hum", "humm", "hmm", "hm", "ah", "ahh", "eh", "ehh", "uh", "uhm", "um", "umm", "er", "erm", "eeh"]);
const motivos = [];

// 1. muletas ditas sozinhas
for (const x of w) if (MULETAS.has(norm(x.text))) { x.fora = "muleta"; }

// 2. frases repetidas: a mesma sequência de 3+ palavras recomeça pouco depois → fica a última tentativa
const vivas = () => w.filter((x) => !x.fora);
let mudou = true;
while (mudou) {
  mudou = false;
  const v = vivas(), n = v.map((x) => norm(x.text));
  for (let i = 0; i < v.length - 3 && !mudou; i++) {
    for (let j = i + 2; j < Math.min(v.length - 2, i + 30); j++) {
      if (v[j].start - v[i].start > 12) break;
      let k = 0;
      while (j + k < v.length && i + k < j && n[i + k] && n[i + k] === n[j + k]) k++;
      if (k >= 3) {
        for (let q = i; q < j; q++) v[q].fora = "repetição";
        motivos.push(`${v[i].start.toFixed(1)}–${v[j].start.toFixed(1)} s: frase recomeçada ("${v.slice(i, i + k).map((x) => x.text).join(" ")}…"), fica a 2.ª tentativa`);
        mudou = true; break;
      }
    }
  }
}
for (const x of w) if (x.fora === "muleta") motivos.push(`${x.start.toFixed(1)} s: muleta "${x.text}"`);

// 3. segmentos a manter: palavras vivas com folga, juntando as que estão perto
const v = vivas();
const segs = [];
for (const x of v) {
  const de = Math.max(0, x.start - FOLGA), ate = Math.min(dur, x.end + FOLGA);
  const ult = segs.at(-1);
  if (ult && de - ult.ate <= PAUSA - 2 * FOLGA) ult.ate = Math.max(ult.ate, ate);
  else {
    if (ult) motivos.push(`${ult.ate.toFixed(1)}–${de.toFixed(1)} s: pausa de ${(de - ult.ate).toFixed(1)} s`);
    segs.push({ de, ate });
  }
}
// segmentos sobrepostos (folgas que se tocam) fundem-se
for (let i = segs.length - 1; i > 0; i--) if (segs[i].de <= segs[i - 1].ate) { segs[i - 1].ate = Math.max(segs[i - 1].ate, segs[i].ate); segs.splice(i, 1); }

// 4. tempos novos das palavras (para as legendas no vídeo cortado)
let acc = 0;
const mapa = segs.map((s) => { const m = { ...s, novo: acc }; acc += s.ate - s.de; return m; });
const novo = (t) => { const s = mapa.find((m) => t >= m.de - 1e-3 && t <= m.ate + 1e-3); return s ? s.novo + (t - s.de) : null; };
const limpas = v.map((x, k) => ({ id: `w${k}`, text: x.text, start: +novo(x.start).toFixed(3), end: +novo(x.end).toFixed(3) }));

const saida = a.saida || "assets/limpo.mp4";
writeFileSync("plano_limpeza.json", JSON.stringify({
  entrada: path.relative(process.cwd(), video).replace(/\\/g, "/"), saida,
  segmentos: segs.map((s) => ({ de: +s.de.toFixed(3), ate: +s.ate.toFixed(3) })), audio: true,
}, null, 1));
writeFileSync(path.join(path.dirname(palavrasF), "palavras_limpas.json"), JSON.stringify(limpas, null, 1));
const tirado = dur - acc;
writeFileSync("LIMPEZA.md", `# Limpeza\n\nOriginal: ${dur.toFixed(1)} s · fica: ${acc.toFixed(1)} s · tirado: ${tirado.toFixed(1)} s (${(100 * tirado / dur).toFixed(0)} %)\n\n` +
  `Confirma as repetições: o whisper às vezes não escreve um "hã" e junta-o à pausa, e uma frase repetida de propósito também é apanhada.\n\n` +
  motivos.sort((p, q) => parseFloat(p) - parseFloat(q)).map((m) => `- ${m}`).join("\n") + "\n");
console.log(JSON.stringify({ ok: true, original: +dur.toFixed(2), fica: +acc.toFixed(2), segmentos: segs.length,
  muletas: w.filter((x) => x.fora === "muleta").length, repeticoes: motivos.filter((m) => m.includes("recomeçada")).length,
  plano: "plano_limpeza.json", palavras: "assets/palavras_limpas.json", relatorio: "LIMPEZA.md" }));
