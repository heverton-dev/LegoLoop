#!/usr/bin/env python3
"""Motor 3D PBR + Biblioteca de SVGs Proprietarios (Motor Autonomo 2.0).

Renderiza componentes 3D reais via Playwright Chromium + WebGL2 + Three.js local
(sem rede externa) com extrusao chanfrada, iluminacao key+rim PBR, ambiente
reflexivo procedural e DOF controlada; gera tambem SVGs proprietarios da marca
e cataloga ambos no inventario FTS5 (`biblioteca-design.sqlite`).
"""

from __future__ import annotations

import hashlib
import importlib.util
import json
import sys
from pathlib import Path
from typing import Any

from PIL import Image, ImageFilter

PASTA_SCRIPTS = Path(__file__).resolve().parent
RAIZ_SKILL = PASTA_SCRIPTS.parent
THREE_JS_LOCAL = RAIZ_SKILL / "assets" / "vendor" / "three.min.js"


def _carregar_comum():
    spec = importlib.util.spec_from_file_location("conexao_comum", PASTA_SCRIPTS / "2026-12-05_comum.py")
    assert spec and spec.loader
    mod = importlib.util.module_from_spec(spec)
    sys.modules["conexao_comum"] = mod
    spec.loader.exec_module(mod)
    return mod


def _carregar_flow3d():
    spec = importlib.util.spec_from_file_location("ativo_3d_flow", PASTA_SCRIPTS / "2026-12-07_ativo_3d_flow.py")
    if not spec or not spec.loader:
        return None
    mod = importlib.util.module_from_spec(spec)
    sys.modules["ativo_3d_flow"] = mod
    spec.loader.exec_module(mod)
    return mod


def gerar_svg_proprietario(
    tipo: str,
    nome: str,
    cor_primaria: str = "#1E4B9A",
    cor_destaque: str = "#C9A655",
    largura: int = 320,
    altura: int = 120,
    radii_ratio: float = 0.42,
    borda_px: int = 3,
    especificacao: dict[str, Any] | None = None,
) -> str:
    """Gera SVG proprietario vetorial limpo para adornos, pilulas, placas e selos."""
    r = max(6, min(min(largura, altura) // 2, int(round(min(largura, altura) * radii_ratio))))
    gid = hashlib.sha1(f"{tipo}:{nome}:{cor_primaria}:{cor_destaque}".encode()).hexdigest()[:8]
    meta = json.dumps(especificacao or {}, ensure_ascii=False).replace("--", "-")

    if tipo == "pilula_beneficio":
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {largura} {altura}" '
            f'width="{largura}" height="{altura}" data-nome="{nome}">\n'
            f'  <!-- {meta} -->\n'
            f'  <defs>\n'
            f'    <linearGradient id="g_{gid}" x1="0" y1="0" x2="1" y2="1">\n'
            f'      <stop offset="0%" stop-color="{cor_primaria}" stop-opacity="0.96"/>\n'
            f'      <stop offset="100%" stop-color="#0B1F4D" stop-opacity="0.98"/>\n'
            f'    </linearGradient>\n'
            f'  </defs>\n'
            f'  <rect x="{borda_px}" y="{borda_px}" width="{largura - borda_px * 2}" '
            f'height="{altura - borda_px * 2}" rx="{r}" ry="{r}" '
            f'fill="url(#g_{gid})" stroke="{cor_destaque}" stroke-width="{borda_px}"/>\n'
            f'</svg>\n'
        )

    if tipo == "selo_desconto_estrela":
        cx, cy = largura // 2, altura // 2
        rad = min(cx, cy) - 6
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {largura} {altura}" '
            f'width="{largura}" height="{altura}" data-nome="{nome}">\n'
            f'  <!-- {meta} -->\n'
            f'  <defs>\n'
            f'    <radialGradient id="rg_{gid}" cx="35%" cy="30%" r="70%">\n'
            f'      <stop offset="0%" stop-color="{cor_destaque}"/>\n'
            f'      <stop offset="55%" stop-color="{cor_primaria}"/>\n'
            f'      <stop offset="100%" stop-color="#081533"/>\n'
            f'    </radialGradient>\n'
            f'  </defs>\n'
            f'  <circle cx="{cx}" cy="{cy}" r="{rad}" fill="url(#rg_{gid})" '
            f'stroke="{cor_destaque}" stroke-width="4"/>\n'
            f'  <circle cx="{cx}" cy="{cy}" r="{int(rad * 0.84)}" fill="none" '
            f'stroke="#FFFFFF" stroke-opacity="0.35" stroke-width="2" stroke-dasharray="6 4"/>\n'
            f'</svg>\n'
        )

    if tipo == "placa_titulo":
        return (
            f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {largura} {altura}" '
            f'width="{largura}" height="{altura}" data-nome="{nome}">\n'
            f'  <!-- {meta} -->\n'
            f'  <defs>\n'
            f'    <linearGradient id="pl_{gid}" x1="0" y1="0" x2="1" y2="1">\n'
            f'      <stop offset="0%" stop-color="#1E4B9A"/>\n'
            f'      <stop offset="50%" stop-color="{cor_primaria}"/>\n'
            f'      <stop offset="100%" stop-color="#07122B"/>\n'
            f'    </linearGradient>\n'
            f'  </defs>\n'
            f'  <rect x="4" y="4" width="{largura - 8}" height="{altura - 8}" rx="{r}" ry="{r}" '
            f'fill="url(#pl_{gid})" stroke="{cor_destaque}" stroke-width="4"/>\n'
            f'  <line x1="{r}" y1="14" x2="{largura - r}" y2="14" stroke="{cor_destaque}" '
            f'stroke-opacity="0.55" stroke-width="2"/>\n'
            f'</svg>\n'
        )

    # Default: adorno emblema odontologico proprietario Conexao (%) / prisma
    cx, cy = largura // 2, altura // 2
    rad = min(cx, cy) - 8
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {largura} {altura}" '
        f'width="{largura}" height="{altura}" data-nome="{nome}">\n'
        f'  <!-- {meta} -->\n'
        f'  <defs>\n'
        f'    <linearGradient id="ad_{gid}" x1="0" y1="0" x2="1" y2="1">\n'
        f'      <stop offset="0%" stop-color="{cor_destaque}"/>\n'
        f'      <stop offset="100%" stop-color="{cor_primaria}"/>\n'
        f'    </linearGradient>\n'
        f'  </defs>\n'
        f'  <circle cx="{cx}" cy="{cy}" r="{rad}" fill="url(#ad_{gid})" stroke="#FFFFFF" '
        f'stroke-opacity="0.45" stroke-width="4"/>\n'
        f'  <circle cx="{int(cx - rad * 0.28)}" cy="{int(cy - rad * 0.24)}" r="{int(rad * 0.14)}" fill="#FFFFFF"/>\n'
        f'  <circle cx="{int(cx + rad * 0.28)}" cy="{int(cy + rad * 0.24)}" r="{int(rad * 0.14)}" fill="#FFFFFF"/>\n'
        f'  <line x1="{int(cx - rad * 0.34)}" y1="{int(cy + rad * 0.34)}" '
        f'x2="{int(cx + rad * 0.34)}" y2="{int(cy - rad * 0.34)}" '
        f'stroke="#FFFFFF" stroke-width="{max(4, rad // 7)}" stroke-linecap="round"/>\n'
        f'</svg>\n'
    )


def _html_cena_threejs(cfg: dict[str, Any]) -> str:
    cfg_json = json.dumps(cfg, ensure_ascii=False)
    return f"""<!DOCTYPE html>
<html><head><meta charset="utf-8"><style>
html,body{{margin:0;padding:0;background:transparent;overflow:hidden;}}
canvas{{display:block;}}
</style></head>
<body>
<script>
window.__CENA_CFG__ = {cfg_json};
</script>
<script>
window.__RENDERIZAR_CENA__ = function() {{
  const cfg = window.__CENA_CFG__;
  const W = cfg.largura || 512;
  const H = cfg.altura || 512;
  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(34, W / H, 0.1, 100);
  camera.position.set(0, 0, cfg.cam_z || 5.4);

  const renderer = new THREE.WebGLRenderer({{ alpha: true, antialias: true, preserveDrawingBuffer: true }});
  renderer.setSize(W, H);
  renderer.setPixelRatio(1);
  renderer.outputEncoding = THREE.sRGBEncoding;
  renderer.toneMapping = THREE.ACESFilmicToneMapping;
  renderer.toneMappingExposure = 0.95;
  document.body.appendChild(renderer.domElement);

  // Studio HDRI contrastado (fundo escuro + softboxes estreitas para reflexo metalico sem estourar cor)
  const envCanvas = document.createElement('canvas');
  envCanvas.width = 512; envCanvas.height = 256;
  const ctx = envCanvas.getContext('2d');
  const grad = ctx.createLinearGradient(0, 0, 0, 256);
  grad.addColorStop(0.0, '#020714');
  grad.addColorStop(0.35, '#0b2254');
  grad.addColorStop(0.49, '#94b8f0');
  grad.addColorStop(0.51, '#040a18');
  grad.addColorStop(0.84, '#6b5322');
  grad.addColorStop(1.0, '#020611');
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, 512, 256);
  ctx.fillStyle = '#ffffff';
  ctx.fillRect(48, 22, 92, 28);
  ctx.fillRect(350, 32, 74, 24);
  ctx.fillStyle = '#fde68a';
  ctx.fillRect(210, 186, 90, 20);
  const envTex = new THREE.CanvasTexture(envCanvas);
  envTex.mapping = THREE.EquirectangularReflectionMapping;
  scene.environment = envTex;

  const amb = new THREE.AmbientLight('#bfdbfe', 0.28);
  scene.add(amb);

  const rad = ((cfg.luz_deg ?? 45) * Math.PI) / 180;
  const key = new THREE.DirectionalLight('#fff8e6', 1.85);
  key.position.set(Math.cos(rad) * 6, Math.sin(rad) * 5 + 2.2, 5.8);
  scene.add(key);

  const rim = new THREE.DirectionalLight('#60a5fa', 0.95);
  rim.position.set(-Math.cos(rad) * 5.5, -2.5, 3.6);
  scene.add(rim);

  const specSpot = new THREE.PointLight('#ffffff', 1.10, 18);
  specSpot.position.set(-1.8, 2.2, 4.2);
  scene.add(specSpot);

  const corBase = new THREE.Color(cfg.cor_primaria || '#1E4B9A').multiplyScalar(0.52);
  const corBorda = new THREE.Color(cfg.cor_destaque || '#C9A655');

  const matCorpo = new THREE.MeshPhysicalMaterial({{
    color: corBase,
    metalness: cfg.metalness ?? 0.30,
    roughness: cfg.roughness ?? 0.24,
    clearcoat: 0.92,
    clearcoatRoughness: 0.12,
    envMapIntensity: 0.72,
  }});
  const matOuro = new THREE.MeshPhysicalMaterial({{
    color: corBorda,
    metalness: 0.86,
    roughness: 0.22,
    clearcoat: 0.75,
    clearcoatRoughness: 0.14,
    envMapIntensity: 1.15,
  }});
  const matBranco = new THREE.MeshPhysicalMaterial({{
    color: '#FFFFFF',
    metalness: 0.08,
    roughness: 0.16,
    clearcoat: 0.95,
    emissive: '#dbeafe',
    emissiveIntensity: 0.08,
  }});
  const matSombraAO = new THREE.MeshBasicMaterial({{ color: '#03091a', transparent: true, opacity: 0.42 }});

  const group = new THREE.Group();
  const tipo = cfg.tipo || 'moeda_emblema_3d';

  if (tipo === 'placa_titulo_3d') {{
    const pw = 3.55, ph = 1.18, pr = 0.28;
    const shape = new THREE.Shape();
    shape.moveTo(-pw / 2 + pr, -ph / 2);
    shape.lineTo(pw / 2 - pr, -ph / 2);
    shape.quadraticCurveTo(pw / 2, -ph / 2, pw / 2, -ph / 2 + pr);
    shape.lineTo(pw / 2, ph / 2 - pr);
    shape.quadraticCurveTo(pw / 2, ph / 2, pw / 2 - pr, ph / 2);
    shape.lineTo(-pw / 2 + pr, ph / 2);
    shape.quadraticCurveTo(-pw / 2, ph / 2, -pw / 2, ph / 2 - pr);
    shape.lineTo(-pw / 2, -ph / 2 + pr);
    shape.quadraticCurveTo(-pw / 2, -ph / 2, -pw / 2 + pr, -ph / 2);
    const geo = new THREE.ExtrudeGeometry(shape, {{
      depth: 0.34,
      bevelEnabled: true,
      bevelThickness: 0.13,
      bevelSize: 0.10,
      bevelSegments: 7,
    }});
    geo.center();
    const mesh = new THREE.Mesh(geo, matCorpo);
    group.add(mesh);

    const rimShape = new THREE.Shape();
    const rw = pw + 0.14, rh = ph + 0.14, rr = pr + 0.05;
    rimShape.moveTo(-rw / 2 + rr, -rh / 2);
    rimShape.lineTo(rw / 2 - rr, -rh / 2);
    rimShape.quadraticCurveTo(rw / 2, -rh / 2, rw / 2, -rh / 2 + rr);
    rimShape.lineTo(rw / 2, rh / 2 - rr);
    rimShape.quadraticCurveTo(rw / 2, rh / 2, rw / 2 - rr, rh / 2);
    rimShape.lineTo(-rw / 2 + rr, rh / 2);
    rimShape.quadraticCurveTo(-rw / 2, rh / 2, -rw / 2, rh / 2 - rr);
    rimShape.lineTo(-rw / 2, -rh / 2 + rr);
    rimShape.quadraticCurveTo(-rw / 2, -rh / 2, -rw / 2 + rr, -rh / 2);
    const rimGeo = new THREE.ExtrudeGeometry(rimShape, {{
      depth: 0.20,
      bevelEnabled: true,
      bevelThickness: 0.08,
      bevelSize: 0.06,
      bevelSegments: 5,
    }});
    rimGeo.center();
    const rimMesh = new THREE.Mesh(rimGeo, matOuro);
    rimMesh.position.z = -0.07;
    group.add(rimMesh);
  }} else if (tipo === 'anel_halo_3d') {{
    const tor = new THREE.Mesh(new THREE.TorusGeometry(1.22, 0.075, 32, 96), matOuro);
    group.add(tor);
    const inner = new THREE.Mesh(new THREE.TorusGeometry(1.04, 0.032, 24, 72), matCorpo);
    group.add(inner);
  }} else {{
    // Moeda / medalhao 3D com borda extrudada chanfrada, fundo concavo glossy e '%' capsular com sombra AO
    const coinShape = new THREE.Shape();
    coinShape.absarc(0, 0, 1.02, 0, Math.PI * 2, false);
    const discGeo = new THREE.ExtrudeGeometry(coinShape, {{
      depth: 0.26,
      bevelEnabled: true,
      bevelThickness: 0.11,
      bevelSize: 0.09,
      bevelSegments: 7,
      curveSegments: 64,
    }});
    discGeo.center();
    const disc = new THREE.Mesh(discGeo, matCorpo);
    group.add(disc);

    const anelGeo = new THREE.TorusGeometry(1.06, 0.09, 28, 72);
    const anelFrente = new THREE.Mesh(anelGeo, matOuro);
    anelFrente.position.z = 0.16;
    group.add(anelFrente);
    const anelTras = new THREE.Mesh(anelGeo, matOuro);
    anelTras.position.z = -0.16;
    group.add(anelTras);

    // Sombra de contato interna e simbolo '%' em relevo capsular polido
    const barSh = new THREE.Mesh(new THREE.CylinderGeometry(0.11, 0.11, 1.10, 24), matSombraAO);
    barSh.rotation.z = -Math.PI / 4.2;
    barSh.position.set(0.04, -0.04, 0.24);
    group.add(barSh);

    const barTop = new THREE.Mesh(new THREE.SphereGeometry(0.105, 24, 16), matBranco);
    barTop.position.set(0.36, 0.40, 0.30);
    group.add(barTop);
    const barBot = new THREE.Mesh(new THREE.SphereGeometry(0.105, 24, 16), matBranco);
    barBot.position.set(-0.36, -0.40, 0.30);
    group.add(barBot);
    const barra = new THREE.Mesh(new THREE.CylinderGeometry(0.105, 0.105, 1.12, 24), matBranco);
    barra.rotation.z = -Math.PI / 4.2;
    barra.position.z = 0.30;
    group.add(barra);

    for (const [ox, oy] of [[-0.36, 0.32], [0.36, -0.32]]) {{
      const ringAO = new THREE.Mesh(new THREE.TorusGeometry(0.18, 0.055, 18, 36), matSombraAO);
      ringAO.position.set(ox + 0.04, oy - 0.04, 0.24);
      group.add(ringAO);
      const ringPct = new THREE.Mesh(new THREE.TorusGeometry(0.18, 0.068, 22, 42), matBranco);
      ringPct.position.set(ox, oy, 0.30);
      group.add(ringPct);
    }}
  }}

  group.rotation.x = ((cfg.rot_x_deg ?? 12) * Math.PI) / 180;
  group.rotation.y = ((cfg.rot_y_deg ?? -18) * Math.PI) / 180;
  group.rotation.z = ((cfg.rot_z_deg ?? 0) * Math.PI) / 180;
  scene.add(group);
  renderer.render(scene, camera);
  window.__CENA_PRONTA__ = true;
}};
</script>
</body></html>"""


def renderizar_lote_3d_pbr(
    itens: list[dict[str, Any]],
    pasta_saida: str | Path,
    campanha_slug: str = "black-friday-guiada",
    indexar_fts5: bool = True,
    raiz_bib: str | Path | None = None,
) -> dict[str, dict[str, Any]]:
    """Renderiza em lote ativos 3D PBR via WebGL2 Three.js e gera SVGs proprietarios no FTS5.

    Cada item requer:
      id, tipo ('moeda_emblema_3d'|'placa_titulo_3d'|'anel_halo_3d'|'pilula_beneficio'),
      cor_primaria, cor_destaque, largura, altura, rot_x_deg, rot_y_deg, rot_z_deg, blur_px.
    """
    out_dir = Path(pasta_saida)
    out_dir.mkdir(parents=True, exist_ok=True)
    comum = _carregar_comum() if indexar_fts5 else None
    flow_mod = _carregar_flow3d()
    flow_ativos: dict[str, str] = {}
    if flow_mod is not None:
        manif = flow_mod.especificar_lote_flow_3d(out_dir.parent)
        flow_ativos = dict(manif.get("ativos_recortados") or {})
    resultados: dict[str, dict[str, Any]] = {}
    pendentes_webgl: list[tuple[dict[str, Any], Path, Path]] = []

    for item in itens:
        iid = str(item["id"])
        tipo = str(item.get("tipo", "moeda_emblema_3d"))
        cfg_hash = dict(item)
        cfg_hash["_shader"] = "v4-contrast-pbr"
        chave = hashlib.sha1(json.dumps(cfg_hash, sort_keys=True, ensure_ascii=False).encode()).hexdigest()[:10]
        png_path = out_dir / f"2026-12-07_{iid}_{chave}.png"
        svg_path = out_dir / f"2026-12-07_{iid}_{chave}.svg"

        if not svg_path.exists():
            svg_txt = gerar_svg_proprietario(
                tipo="placa_titulo" if tipo == "placa_titulo_3d" else ("pilula_beneficio" if tipo == "pilula_beneficio" else "adorno_3d"),
                nome=iid,
                cor_primaria=str(item.get("cor_primaria", "#1E4B9A")),
                cor_destaque=str(item.get("cor_destaque", "#C9A655")),
                largura=int(item.get("largura", 420)),
                altura=int(item.get("altura", 420)),
                radii_ratio=float(item.get("radii_ratio", 0.32)),
                especificacao=item,
            )
            svg_path.write_text(svg_txt, encoding="utf-8")

        if iid in flow_ativos and Path(flow_ativos[iid]).is_file():
            flow_src = Path(flow_ativos[iid])
            blur_px = float(item.get("blur_px", 0.0))
            larg = int(item.get("largura", 420))
            alt = int(item.get("altura", 420))
            if (not png_path.exists()) or (flow_src.stat().st_mtime > png_path.stat().st_mtime):
                with Image.open(flow_src) as im:
                    im_c = im.convert("RGBA")
                    alfa_limpa = im_c.split()[3].point(lambda a: 255 if a > 12 else 0)
                    bbox = alfa_limpa.getbbox() or im_c.getbbox()
                    if bbox:
                        im_c = im_c.crop(bbox)
                    if tipo == "placa_titulo_3d":
                        im_c = im_c.resize((larg, alt), Image.Resampling.LANCZOS)
                        canvas = im_c
                    else:
                        im_c.thumbnail((larg, alt), Image.Resampling.LANCZOS)
                        canvas = Image.new("RGBA", (larg, alt), (0, 0, 0, 0))
                        ox = (larg - im_c.width) // 2
                        oy = (alt - im_c.height) // 2
                        canvas.paste(im_c, (ox, oy), im_c)
                    if blur_px > 0.25:
                        canvas = canvas.filter(ImageFilter.GaussianBlur(radius=blur_px))
                    canvas.save(png_path)
            resultados[iid] = {"png": str(png_path), "svg": str(svg_path), "cached": True, "origem": "google_flow"}
        elif tipo != "pilula_beneficio" and not png_path.exists():
            pendentes_webgl.append((item, png_path, svg_path))
        else:
            resultados[iid] = {"png": str(png_path) if png_path.exists() else "", "svg": str(svg_path), "cached": True}

    if pendentes_webgl:
        if not THREE_JS_LOCAL.exists():
            raise FileNotFoundError(f"Three.js local nao encontrado em {THREE_JS_LOCAL}")
        from playwright.sync_api import sync_playwright

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True, args=["--use-gl=angle", "--use-angle=swiftshader"])
            try:
                page = browser.new_page(viewport={"width": 720, "height": 720}, device_scale_factor=1)
                for item, png_path, svg_path in pendentes_webgl:
                    w = max(128, min(1400, int(item.get("largura", 512))))
                    h = max(128, min(1400, int(item.get("altura", 512))))
                    page.set_viewport_size({"width": w, "height": h})
                    page.set_content(_html_cena_threejs(item), wait_until="domcontentloaded")
                    page.add_script_tag(path=str(THREE_JS_LOCAL))
                    page.evaluate("window.__RENDERIZAR_CENA__()")
                    page.wait_for_function("window.__CENA_PRONTA__ === true", timeout=10000)
                    page.locator("canvas").screenshot(path=str(png_path), omit_background=True)

                    blur_px = float(item.get("blur_px", 0.0))
                    if blur_px > 0.25:
                        with Image.open(png_path) as im:
                            im.convert("RGBA").filter(ImageFilter.GaussianBlur(radius=blur_px)).save(png_path)

                    resultados[str(item["id"])] = {"png": str(png_path), "svg": str(svg_path), "cached": False}
            finally:
                browser.close()

    if indexar_fts5 and comum is not None:
        for item in itens:
            iid = str(item["id"])
            res = resultados[iid]
            if res.get("svg"):
                comum.promover_componente_fts5(
                    categoria="svgs",
                    nome=f"{campanha_slug}_{iid}_svg",
                    arquivo_origem=res["svg"],
                    campanha_origem=campanha_slug,
                    descricao=str(item.get("descricao_prosa", f"SVG proprietario {iid}")),
                    metadados=item,
                    raiz_bib=raiz_bib,
                )
            if res.get("png"):
                comum.promover_componente_fts5(
                    categoria="adornos-3d",
                    nome=f"{campanha_slug}_{iid}_pbr3d",
                    arquivo_origem=res["png"],
                    campanha_origem=campanha_slug,
                    descricao=str(item.get("descricao_prosa", f"Render PBR Three.js {iid}")),
                    metadados=item,
                    raiz_bib=raiz_bib,
                )
    return resultados
