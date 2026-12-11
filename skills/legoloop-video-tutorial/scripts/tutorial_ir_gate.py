"""Portão dos contratos IR do processo de vídeo tutorial de aplicação real.

Subcomando: validar <contrato>, com --ir-dir. O flag global --saida grava um JSON com exit_code.
Os gates medem a mídia com ffprobe e ffmpeg. Nenhum dado de aplicação fica no código.
"""

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
import zipfile

HEX = re.compile(r"^#[0-9a-fA-F]{6}$")
SHA = re.compile(r"^[0-9a-f]{64}$")
SUBDOMINIO = re.compile(r"^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$")
SEGREDO = re.compile(r"(?i)(secret|password|senha|token|api[_-]?key)[\"' ]*[:=][\"' ]*[^\s\"',]{8,}")
PRIVADO = re.compile(r"[\w.+-]+@[\w-]+\.[\w.-]+|\d{3}\.\d{3}\.\d{3}-\d{2}|\(\d{2}\)\s?9?\d{4}-\d{4}")
ORIGENS = ("pasta_local", "zip", "github_url")
ESCOPOS = ("showroom", "funcoes", "ambos")
VPS = ("empresarial", "pessoal")
AAA = 7.0
MIN_SEG = 30.0
MAX_SEG = 45.0
HZ = 48000
CRF = 14
TOLERANCIA_MS = 250
PACOTE = ("Dockerfile", "docker-stack.yml", ".env.example", "studio-app.json")


def carregar(ir_dir, nome):
    """Lê um JSON IR com tolerância a BOM."""
    with open(os.path.join(ir_dir, nome + ".ir.json"), encoding="utf-8-sig") as fh:
        return json.load(fh)


def faltam(obj, chaves):
    """Lista as chaves obrigatórias ausentes ou vazias."""
    return [k for k in chaves if k not in obj or obj[k] in (None, "", [])]


def caminho(ir_dir, rel):
    """Resolve um caminho relativo ao diretório dos IR."""
    return os.path.join(ir_dir, rel)


def sha_arquivo(path):
    """Calcula o SHA-256 de um arquivo."""
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        for bloco in iter(lambda: fh.read(1 << 20), b""):
            h.update(bloco)
    return h.hexdigest()


def luminancia(cor):
    """Calcula a luminância relativa WCAG de uma cor #RRGGBB."""
    canais = []
    for i in (1, 3, 5):
        c = int(cor[i:i + 2], 16) / 255
        canais.append(c / 12.92 if c <= 0.03928 else ((c + 0.055) / 1.055) ** 2.4)
    return 0.2126 * canais[0] + 0.7152 * canais[1] + 0.0722 * canais[2]


def contraste(a, b):
    """Calcula a razão de contraste WCAG entre duas cores."""
    la, lb = sorted((luminancia(a), luminancia(b)), reverse=True)
    return (la + 0.05) / (lb + 0.05)


def sonda(path):
    """Mede um arquivo de mídia com ffprobe: duração, áudio e vídeo."""
    cmd = ["ffprobe", "-v", "error", "-show_entries",
           "stream=codec_type,sample_rate,width,height:format=duration", "-of", "json", path]
    r = subprocess.run(cmd, capture_output=True, text=True, timeout=60, stdin=subprocess.DEVNULL)
    if r.returncode != 0:
        raise ValueError(f"ffprobe falhou em {os.path.basename(path)}")
    d = json.loads(r.stdout or "{}")
    out = {"duracao": float((d.get("format") or {}).get("duration") or 0), "hz": None, "w": None, "h": None}
    for s in d.get("streams") or []:
        if s.get("codec_type") == "audio":
            out["hz"] = int(s.get("sample_rate") or 0)
        if s.get("codec_type") == "video":
            out["w"], out["h"] = s.get("width"), s.get("height")
    return out


def congelado(path):
    """Detecta trecho de vídeo parado com ffmpeg freezedetect (2 s sem mudança)."""
    cmd = ["ffmpeg", "-v", "info", "-i", path, "-vf", "freezedetect=n=-60dB:d=2", "-an", "-f", "null", "-"]
    r = subprocess.run(cmd, capture_output=True, text=True, timeout=180, stdin=subprocess.DEVNULL)
    return r.stderr.count("freeze_start")


def existe(ir_dir, rel, erros, rotulo):
    """Confere que um arquivo declarado existe e devolve o caminho."""
    p = caminho(ir_dir, rel or "")
    if not rel or not os.path.isfile(p):
        erros.append(f"{rotulo} sem arquivo: {rel}")
        return None
    return p


def herdar(validador, ir_dir, rotulo):
    """Roda o validador do contrato anterior, que veio de uma parada humana, e herda os erros."""
    try:
        res, ok = validador(ir_dir)
    except (OSError, ValueError, KeyError, TypeError) as exc:
        return [f"{rotulo}: {type(exc).__name__}: {exc}"]
    return [] if ok else [f"{rotulo}: {e}" for e in res.get("erros", [])]


def val_brief(ir_dir):
    """TutorialBrief: origem, escopo e VPS definidos."""
    ir = carregar(ir_dir, "brief")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "source_type", "source_location", "scope", "target_vps"])]
    for chave, ok in (("source_type", ORIGENS), ("scope", ESCOPOS), ("target_vps", VPS)):
        if ir.get(chave) and ir[chave] not in ok:
            erros.append(f"{chave} fora de {list(ok)}: {ir[chave]}")
    return {"app": ir.get("app_slug"), "escopo": ir.get("scope"), "erros": erros}, not erros


def val_workspace(ir_dir):
    """NormalizedWorkspace: leitura somente, prévia com HTTP 200 e zero credenciais."""
    ir = carregar(ir_dir, "workspace")
    erros = herdar(val_brief, ir_dir, "briefing")
    erros += [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "workspace_dir", "preview_url", "read_only"])]
    if ir.get("read_only") is not True:
        erros.append("o código-fonte precisa ficar somente leitura")
    if ir.get("preview_http_status") != 200:
        erros.append(f"prévia sem HTTP 200: {ir.get('preview_http_status')}")
    for nome in sorted(os.listdir(ir_dir)):
        if nome.endswith(".ir.json"):
            with open(caminho(ir_dir, nome), encoding="utf-8-sig") as fh:
                if SEGREDO.search(fh.read()):
                    erros.append(f"credencial gravada em {nome}")
    return {"app": ir.get("app_slug"), "erros": erros}, not erros


def val_brand(ir_dir):
    """BrandTheme: cores reais, logo ou fallback declarado e contraste AAA do texto da marca."""
    ir = carregar(ir_dir, "brand")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["primary_color", "accent_color", "background_color", "font_family", "brand_text_color"])]
    for k in ("primary_color", "accent_color", "background_color", "brand_text_color"):
        if ir.get(k) and not HEX.match(str(ir[k])):
            erros.append(f"cor inválida: {k}")
    if ir.get("logo_path"):
        existe(ir_dir, ir["logo_path"], erros, "logo")
    elif ir.get("logo_fallback") is not True:
        erros.append("sem logo e sem fallback neutro declarado")
    existe(ir_dir, ir.get("design_tokens"), erros, "design-tokens.json")
    razao = None
    if not erros:
        razao = round(contraste(ir["background_color"], ir["brand_text_color"]), 2)
        if razao < AAA:
            erros.append(f"contraste do texto da marca {razao} abaixo de {AAA}")
    return {"contraste_texto_marca": razao, "erros": erros}, not erros


def val_features(ir_dir):
    """FeatureCatalogDraft: cada função com evidência real do DOM e estimativa de 30 s."""
    ir = carregar(ir_dir, "features")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "features"])]
    ids = [f.get("id") for f in ir.get("features") or []]
    if len(ids) != len(set(ids)):
        erros.append("ids de função repetidos")
    for f in ir.get("features") or []:
        if not (f.get("rota") or f.get("seletor")):
            erros.append(f"função {f.get('id')} sem rota nem seletor")
        if not f.get("dom_evidence"):
            erros.append(f"função {f.get('id')} sem evidência do DOM")
        if float(f.get("estimated_seconds", 0)) < MIN_SEG:
            erros.append(f"função {f.get('id')} estimada abaixo de {MIN_SEG:.0f} s")
    return {"funcoes": len(ids), "erros": erros}, not erros


def val_catalog(ir_dir):
    """ApprovedCatalog: aprovação humana, funções dentro do rascunho, jornada e perfil."""
    ir = carregar(ir_dir, "catalog")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "approved_features", "approved_by"])]
    if not isinstance(ir.get("include_showroom"), bool):
        erros.append("include_showroom precisa ser verdadeiro ou falso")
    rascunho = {f.get("id") for f in carregar(ir_dir, "features").get("features") or []}
    for f in ir.get("approved_features") or []:
        if f.get("id") not in rascunho:
            erros.append(f"função aprovada fora do rascunho: {f.get('id')}")
        if not f.get("jornada") or not f.get("perfil"):
            erros.append(f"função {f.get('id')} sem jornada ou perfil")
    return {"aprovadas": len(ir.get("approved_features") or []), "erros": erros}, not erros


def val_showroom_script(ir_dir):
    """ShowroomScript: cenas do catálogo motion e voz separada do texto de tela."""
    ir = carregar(ir_dir, "showroom_script")
    erros = herdar(val_catalog, ir_dir, "catálogo aprovado")
    erros += [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "scenes"])]
    ids_motion = None
    if ir.get("motion_catalog"):
        p = existe(ir_dir, ir["motion_catalog"], erros, "catálogo motion")
        if p:
            with open(p, encoding="utf-8-sig") as fh:
                ids_motion = {c.get("id") for c in json.load(fh).get("components") or []}
    else:
        erros.append("catálogo motion não declarado")
    for c in ir.get("scenes") or []:
        if not c.get("texto_voz") or not c.get("texto_tela"):
            erros.append(f"cena {c.get('id')} sem texto_voz ou texto_tela")
        elif c["texto_voz"].strip() == c["texto_tela"].strip():
            erros.append(f"cena {c.get('id')} repete a voz na tela")
        if ids_motion is not None and c.get("motion_id") not in ids_motion:
            erros.append(f"cena {c.get('id')} fora do catálogo motion")
    return {"cenas": len(ir.get("scenes") or []), "erros": erros}, not erros


def val_function_scripts(ir_dir):
    """FunctionScripts: um roteiro por função aprovada, 30 a 45 s, passos reais, sem dado pessoal."""
    ir = carregar(ir_dir, "function_scripts")
    erros = herdar(val_catalog, ir_dir, "catálogo aprovado")
    erros += [f"campo ausente: {k}" for k in faltam(ir, ["app_slug", "tutorials"])]
    aprovadas = {f["id"] for f in carregar(ir_dir, "catalog").get("approved_features") or []}
    vistos = set()
    for t in ir.get("tutorials") or []:
        vistos.add(t.get("feature"))
        dur = float(t.get("target_duration_sec", 0))
        if not MIN_SEG <= dur <= MAX_SEG:
            erros.append(f"tutorial {t.get('feature')} com {dur:.0f} s fora de {MIN_SEG:.0f}-{MAX_SEG:.0f}")
        passos = t.get("steps") or []
        if not passos:
            erros.append(f"tutorial {t.get('feature')} sem passos")
        for p in passos:
            if not (p.get("seletor") and p.get("acao")):
                erros.append(f"passo {p.get('id')} sem seletor e ação reais")
            if PRIVADO.search(json.dumps(p, ensure_ascii=False)):
                erros.append(f"passo {p.get('id')} com dado pessoal real")
    for f in sorted(aprovadas - vistos):
        erros.append(f"função aprovada sem roteiro: {f}")
    for f in sorted(vistos - aprovadas):
        erros.append(f"roteiro de função não aprovada: {f}")
    return {"roteiros": len(vistos), "erros": erros}, not erros


def val_audio(ir_dir):
    """AudioTimestamps: WAV de 48 kHz medido por ffprobe e passos em ordem."""
    ir = carregar(ir_dir, "audio")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["wav_files", "sample_rate_hz", "step_timestamps_ms"])]
    medidos = {}
    for w in ir.get("wav_files") or []:
        p = existe(ir_dir, w, erros, "wav")
        if p:
            m = sonda(p)
            medidos[w] = m["hz"]
            if m["hz"] != HZ:
                erros.append(f"{w} com {m['hz']} Hz, esperado {HZ}")
    for passo, ts in (ir.get("step_timestamps_ms") or {}).items():
        if not (isinstance(ts, list) and len(ts) == 2 and 0 <= ts[0] < ts[1]):
            erros.append(f"timestamp inválido no passo {passo}")
    return {"wav_medidos": medidos, "erros": erros}, not erros


def val_showroom_video(ir_dir):
    """ShowroomVideo: MP4 16:9, CRF 14, ducking e marca só do BrandTheme."""
    ir = carregar(ir_dir, "showroom_video")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["mp4_path", "duration_sec", "crf", "resolution"])]
    if ir.get("crf") != CRF:
        erros.append(f"CRF {ir.get('crf')} diferente de {CRF}")
    if ir.get("ducking") is not True:
        erros.append("ducking de áudio não declarado")
    medido = None
    p = existe(ir_dir, ir.get("mp4_path"), erros, "showroom")
    if p:
        medido = sonda(p)
        if not medido["w"] or abs(medido["w"] * 9 - medido["h"] * 16) > 16:
            erros.append(f"proporção {medido['w']}x{medido['h']} não é 16:9")
        if abs(medido["duracao"] - float(ir.get("duration_sec", 0))) > 1.0:
            erros.append("duração medida difere da declarada")
    marca = carregar(ir_dir, "brand")
    paleta = {marca[k].lower() for k in ("primary_color", "accent_color", "background_color", "brand_text_color")}
    for cor in ir.get("brand_colors_used") or []:
        if str(cor).lower() not in paleta:
            erros.append(f"cor fora do BrandTheme: {cor}")
    return {"medido": medido, "erros": erros}, not erros


def val_raw(ir_dir):
    """RawScreenVideos: gravação real, sem trecho parado e ações nos timestamps da voz."""
    ir = carregar(ir_dir, "raw")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["video_files", "viewport", "action_trace"])]
    paradas = {}
    for v in ir.get("video_files") or []:
        p = existe(ir_dir, v, erros, "vídeo bruto")
        if p:
            paradas[v] = congelado(p)
            if paradas[v]:
                erros.append(f"{v} com {paradas[v]} trecho(s) parado(s)")
    esperado = carregar(ir_dir, "audio").get("step_timestamps_ms") or {}
    for acao in ir.get("action_trace") or []:
        ts = esperado.get(acao.get("passo"))
        if ts is None:
            erros.append(f"ação em passo sem narração: {acao.get('passo')}")
        elif abs(int(acao.get("t_ms", -10**9)) - ts[0]) > TOLERANCIA_MS:
            erros.append(f"ação do passo {acao.get('passo')} fora do timestamp da voz")
    return {"trechos_parados": paradas, "erros": erros}, not erros


def srt_ok(path):
    """Confere que o SRT tem tempos crescentes e ao menos uma legenda."""
    tempos = re.findall(r"(\d+):(\d+):(\d+),(\d+) --> (\d+):(\d+):(\d+),(\d+)", open(path, encoding="utf-8-sig").read())
    ms = lambda h, m, s, c: ((int(h) * 60 + int(m)) * 60 + int(s)) * 1000 + int(c)
    ultimo = -1
    for t in tempos:
        ini, fim = ms(*t[:4]), ms(*t[4:])
        if not ini < fim or ini < ultimo:
            return False
        ultimo = ini
    return bool(tempos)


def val_tutorial_videos(ir_dir):
    """TutorialVideos: vídeo real no mockup, prévias e legendas sincronizadas."""
    ir = carregar(ir_dir, "tutorial_videos")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["mp4_files", "preview_mp4_files", "srt_files", "mockup_component"])]
    if ir.get("mockup_component") and os.path.basename(ir["mockup_component"]) != "DeviceMockups.tsx":
        erros.append("o mockup precisa ser DeviceMockups.tsx")
    for lista, rotulo in (("mp4_files", "tutorial"), ("preview_mp4_files", "prévia")):
        for v in ir.get(lista) or []:
            existe(ir_dir, v, erros, rotulo)
    if len(ir.get("mp4_files") or []) != len(ir.get("srt_files") or []):
        erros.append("quantidade de SRT diferente da de tutoriais")
    for s in ir.get("srt_files") or []:
        p = existe(ir_dir, s, erros, "legenda")
        if p and not srt_ok(p):
            erros.append(f"legenda fora de sincronia ou vazia: {s}")
    return {"tutoriais": len(ir.get("mp4_files") or []), "erros": erros}, not erros


def val_qa(ir_dir):
    """QAReport: mede de novo duração, áudio e contraste da legenda de cada tutorial."""
    ir = carregar(ir_dir, "qa_report")
    vids = carregar(ir_dir, "tutorial_videos")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["passed", "min_duration_sec", "audio_hz_verified", "frame_samples"])]
    menor, hzs = None, set()
    for v in vids.get("mp4_files") or []:
        p = existe(ir_dir, v, erros, "tutorial")
        if not p:
            continue
        m = sonda(p)
        menor = m["duracao"] if menor is None else min(menor, m["duracao"])
        hzs.add(m["hz"])
        if m["duracao"] < MIN_SEG:
            erros.append(f"{v} com {m['duracao']:.1f} s, abaixo de {MIN_SEG:.0f} s")
        if m["hz"] != HZ:
            erros.append(f"{v} com áudio {m['hz']} Hz, esperado {HZ}")
        if congelado(p):
            erros.append(f"{v} com quadros congelados")
    if carregar(ir_dir, "brief").get("scope") in ("showroom", "ambos"):
        ps = existe(ir_dir, carregar(ir_dir, "showroom_video").get("mp4_path"), erros, "showroom")
        if ps and sonda(ps)["hz"] != HZ:
            erros.append(f"showroom com áudio diferente de {HZ} Hz")
    if ir.get("legenda_fg") and ir.get("legenda_bg"):
        razao = contraste(ir["legenda_bg"], ir["legenda_fg"])
        if razao < AAA:
            erros.append(f"contraste da legenda {razao:.2f} abaixo de {AAA}")
    else:
        erros.append("cores da legenda ausentes")
    if ir.get("passed") is not True:
        erros.append("o relatório de QA não está aprovado")
    return {"menor_duracao_s": menor, "hz": sorted(h for h in hzs if h), "erros": erros}, not erros


def val_approved(ir_dir):
    """ApprovedVideos: aprovação humana cobre todos os tutoriais e o showroom do escopo."""
    ir = carregar(ir_dir, "approved")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["approved_items", "approved_at", "approved_by"])]
    vids = carregar(ir_dir, "tutorial_videos")
    esperado = {os.path.basename(v) for v in vids.get("mp4_files") or []}
    if carregar(ir_dir, "brief").get("scope") in ("showroom", "ambos"):
        esperado.add(os.path.basename(carregar(ir_dir, "showroom_video").get("mp4_path", "")))
    aprovados = {os.path.basename(x) for x in ir.get("approved_items") or []}
    for x in sorted(esperado - aprovados):
        erros.append(f"vídeo sem aprovação: {x}")
    return {"aprovados": len(aprovados), "erros": erros}, not erros


def val_vitrine(ir_dir):
    """VitrineStaticSite: JSON válidos, HTML gerado pela ferramenta e só vídeos aprovados."""
    ir = carregar(ir_dir, "vitrine")
    erros = herdar(val_approved, ir_dir, "aprovação dos vídeos")
    erros += [f"campo ausente: {k}" for k in faltam(ir, ["empresa_json", "catalogo_json", "dist_dir", "index_html"])]
    if ir.get("generated_by") != "tutorial.py vitrine" or ir.get("manual_edit") is not False:
        erros.append("a vitrine precisa nascer de tutorial.py vitrine, sem edição manual")
    dados = {}
    for chave in ("empresa_json", "catalogo_json"):
        p = existe(ir_dir, ir.get(chave), erros, chave)
        if p:
            with open(p, encoding="utf-8-sig") as fh:
                dados[chave] = json.load(fh)
    existe(ir_dir, ir.get("index_html"), erros, "index.html")
    if "catalogo_json" in dados:
        aprovados = {os.path.basename(x) for x in carregar(ir_dir, "approved").get("approved_items") or []}
        for item in dados["catalogo_json"].get("itens") or []:
            if os.path.basename(item.get("video", "")) not in aprovados:
                erros.append(f"vitrine com vídeo não aprovado: {item.get('video')}")
    return {"erros": erros}, not erros


def val_zip(ir_dir):
    """LauncherZipPackage: arquivos obrigatórios, zero .env e zero segredo (AC-ZIP-001)."""
    ir = carregar(ir_dir, "zip")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["zip_path", "dockerfile", "docker_stack_yml", "env_example", "studio_app_json"])]
    p = existe(ir_dir, ir.get("zip_path"), erros, "zip")
    soma = None
    if p:
        soma = sha_arquivo(p)
        with zipfile.ZipFile(p) as z:
            nomes = [n for n in z.namelist() if not n.endswith("/")]
            base = {os.path.basename(n) for n in nomes}
            for obrig in PACOTE:
                if obrig not in base:
                    erros.append(f"pacote sem {obrig}")
            for n in nomes:
                b = os.path.basename(n)
                if b == ".env" or (b.startswith(".env.") and b != ".env.example"):
                    erros.append(f"AC-ZIP-001: {n} dentro do pacote")
                elif b.endswith((".yml", ".json", ".example", ".txt", ".html", ".md")) or b == "Dockerfile":
                    if SEGREDO.search(z.read(n).decode("utf-8", "ignore")):
                        erros.append(f"segredo em texto no pacote: {n}")
    return {"zip_sha256": soma, "erros": erros}, not erros


def val_deploy(ir_dir):
    """DeployConfirmation: VPS do briefing, subdomínio válido e hash do zip conferido."""
    ir = carregar(ir_dir, "deploy")
    erros = [f"campo ausente: {k}" for k in faltam(ir, ["target_vps", "subdomain", "zip_sha256", "confirmed_by"])]
    if ir.get("target_vps") != carregar(ir_dir, "brief").get("target_vps"):
        erros.append("VPS confirmada difere da VPS do briefing")
    if ir.get("subdomain") and not SUBDOMINIO.match(ir["subdomain"]):
        erros.append(f"subdomínio inválido: {ir['subdomain']}")
    zipir = carregar(ir_dir, "zip")
    p = caminho(ir_dir, zipir.get("zip_path", ""))
    if os.path.isfile(p) and ir.get("zip_sha256") != sha_arquivo(p):
        erros.append("o hash confirmado não é o do pacote")
    return {"subdominio": ir.get("subdomain"), "erros": erros}, not erros


def val_receipt(ir_dir):
    """LiveVitrineReceipt: HTTP 200 no subdomínio confirmado e registro no Launcher."""
    ir = carregar(ir_dir, "receipt")
    erros = herdar(val_deploy, ir_dir, "confirmação do deploy")
    erros += [f"campo ausente: {k}" for k in faltam(ir, ["public_url", "http_status", "launcher_app_id", "deployed_at"])]
    if ir.get("http_status") != 200:
        erros.append(f"HTTP {ir.get('http_status')} em vez de 200")
    sub = carregar(ir_dir, "deploy").get("subdomain", "")
    if ir.get("public_url") and sub not in ir["public_url"]:
        erros.append("a URL pública não usa o subdomínio confirmado")
    return {"url": ir.get("public_url"), "erros": erros}, not erros


VALIDAR = {
    "brief": val_brief, "workspace": val_workspace, "brand": val_brand, "features": val_features,
    "catalog": val_catalog, "showroom_script": val_showroom_script, "function_scripts": val_function_scripts,
    "audio": val_audio, "showroom_video": val_showroom_video, "raw": val_raw,
    "tutorial_videos": val_tutorial_videos, "qa": val_qa, "approved": val_approved,
    "vitrine": val_vitrine, "zip": val_zip, "deploy": val_deploy, "receipt": val_receipt,
}


def main():
    """Despacha o contrato e grava o JSON de saída com exit_code."""
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--saida", required=True)
    sub = p.add_subparsers(dest="cmd", required=True)
    v = sub.add_parser("validar")
    v.add_argument("contrato", choices=sorted(VALIDAR))
    v.add_argument("--ir-dir", required=True)
    args = p.parse_args()
    try:
        res, ok = VALIDAR[args.contrato](args.ir_dir)
    except (OSError, ValueError, KeyError, TypeError, zipfile.BadZipFile, subprocess.TimeoutExpired) as exc:
        res, ok = {"erros": [f"{type(exc).__name__}: {exc}"]}, False
    res["exit_code"] = 0 if ok else 1
    os.makedirs(os.path.dirname(os.path.abspath(args.saida)), exist_ok=True)
    with open(args.saida, "w", encoding="utf-8") as fh:
        json.dump(res, fh, indent=2, ensure_ascii=False)
    print(json.dumps(res, ensure_ascii=False))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
