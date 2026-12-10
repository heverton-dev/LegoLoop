import json
import os
import re
import subprocess
import sys

# Cluster 6 (Montagem v3 - Cadeia Continua):
# Concatena segmentos em pontos exatos [clip, start, end] sem xfade visual,
# preservando a emenda frame-a-frame (exit_frame(N) == frame_0(N+1)) e normalizando audio EBU R128.
def video_info(f):
    o = subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration:stream=r_frame_rate,width,height", "-of", "json", f],
        capture_output=True, text=True, check=True
    ).stdout
    d = json.loads(o)
    vs = next(s for s in d["streams"] if "r_frame_rate" in s)
    a, b = vs["r_frame_rate"].split("/")
    return float(d["format"]["duration"]), float(a) / float(b), int(vs["width"]), int(vs["height"])


def has_audio(f):
    o = subprocess.run(
        ["ffprobe", "-v", "error", "-select_streams", "a", "-show_entries", "stream=codec_type", "-of", "csv=p=0", f],
        capture_output=True, text=True
    ).stdout.strip()
    return bool(o)


def loudness(f):
    if not has_audio(f):
        return None
    e = subprocess.run(
        ["ffmpeg", "-v", "info", "-i", f, "-vn", "-af", "ebur128", "-f", "null", "-"],
        capture_output=True, text=True
    ).stderr
    m = re.findall(r"I:\s+(-?[0-9.]+) LUFS", e)
    return float(m[-1]) if m else None


def main():
    if len(sys.argv) != 4:
        print("uso: python piloto-montar-v3.py <segments_spec.json> <out.mp4> <master_ir_out.json>")
        sys.exit(2)

    spec_path, out_mp4, master_json = sys.argv[1], sys.argv[2], sys.argv[3]
    specs = json.load(open(spec_path, encoding="utf-8"))
    os.makedirs(os.path.dirname(os.path.abspath(out_mp4)), exist_ok=True)

    clips = [s["clip"] for s in specs]
    _, _, target_w, target_h = video_info(clips[0])

    lv = [loudness(f) for f in clips]
    ok_lv = sorted(x for x in lv if x is not None and x > -70)
    target_lufs = ok_lv[len(ok_lv) // 2] if ok_lv else -23.0

    fc = []
    v_labels = []
    a_labels = []
    meta_segments = []

    for i, s in enumerate(specs):
        a = float(s["start"])
        b = float(s["end"])
        seg_dur = round(b - a, 4)
        fc.append(
            f"[{i}:v]trim=start={a:.4f}:end={b:.4f},setpts=PTS-STARTPTS,"
            f"fps=24,scale={target_w}:{target_h}:force_original_aspect_ratio=decrease,"
            f"pad={target_w}:{target_h}:(ow-iw)/2:(oh-ih)/2,format=yuv420p[v{i}]"
        )
        v_labels.append(f"[v{i}]")

        if has_audio(s["clip"]):
            g = 0.0 if lv[i] is None or lv[i] <= -70 else max(-6.0, min(6.0, target_lufs - lv[i]))
            mf = 0.03
            fc.append(
                f"[{i}:a]atrim=start={a:.4f}:end={b:.4f},asetpts=PTS-STARTPTS,"
                f"aresample=48000,aformat=channel_layouts=stereo,volume={g:.2f}dB,"
                f"afade=t=in:d={mf:.3f},afade=t=out:st={max(0.0, seg_dur - mf):.3f}:d={mf:.3f}[a{i}]"
            )
            a_labels.append(f"[a{i}]")
        meta_segments.append({"clip": os.path.basename(s["clip"]), "trim_start": a, "trim_end": b, "duration": seg_dur})

    n = len(specs)
    fc.append("".join(v_labels) + f"concat=n={n}:v=1:a=0[vout]")
    fc.append("".join(a_labels) + f"concat=n={len(a_labels)}:v=0:a=1[aout]")

    ins = sum([["-i", c] for c in clips], [])
    cmd = [
        "ffmpeg", "-y", "-v", "error", *ins,
        "-filter_complex", ";".join(fc),
        "-map", "[vout]", "-map", "[aout]",
        "-c:v", "libx264", "-preset", "medium", "-crf", "18", "-pix_fmt", "yuv420p",
        "-c:a", "aac", "-b:a", "192k", "-ar", "48000",
        "-movflags", "+faststart", out_mp4
    ]
    subprocess.run(cmd, check=True)

    probe = json.loads(subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration,size:stream=codec_type,duration", "-of", "json", out_mp4],
        capture_output=True, text=True, check=True
    ).stdout)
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
        "status": "APPROVED" if sync_delta < 0.1 else "REJECTED"
    }
    with open(master_json, "w", encoding="utf-8") as fh:
        json.dump(master, fh, indent=2, ensure_ascii=False)
    print(json.dumps(master, ensure_ascii=False))


if __name__ == "__main__":
    main()
