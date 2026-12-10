import json, os, re, statistics, subprocess, sys

# Cluster 6 (Montagem v2): corta arranque/fim lentos pela mediana relativa do YAVG (AC-VID-005), xfade 0.1s, EBU R128 + afade 0.6s + amix.
if len(sys.argv) < 4:
    print("uso: python piloto-montar-v2.py <out.mp4> <master_ir_out.json> <cena1.mp4> <cena2.mp4> ...")
    sys.exit(2)

out_mp4 = sys.argv[1]
master_json = sys.argv[2]
clips = sys.argv[3:]
F = 0.1
L = 0.6

def mov_series(f):
    o = subprocess.run(
        ["ffmpeg", "-v", "error", "-i", f, "-vf",
         "scale=320:-1,format=gray,tblend=all_mode=difference,signalstats,metadata=print:key=lavfi.signalstats.YAVG:file=-",
         "-f", "null", "-"],
        capture_output=True, text=True
    ).stdout
    return [float(x) for x in re.findall(r"YAVG=([0-9.]+)", o)]

def video_info(f):
    o = subprocess.run(
        ["ffprobe", "-v", "error", "-show_entries", "format=duration:stream=r_frame_rate,width,height", "-of", "json", f],
        capture_output=True, text=True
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

seg, dur, meta = [], [], []
_, _, target_w, target_h = video_info(clips[0])

for k, f in enumerate(clips):
    d, fps, w, h_px = video_info(f)
    m = mov_series(f)
    start_cut = 0.0
    end_cut = 0.0
    if k > 0 and len(m) > int(3 * fps):
        ref_start = m[int(1 * fps):int(3 * fps)]
        med_start = statistics.median(ref_start) if ref_start else 1.0
        lim_start = 0.70 * med_start
        idx = 0
        while idx < len(m) and m[idx] < lim_start and idx / fps < 1.5:
            idx += 1
        start_cut = idx / fps
    if k < len(clips) - 1 and len(m) > int(3 * fps):
        ref_end = m[-int(3 * fps):]
        med_end = statistics.median(ref_end) if ref_end else 1.0
        lim_end = 0.50 * med_end
        idx = 0
        while idx < len(m) and m[-1 - idx] < lim_end and idx / fps < 1.2:
            idx += 1
        end_cut = idx / fps
    seg.append((start_cut, d - end_cut))
    dur.append(d)
    meta.append({"clip": os.path.basename(f), "trim_start": round(start_cut, 3), "trim_end": round(d - end_cut, 3)})

lv = [loudness(f) for f in clips]
ok_lv = sorted(x for x in lv if x is not None and x > -70)
target_lufs = ok_lv[len(ok_lv) // 2] if ok_lv else -23.0

fc, starts, off = [], [], 0.0
for i, (a, b) in enumerate(seg):
    fc.append(f"[{i}:v]trim=start={a:.3f}:end={b:.3f},setpts=PTS-STARTPTS,fps=24,scale={target_w}:{target_h}:force_original_aspect_ratio=decrease,pad={target_w}:{target_h}:(ow-iw)/2:(oh-ih)/2,format=yuv420p[v{i}]")
    starts.append(off)
    off += (b - a) - F

vl = "v0"
for i in range(1, len(seg)):
    fc.append(f"[{vl}][v{i}]xfade=transition=fade:duration={F}:offset={starts[i]:.3f}[vx{i}]")
    vl = f"vx{i}"

mix = []
for i, (a, b) in enumerate(seg):
    if not has_audio(clips[i]):
        continue
    a2 = max(0.0, a - L / 2) if i > 0 else 0.0
    b2 = min(dur[i], b + L / 2) if i < len(seg) - 1 else b
    g = 0.0 if lv[i] is None or lv[i] <= -70 else max(-6.0, min(6.0, target_lufs - lv[i]))
    pos = max(0.0, starts[i] - (a - a2))
    fl = [
        f"atrim=start={a2:.3f}:end={b2:.3f}",
        "asetpts=PTS-STARTPTS",
        "aresample=48000",
        "aformat=channel_layouts=stereo",
        f"volume={g:.2f}dB",
    ]
    if i > 0:
        fl.append(f"afade=t=in:d={min(L, b2 - a2):.3f}:curve=qsin")
    if i < len(seg) - 1:
        fl.append(f"afade=t=out:st={max(0.0, b2 - a2 - L):.3f}:d={L:.3f}:curve=qsin")
    fl.append(f"adelay={int(pos * 1000)}:all=1")
    fc.append(f"[{i}:a]" + ",".join(fl) + f"[a{i}]")
    mix.append(f"[a{i}]")

total = starts[-1] + (seg[-1][1] - seg[-1][0])
ins = sum([["-i", c] for c in clips], [])

if mix:
    fc.append("".join(mix) + f"amix=inputs={len(mix)}:normalize=0:duration=longest,atrim=end={total:.3f}[aout]")
    cmd = [
        "ffmpeg", "-v", "error", "-y", *ins, "-filter_complex", ";".join(fc),
        "-map", f"[{vl}]", "-map", "[aout]",
        "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "16", "-movflags", "+faststart",
        "-c:a", "aac", "-b:a", "192k", out_mp4
    ]
else:
    cmd = [
        "ffmpeg", "-v", "error", "-y", *ins, "-filter_complex", ";".join(fc),
        "-map", f"[{vl}]",
        "-c:v", "libx264", "-pix_fmt", "yuv420p", "-crf", "16", "-movflags", "+faststart", out_mp4
    ]

subprocess.run(cmd, check=True)

probe_final = json.loads(subprocess.check_output(
    ["ffprobe", "-v", "error", "-show_entries", "stream=codec_type,width,height,duration", "-show_entries", "format=duration,size", "-of", "json", out_mp4],
    text=True
))
vdur = float(next((s["duration"] for s in probe_final["streams"] if s["codec_type"] == "video"), total))
adur = float(next((s["duration"] for s in probe_final["streams"] if s["codec_type"] == "audio"), 0.0))
report = {
    "output_file": os.path.abspath(out_mp4),
    "scene_count": len(clips),
    "target_lufs": round(target_lufs, 2),
    "segments": meta,
    "video_duration": round(vdur, 3),
    "audio_duration": round(adur, 3),
    "sync_delta_sec": round(abs(vdur - adur), 3),
    "size_bytes": int(probe_final["format"]["size"]),
    "status": "APPROVED" if abs(vdur - adur) < 0.1 else "REJECTED"
}
with open(master_json, "w", encoding="utf-8") as fh:
    json.dump(report, fh, indent=2, ensure_ascii=False)
print(json.dumps(report, ensure_ascii=False))
