import json, subprocess, sys, re, os

# Cluster 5 Helper: mede ffprobe, SSIM do frame 0 vs anexo1 e extrai 3 frames (0.2s, meio, fim-0.2s) em folha + individuais.
if len(sys.argv) < 5:
    print("uso: python piloto-qc.py <video.mp4> <anexo1.png> <out_prefix> <qc_json_out>")
    sys.exit(2)

video, anexo1, prefix, out_json = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]

probe_raw = subprocess.check_output(
    ["ffprobe", "-v", "error", "-show_entries", "stream=codec_type,width,height,r_frame_rate,duration", "-show_entries", "format=duration", "-of", "json", video],
    text=True
)
probe = json.loads(probe_raw)
streams = probe.get("streams", [])
vstream = next((s for s in streams if s.get("codec_type") == "video"), {})
astream = next((s for s in streams if s.get("codec_type") == "audio"), None)
dur = float(probe.get("format", {}).get("duration") or vstream.get("duration") or 10.0)

ssim_proc = subprocess.run(
    ["ffmpeg", "-i", video, "-i", anexo1, "-lavfi", "[0]trim=end_frame=1,scale=256:256,format=gray[a];[1]scale=256:256,format=gray[b];[a][b]ssim", "-f", "null", "-"],
    capture_output=True, text=True
)
m = re.findall(r"All:([0-9.]+)", ssim_proc.stderr)
ssim_val = float(m[-1]) if m else 0.0

timestamps = [0.2, round(dur / 2.0, 2), round(max(0.5, dur - 0.2), 2)]
frame_files = []
for idx, ts in enumerate(timestamps, 1):
    fp = f"{prefix}_qc_f{idx}.png"
    subprocess.run(["ffmpeg", "-y", "-v", "error", "-ss", str(ts), "-i", video, "-frames:v", "1", fp], check=True)
    frame_files.append(fp)

sheet = f"{prefix}_qc_sheet.png"
subprocess.run(
    ["ffmpeg", "-y", "-v", "error", "-i", frame_files[0], "-i", frame_files[1], "-i", frame_files[2], "-filter_complex", "hstack=inputs=3", sheet],
    check=True
)

res = {
    "video": os.path.abspath(video),
    "anexo1": os.path.abspath(anexo1),
    "width": int(vstream.get("width", 0)),
    "height": int(vstream.get("height", 0)),
    "fps": vstream.get("r_frame_rate"),
    "duration_sec": round(dur, 3),
    "has_audio": astream is not None,
    "ssim_start": ssim_val,
    "timestamps": timestamps,
    "frames": [os.path.abspath(f) for f in frame_files],
    "sheet": os.path.abspath(sheet)
}
with open(out_json, "w", encoding="utf-8") as fh:
    json.dump(res, fh, indent=2, ensure_ascii=False)
print(json.dumps(res, ensure_ascii=False))
