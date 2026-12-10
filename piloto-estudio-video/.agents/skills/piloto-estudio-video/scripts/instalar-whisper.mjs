// Instala o whisper-cli oficial (ggml-org/whisper.cpp) no Windows, para o HyperFrames transcrever.
// Uso: node instalar-whisper.mjs        → imprime o caminho do whisper-cli.exe
// No Mac/Linux não faz nada: segue o que o "hyperframes doctor" disser.
import { createWriteStream, existsSync, mkdirSync, rmSync } from "node:fs";
import { Readable } from "node:stream";
import { pipeline } from "node:stream/promises";
import path from "node:path";
import { IS_WIN, must, pastaWhisper, procura } from "./lib.mjs";

const RESERVA = "https://github.com/ggml-org/whisper.cpp/releases/download/b5907/whisper-bin-x64.zip";

async function urlMaisRecente() {
  try {
    const r = await fetch("https://api.github.com/repos/ggml-org/whisper.cpp/releases?per_page=20",
      { headers: { "User-Agent": "estudio-video", Accept: "application/vnd.github+json" } });
    if (!r.ok) return RESERVA;
    for (const rel of await r.json()) {
      const a = (rel.assets || []).find((x) => x.name === "whisper-bin-x64.zip");
      if (a) return a.browser_download_url;
    }
  } catch {}
  return RESERVA;
}

async function main() {
  if (!IS_WIN) {
    console.log("Fora do Windows: corre 'hyperframes doctor' e segue a linha do whisper-cpp, se faltar.");
    return;
  }
  const dir = pastaWhisper();
  let exe = procura(dir, "whisper-cli.exe");
  if (exe) { console.log(exe); return; }

  mkdirSync(dir, { recursive: true });
  const url = await urlMaisRecente();
  const zip = path.join(dir, "whisper-bin-x64.zip");
  console.error(`A descarregar ${url}`);
  const r = await fetch(url, { headers: { "User-Agent": "estudio-video" } });
  if (!r.ok) throw new Error(`Download falhou: HTTP ${r.status}`);
  await pipeline(Readable.fromWeb(r.body), createWriteStream(zip));
  // o tar do próprio Windows 10/11 abre .zip (pelo caminho completo: o do Git Bash não abre)
  const tar = path.join(process.env.SystemRoot || "C:\\Windows", "System32", "tar.exe");
  must(tar, ["-xf", zip, "-C", dir]);
  rmSync(zip, { force: true });
  exe = procura(dir, "whisper-cli.exe");
  if (!exe || !existsSync(exe)) throw new Error("O zip não trazia o whisper-cli.exe");
  const v = must(exe, ["--version"]);
  console.error((v.stdout + v.stderr).trim().split("\n")[0]);
  console.log(exe);
}

main().catch((e) => { console.error("ERRO:", e.message); process.exit(1); });
