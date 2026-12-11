"""Portão de qualidade em 5 pontos para clipes encadeados do pipeline Muse."""

import json
import os
import re
import subprocess
import sys


def ffprobe_info(path):
    """Retorna metadados de vídeo e áudio de um arquivo de mídia via ffprobe."""
    cmd = [
        "ffprobe",
        "-v",
        "quiet",
        "-print_format",
        "json",
        "-show_streams",
        "-show_format",
        path,
    ]
    out = subprocess.check_output(cmd, text=True)
    return json.loads(out)


def image_dimensions(image_path):
    """Lê largura e altura de uma imagem âncora via ffprobe."""
    info = ffprobe_info(image_path)
    for stream in info.get("streams", []):
        if stream.get("codec_type") == "video":
            return int(stream["width"]), int(stream["height"])
    raise RuntimeError(f"Stream de imagem não encontrado em {image_path}")


def measure_ssim_img(video_path, ref_image):
    """Mede o SSIM médio entre o primeiro quadro do vídeo e a imagem âncora."""
    cmd = [
        "ffmpeg",
        "-y",
        "-i",
        video_path,
        "-i",
        ref_image,
        "-filter_complex",
        "[0:v]select=eq(n\\,0)[v0];[v0][1:v]scale2ref[v0s][ref];[v0s][ref]ssim",
        "-frames:v",
        "1",
        "-f",
        "null",
        "-",
    ]
    res = subprocess.run(cmd, capture_output=True, text=True)
    matches = re.findall(r"All:([0-9.]+)", res.stderr)
    return float(matches[-1]) if matches else 0.0


def extract_frame(video_path, timestamp, out_png):
    """Extrai um quadro único de um vídeo em um timestamp específico."""
    subprocess.run(
        [
            "ffmpeg",
            "-y",
            "-ss",
            str(timestamp),
            "-i",
            video_path,
            "-frames:v",
            "1",
            "-update",
            "1",
            out_png,
        ],
        capture_output=True,
        check=True,
    )


def measure_ssim_pair(img_a, img_b):
    """Mede o SSIM entre duas imagens estáticas para validar estabilidade inicial."""
    res = subprocess.run(
        ["ffmpeg", "-y", "-i", img_a, "-i", img_b, "-filter_complex", "ssim", "-f", "null", "-"],
        capture_output=True,
        text=True,
    )
    matches = re.findall(r"All:([0-9.]+)", res.stderr)
    return float(matches[-1]) if matches else 0.0


def main():
    """Executa o portão de 5 pontos e grava o relatório JSON e o mosaico PNG."""
    if len(sys.argv) < 5:
        print(
            "Uso: python qc_5pontos.py <video.mp4> <anexo1.png> <out_prefix> <qc_json_out> [expected_w] [expected_h]",
            file=sys.stderr,
        )
        sys.exit(2)

    video = sys.argv[1]
    anexo1 = sys.argv[2]
    prefix = sys.argv[3]
    out_json = sys.argv[4]

    if len(sys.argv) > 6:
        exp_w, exp_h = int(sys.argv[5]), int(sys.argv[6])
    else:
        exp_w, exp_h = image_dimensions(anexo1)

    os.makedirs(os.path.dirname(os.path.abspath(prefix)), exist_ok=True)
    os.makedirs(os.path.dirname(os.path.abspath(out_json)), exist_ok=True)

    info = ffprobe_info(video)
    streams = info.get("streams", [])
    v_stream = next((s for s in streams if s.get("codec_type") == "video"), None)
    a_stream = next((s for s in streams if s.get("codec_type") == "audio"), None)
    if v_stream is None:
        raise RuntimeError(f"Stream de vídeo ausente em {video}")

    dur = float(info.get("format", {}).get("duration", v_stream.get("duration", 0.0)))
    width = int(v_stream["width"])
    height = int(v_stream["height"])
    has_audio = a_stream is not None

    ssim_anchor = measure_ssim_img(video, anexo1)
    timestamps = [0.0, 0.2, 1.5, 3.5, round(dur / 2.0, 2), round(dur * 0.75, 2), round(max(0.6, dur - 0.2), 2)]
    frames = []
    for idx, ts in enumerate(timestamps):
        out_png = f"{prefix}_t{idx}.png"
        extract_frame(video, ts, out_png)
        frames.append(out_png)

    ssim_00_02 = measure_ssim_pair(frames[0], frames[1])
    sheet_path = f"{prefix}_qc_sheet.png"
    subprocess.run(
        [
            "ffmpeg",
            "-y",
            *[arg for f in frames for arg in ("-i", f)],
            "-filter_complex",
            f"hstack=inputs={len(frames)}",
            sheet_path,
        ],
        capture_output=True,
        check=True,
    )

    gate_pass = (
        width == exp_w
        and height == exp_h
        and has_audio
        and ssim_anchor >= 0.85
        and ssim_00_02 >= 0.85
    )

    report = {
        "video": video,
        "anexo1": anexo1,
        "width": width,
        "height": height,
        "expected_width": exp_w,
        "expected_height": exp_h,
        "duration_sec": dur,
        "has_audio": has_audio,
        "ssim_vs_anexo1": ssim_anchor,
        "ssim_00_vs_02": ssim_00_02,
        "timestamps": timestamps,
        "qc_sheet": sheet_path,
        "gate_pass": gate_pass,
    }
    with open(out_json, "w", encoding="utf-8") as fh:
        json.dump(report, fh, indent=2, ensure_ascii=False)
    print(json.dumps(report, indent=2, ensure_ascii=False))
    sys.exit(0 if gate_pass else 1)


if __name__ == "__main__":
    main()
