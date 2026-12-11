import argparse
import concurrent.futures
import json
import re
import shutil
import sys
from pathlib import Path

import aggdraw  # noqa: F401 - necessario para renderizacao vetorial no psd_tools
import numpy as np
from psd_tools import PSDImage


def force_all(_layer) -> bool:
    return True


def sanitize_name(name: str, fallback: str) -> str:
    cleaned = re.sub(r'[<>:"/\\|?*\x00-\x1f]', "_", (name or "").strip())
    cleaned = re.sub(r"\s+", "_", cleaned).strip("._")
    return cleaned[:80] if cleaned else fallback


def has_visible_pixels(img) -> bool:
    if img is None or img.width <= 0 or img.height <= 0:
        return False
    rgba = img.convert("RGBA")
    arr = np.array(rgba)
    return int(arr[:, :, 3].max()) > 0


def render_layer(layer):
    img = layer.composite(layer_filter=force_all, force=True)
    if has_visible_pixels(img):
        return img
    if hasattr(layer, "topil"):
        top = layer.topil()
        if has_visible_pixels(top):
            return top
    return img


def extract_single_psd(psd_path: Path, out_dir: Path, clean: bool = False) -> dict:
    if clean and out_dir.exists():
        shutil.rmtree(out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    psd = PSDImage.open(psd_path)
    manifest = {
        "source": str(psd_path),
        "canvas": {"width": psd.width, "height": psd.height, "color_mode": str(psd.color_mode)},
        "layers": [],
        "stats": {"total_nodes": 0, "exported_pngs": 0, "non_empty_pngs": 0, "skipped_empty": 0, "errors": 0},
    }
    counter = {"idx": 0}

    def walk(layer, parent_dir: Path, rel_dir: str, z_path: list[int]):
        counter["idx"] += 1
        idx = counter["idx"]
        manifest["stats"]["total_nodes"] += 1

        safe = sanitize_name(layer.name, f"layer_{idx}")
        prefix = f"{idx:03d}_{safe}"
        bbox = {
            "left": layer.left,
            "top": layer.top,
            "right": layer.right,
            "bottom": layer.bottom,
            "width": layer.width,
            "height": layer.height,
        }
        node = {
            "id": idx,
            "z_path": z_path,
            "name": layer.name,
            "kind": layer.kind,
            "is_group": layer.is_group(),
            "visible": layer.visible,
            "opacity": layer.opacity,
            "blend_mode": str(layer.blend_mode),
            "bbox": bbox,
        }

        if layer.kind == "type":
            try:
                node["text"] = layer.text
            except Exception:
                node["text"] = None

        if layer.is_group():
            group_dir = parent_dir / prefix
            group_dir.mkdir(parents=True, exist_ok=True)
            child_rel = f"{rel_dir}/{prefix}" if rel_dir else prefix
            node["children"] = [walk(child, group_dir, child_rel, z_path + [i]) for i, child in enumerate(layer)]
            try:
                img = render_layer(layer)
                if img is not None and img.width > 0 and img.height > 0:
                    comp_path = parent_dir / f"{prefix}__group.png"
                    img.save(comp_path)
                    node["group_composite_png"] = f"{rel_dir}/{prefix}__group.png" if rel_dir else f"{prefix}__group.png"
                    manifest["stats"]["exported_pngs"] += 1
                    if has_visible_pixels(img):
                        manifest["stats"]["non_empty_pngs"] += 1
            except Exception as exc:
                node["group_error"] = str(exc)
                manifest["stats"]["errors"] += 1
        else:
            if layer.width > 0 and layer.height > 0:
                try:
                    img = render_layer(layer)
                    if img is not None:
                        png_path = parent_dir / f"{prefix}.png"
                        img.save(png_path)
                        node["png"] = f"{rel_dir}/{prefix}.png" if rel_dir else f"{prefix}.png"
                        manifest["stats"]["exported_pngs"] += 1
                        if has_visible_pixels(img):
                            manifest["stats"]["non_empty_pngs"] += 1
                    else:
                        manifest["stats"]["skipped_empty"] += 1
                except Exception as exc:
                    node["error"] = str(exc)
                    manifest["stats"]["errors"] += 1
            else:
                manifest["stats"]["skipped_empty"] += 1

        return node

    for i, layer in enumerate(psd):
        manifest["layers"].append(walk(layer, out_dir, "", [i]))

    try:
        full_img = psd.composite(layer_filter=force_all, force=True)
        if full_img is not None:
            full_img.save(out_dir / "_preview_completo.png")
            manifest["full_preview"] = "_preview_completo.png"
    except Exception as exc:
        manifest["full_preview_error"] = str(exc)
        manifest["stats"]["errors"] += 1

    manifest_path = out_dir / "manifest.json"
    manifest_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2), encoding="utf-8")
    return {"psd": str(psd_path), "output": str(out_dir), "stats": manifest["stats"]}


def _batch_worker(args: tuple[str, str, bool]) -> dict:
    psd_str, out_str, clean = args
    return extract_single_psd(Path(psd_str), Path(out_str), clean=clean)


def main() -> int:
    parser = argparse.ArgumentParser(description="Motor LegoLoop de extração de camadas PSD para PNG e manifest.json.")
    parser.add_argument("--input", required=True, help="Caminho de um arquivo .psd ou pasta contendo .psd")
    parser.add_argument("--output", required=True, help="Pasta de destino")
    parser.add_argument("--workers", type=int, default=4, help="Processos paralelos para modo lote (padrao: 4)")
    parser.add_argument("--recursive", action="store_true", help="Buscar .psd recursivamente quando --input for pasta")
    parser.add_argument("--clean", action="store_true", help="Limpar pasta de saida antes de extrair")
    parser.add_argument("--saida", default="", help="Arquivo JSON com o resultado {exit_code, ...} (gate do Processo)")
    args = parser.parse_args()
    codigo = _executar(args)
    if args.saida:
        Path(args.saida).parent.mkdir(parents=True, exist_ok=True)
        Path(args.saida).write_text(json.dumps({"exit_code": codigo}, ensure_ascii=False, indent=2), encoding="utf-8")
    return codigo


def _executar(args) -> int:

    src = Path(args.input).resolve()
    dst = Path(args.output).resolve()

    if not src.exists():
        print(json.dumps({"error": f"Caminho nao encontrado: {src}"}), file=sys.stderr)
        return 1

    if src.is_file():
        res = extract_single_psd(src, dst, clean=args.clean)
        print(json.dumps(res, ensure_ascii=False, indent=2))
        return 1 if res["stats"]["errors"] > 0 else 0

    pattern = "**/*.psd" if args.recursive else "*.psd"
    psd_files = sorted(p for p in src.glob(pattern) if p.is_file())
    if not psd_files:
        print(json.dumps({"error": f"Nenhum .psd encontrado em: {src}"}), file=sys.stderr)
        return 1

    dst.mkdir(parents=True, exist_ok=True)
    tasks = []
    for p in psd_files:
        rel_stem = sanitize_name(p.stem, "psd")
        tasks.append((str(p), str(dst / rel_stem), args.clean))

    results = []
    errors = 0
    with concurrent.futures.ProcessPoolExecutor(max_workers=max(1, args.workers)) as pool:
        for res in pool.map(_batch_worker, tasks):
            results.append(res)
            errors += res["stats"]["errors"]

    summary = {"total_psds": len(results), "total_errors": errors, "results": results}
    (dst / "batch_manifest.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps({"total_psds": len(results), "total_errors": errors}, ensure_ascii=False))
    return 1 if errors > 0 else 0


if __name__ == "__main__":
    raise SystemExit(main())
