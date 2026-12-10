// Voz grátis da Google (Gemini TTS) em português de Portugal.
// Precisa de uma chave grátis do Google AI Studio (aistudio.google.com/apikey) na variável GEMINI_API_KEY
// ou num ficheiro .env na pasta do projeto (GEMINI_API_KEY=...). A chave nunca é escrita nem mostrada.
// Uso: node voz-google.mjs --texto guiao.txt --saida assets/voz.wav [--voz Kore|Charon|…] [--estilo "Calmo, tom de documentário"]
// O texto é dividido por parágrafos (uma linha em branco entre eles) e as partes são juntas no fim.
import { existsSync, readFileSync, writeFileSync, mkdirSync, rmSync } from "node:fs";
import path from "node:path";
import { args, duracao, must } from "./lib.mjs";

const a = args();
if (!a.texto || !a.saida) { console.error("Uso: --texto <ficheiro.txt> --saida <voz.wav> [--voz Kore] [--estilo …]"); process.exit(1); }
let chave = process.env.GEMINI_API_KEY || process.env.GOOGLE_API_KEY;
if (!chave && existsSync(".env")) chave = (readFileSync(".env", "utf8").match(/^\s*(?:GEMINI|GOOGLE)_API_KEY\s*=\s*"?([^"\r\n]+)/m) || [])[1];
if (!chave) {
  console.error("Falta a chave. Cria uma grátis em aistudio.google.com/apikey e guarda-a em .env como GEMINI_API_KEY=… (nunca a partilhes).");
  process.exit(1);
}
const modelo = a.modelo || "gemini-3.8-flash-tts";
const voz = a.voz || "Kore";
const estilo = a.estilo || "Upbeat, confident, natural pace.";
// Formato testado: o perfil fica separado do texto, senão o modelo lê a instrução em voz alta.
const perfil = `# AUDIO PROFILE\nNarrator of a Portuguese YouTube channel. Language: European Portuguese from Portugal (Lisbon accent, NOT Brazilian). ${estilo}\n\n# TRANSCRIPT (read only this text, nothing else)\n`;

const partes = readFileSync(path.resolve(a.texto), "utf8").split(/\r?\n\s*\r?\n/).map((p) => p.replace(/\s+/g, " ").trim()).filter(Boolean);
const saida = path.resolve(a.saida);
mkdirSync(path.dirname(saida), { recursive: true });
const tmp = saida + ".partes";
mkdirSync(tmp, { recursive: true });
const ficheiros = [];
for (let i = 0; i < partes.length; i++) {
  let ok = false;
  for (let t = 1; t <= 3 && !ok; t++) {
    const r = await fetch(`https://generativelanguage.googleapis.com/v1beta/models/${modelo}:generateContent`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "x-goog-api-key": chave },
      body: JSON.stringify({
        contents: [{ parts: [{ text: perfil + partes[i] }] }],
        generationConfig: { responseModalities: ["AUDIO"], speechConfig: { voiceConfig: { prebuiltVoiceConfig: { voiceName: voz } } } },
      }),
    });
    if (!r.ok) {
      const msg = (await r.text()).slice(0, 300);
      console.error(`Parte ${i + 1}, tentativa ${t}: HTTP ${r.status} ${msg}`);
      if (r.status === 429 || r.status >= 500) { await new Promise((s) => setTimeout(s, 15000 * t)); continue; }
      process.exit(1);
    }
    const j = await r.json();
    const d = j.candidates?.[0]?.content?.parts?.find((p) => p.inlineData)?.inlineData;
    if (!d) { console.error(`Parte ${i + 1}: resposta sem áudio`); continue; }
    let buf = Buffer.from(d.data, "base64");
    const f = path.join(tmp, `p${String(i).padStart(3, "0")}`);
    if (buf.subarray(0, 4).toString() === "RIFF") writeFileSync(f + ".wav", buf);
    else { // PCM 16-bit mono 24 kHz em bruto: o ffmpeg põe o cabeçalho
      writeFileSync(f + ".pcm", buf);
      must("ffmpeg", ["-v", "error", "-y", "-f", "s16le", "-ar", "24000", "-ac", "1", "-i", f + ".pcm", f + ".wav"]);
    }
    ficheiros.push(f + ".wav");
    ok = true;
    console.error(`Parte ${i + 1}/${partes.length} feita.`);
  }
  if (!ok) { console.error("Desisti depois de 3 tentativas (limite grátis do dia?). Tenta mais tarde."); process.exit(1); }
}
// junta as partes com 0,35 s de pausa e nivela a −16 LUFS
const lista = path.join(tmp, "lista.txt");
must("ffmpeg", ["-v", "error", "-y", "-f", "lavfi", "-i", "anullsrc=r=24000:cl=mono", "-t", "0.35", path.join(tmp, "pausa.wav")]);
writeFileSync(lista, ficheiros.map((f, k) => `file '${f.replace(/\\/g, "/")}'` + (k < ficheiros.length - 1 ? `\nfile '${path.join(tmp, "pausa.wav").replace(/\\/g, "/")}'` : "")).join("\n"));
must("ffmpeg", ["-v", "error", "-y", "-f", "concat", "-safe", "0", "-i", lista, "-af", "loudnorm=I=-16:TP=-1.5:LRA=11", "-ar", "48000", saida]);
rmSync(tmp, { recursive: true, force: true });
console.log(JSON.stringify({ ok: true, saida, segundos: +duracao(saida).toFixed(2), voz, partes: partes.length,
  nota: "Ouve antes de usar: sotaque, nomes próprios e siglas. Transcreve com transcrever.mjs --guiao para as legendas." }));
