"""Montador de cadeia contínua sem xfade visual e com normalização EBU R128."""

import json
import os
import re
import subprocess
import sys


def video_info(path):
    """Lê duração, fps, largura e altura do primeiro stream de vídeo via ffprobe."""
    out = subprocess.run(
        [
            "ffprobe",
            "-v",
            "error",
            "-show_entries",
            "format=duration:stream=r_frame_rate,width,height",
            "-of",
            "json",
            path,
        ],
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    data = json.loads(out)
    vs = next(s for s in data["streams"] if "r_frame_rate" in s)
    num, den = vs["r_frame_rate"].split("/")
    return float(data["format"]["duration"]), float(num) / float(den), int(vs["width"]), int(vs["height"])


def has_audio(path):
    """Verifica se o arquivo possui pelo menos um stream de áudio."""
    out = subprocess.run(
        [
            "ffprobe",
            "-v",
            "error",
            "-select_streams",
            "a",
            "-show_entries",
            "stream=codec_type",
            "-of",
            "csv=p=0",
            path,
        ],
        capture_output=True,
        text=True,
    ).stdout.strip()
    return bool(out)


def loudness(path):
    """Calcula a sonoridade integrada (LUFS) via filtro ebur128 do ffmpeg."""
    if not has_audio(path):
        return None
    stderr = subprocess.run(
        ["ffmpeg", "-v", "info", "-i", path, "-vn", "-af", "ebur128", "-f", "null", "-"],
        capture_output=True,
        text=True,
    ).stderr
    matches = re.findall(r"I:\s+(-?[0-9.]+) LUFS", stderr)
    return float(matches[-1]) if matches else None


def main():
    """Concatena segmentos encadeados e gera o relatório JSON do master."""
    if len(sys.argv) != 4:
        print(
            "Uso: python montar_cadeia.py <segments_spec.json> <out.mp4> <master_ir_out.json>",
            file=sys.stderr,
        )
        sys.exit(2)

    spec_path, out_mp4, master_json = sys.argv[1], sys.argv[2], sys.argv[3]
    with open(spec_path, encoding="utf-8-sig") as fh:
        specs = json.load(fh)
    if not specs:
        raise RuntimeError("Lista de segmentos vazia")

    os.makedirs(os.path.dirname(os.path.abspath(out_mp4)), exist_ok=True)
    os.makedirs(os.path.dirname(os.path.abspath(master_json)), exist_ok=True)

    clips = [s["clip"] for s in specs]
    _, _, target_w, target_h = video_info(clips[0])

    lufs_list = [loudness(f) for f in clips]
    valid_lufs = sorted(x for x in lufs_list if x is not None and x > -70)
    target_lufs = valid_lufs[len(valid_lufs) // 2] if valid_lufs else -23.0

    fc = []
    v_labels = []
    a_labels = []
    meta_segments = []

    for i, seg in enumerate(specs):
        start = float(seg["start"])
        end = float(seg["end"])
        seg_dur = round(end - start, 4)
        fc.append(
            f"[{i}:v]trim=start={start:.4f}:end={end:.4f},setpts=PTS-STARTPTS,"
            f"fps=24,scale={target_w}:{target_h}:force_original_aspect_ratio=decrease,"
            f"pad={target_w}:{target_h}:(ow-iw)/2:(oh-ih)/2,format=yuv420p[v{i}]"
        )
        v_labels.append(f"[v{i}]")

        if has_audio(seg["clip"]):
            gain = (
                0.0
                if lufs_list[i] is None or lufs_list[i] <= -70
                else max(-6.0, min(6.0, target_lufs - lufs_list[i]))
            )
            mf = 0.03
            fc.append(
                f"[{i}:a]atrim=start={start:.4f}:end={end:.4f},asetpts=PTS-STARTPTS,"
                f"aresample=48000,aformat=channel_layouts=stereo,volume={gain:.2f}dB,"
                f"afade=t=in:d={mf:.3f},afade=t=out:st={max(0.0, seg_dur - mf):.3f}:d={mf:.3f}[a{i}]"
            )
        else:
            fc.append(f"anullsrc=r=48000:cl=stereo,atrim=duration={seg_dur:.4f}[a{i}]")
        a_labels.append(f"[a{i}]")
        meta_segments.append(
            {
                "clip": os.path.basename(seg["clip"]),
                "trim_start": start,
                "trim_end": end,
                "duration": seg_dur,
            }
        )

    n = len(specs)
    fc.append("".join(v_labels) + f"concat=n={n}:v=1:a=0[vout]")
    fc.append("".join(a_labels) + f"concat=n={n}:v=0:a=1[aout]")

    inputs = [arg for c in clips for arg in ("-i", c)]
    cmd = [
        "ffmpeg",
        "-y",
        "-v",
        "error",
        *inputs,
        "-filter_complex",
        ";".join(fc),
        "-map",
        "[vout]",
        "-map",
        "[aout]",
        "-c:v",
        "libx264",
        "-preset",
        "medium",
        "-crf",
        "18",
        "-pix_fmt",
        "yuv420p",
        "-c:a",
        "aac",
        "-b:a",
        "192k",
        "-ar",
        "48000",
        "-movflags",
        "+faststart",
        out_mp4,
    ]
    subprocess.run(cmd, check=True)

    probe = json.loads(
        subprocess.run(
            [
                "ffprobe",
                "-v",
                "error",
                "-show_entries",
                "format=duration,size:stream=codec_type,duration",
                "-of",
                "json",
                out_mp4,
            ],
            capture_output=True,
            text=True,
            check=True,
        ).stdout
    )
    v_dur = float(next(s["duration"] for s in probe["streams"] if s["codec_type"] == "video"))
    a_dur = float(next(s["duration"] for s in probe["streams"] if s["codec_type"] == "audio"))
    sync_delta = round(abs(v_dur - a_dur), 4)

    master = {
        "output_file": os.path.abspath(out_mp4),
        "mode": "cadeia_continua_sem_xfade",
        "scene_count": n,
        "target_lufs": round(target_lufs, 2),
        "segments": meta_segments,
        "video_duration": round(v_dur, 3),
        "audio_duration": round(a_dur, 3),
        "sync_delta_sec": sync_delta,
        "size_bytes": int(probe["format"]["size"]),
        "status": "APPROVED" if sync_delta < 0.1 else "REJECTED",
    }
    with open(master_json, "w", encoding="utf-8") as fh:
        json.dump(master, fh, indent=2, ensure_ascii=False)
    print(json.dumps(master, ensure_ascii=False))
    sys.exit(0 if sync_delta < 0.1 else 1)


if __name__ == "__main__":
    main()
