// Funções comuns aos scripts do estudio-video. Só Node (vem com o HyperFrames), sem pacotes extra.
import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, statSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const SKILL_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
export const IS_WIN = process.platform === "win32";

export function args(argv = process.argv.slice(2)) {
  const out = { _: [] };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a.startsWith("--")) {
      const k = a.slice(2);
      const v = argv[i + 1] && !argv[i + 1].startsWith("--") ? argv[++i] : true;
      if (out[k] === undefined) out[k] = v;
      else out[k] = [].concat(out[k], v);
    } else out._.push(a);
  }
  return out;
}

export function run(cmd, cmdArgs, opts = {}) {
  const r = spawnSync(cmd, cmdArgs, { encoding: "utf8", maxBuffer: 1 << 28, ...opts });
  if (r.error) throw r.error;
  return r;
}

export function must(cmd, cmdArgs, opts = {}) {
  const r = run(cmd, cmdArgs, opts);
  if (r.status !== 0) {
    console.error((r.stderr || "").split("\n").slice(-15).join("\n"));
    throw new Error(`${cmd} falhou (código ${r.status})`);
  }
  return r;
}

export function duracao(file) {
  const r = must("ffprobe", ["-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", file]);
  return parseFloat(r.stdout.trim());
}

export function info(file) {
  const r = must("ffprobe", ["-v", "error", "-select_streams", "v:0", "-show_entries",
    "stream=width,height,r_frame_rate", "-of", "json", file]);
  const s = JSON.parse(r.stdout).streams?.[0];
  if (!s) return { width: 0, height: 0, fps: 0 };
  const [n, d] = s.r_frame_rate.split("/").map(Number);
  return { width: s.width, height: s.height, fps: d ? n / d : n };
}

// O lançador oficial do HyperFrames, instalado ao lado desta skill (mesma pasta de skills).
export function launcherHyperframes() {
  const candidatos = [
    path.resolve(SKILL_DIR, "..", "hyperframes", "scripts", "plugin-cli.mjs"),
    path.resolve(process.cwd(), ".agents", "skills", "hyperframes", "scripts", "plugin-cli.mjs"),
    path.resolve(process.cwd(), ".claude", "skills", "hyperframes", "scripts", "plugin-cli.mjs"),
  ];
  return candidatos.find(existsSync) || null;
}

// Versão do HyperFrames com que esta skill foi testada (30/11/2026). Muda só depois de testar outra.
export const VERSAO_HF = "0.10.1";

export function hyperframes(cmdArgs, opts = {}) {
  const l = launcherHyperframes();
  if (!l) throw new Error(`Não encontrei as skills do HyperFrames. Corre: npx skills add https://github.com/heygen-com/hyperframes/tree/v${VERSAO_HF} -a antigravity -y`);
  return run(process.execPath, [l, "--cli-version", VERSAO_HF, ...cmdArgs], opts);
}

export function procura(dir, nome) {
  if (!existsSync(dir)) return null;
  for (const e of readdirSync(dir)) {
    const p = path.join(dir, e);
    if (e.toLowerCase() === nome.toLowerCase()) return p;
    if (statSync(p).isDirectory()) {
      const r = procura(p, nome);
      if (r) return r;
    }
  }
  return null;
}

export function pastaWhisper() {
  const base = process.env.LOCALAPPDATA || path.join(process.env.USERPROFILE || ".", "AppData", "Local");
  return path.join(base, "estudio-video", "whisper");
}

export function tempo(s) {
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), x = s % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${x.toFixed(3).padStart(6, "0").replace(".", ",")}`;
}
