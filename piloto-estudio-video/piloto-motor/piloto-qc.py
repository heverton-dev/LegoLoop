import json, subprocess, sys, re, os

# Cluster 5 Helper v2: ffprobe, SSIM(frame0 vs anexo1), SSIM(0.0s vs 0.2s) e folha de 5 pontos (0.0s, 0.2s, 0.5s, meio, fim-0.2s).
if len(sys.argv) < 5:
    print("uso: python piloto-qc.py <video.mp4> <anexo1.png> <out_prefix> <qc_json_out> [expected_w] [expected_h]")
    sys.exit(2)

video, anexo1, prefix, out_json = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
exp_w = int(sys.argv[5]) if len(sys.argv) > 5 else 704
exp_h = int(sys.argv[6]) if len(sys.argv) > 6 else 1248

probe_raw = subprocess.check_output(
    ["ffprobe", "-v", "error", "-show_entries", "stream=codec_type,width,height,r_frame_rate,duration", "-show_entries", "format=duration", "-of", "json", video],
    text=True
)
probe = json.loads(probe_raw)
streams = probe.get("streams", [])
vstream = next((s for s in streams if s.get("codec_type") == "video"), {})
astream = next((s for s in streams if s.get("codec_type") == "audio"), None)
dur = float(probe.get("format", {}).get("duration") or vstream.get("duration") or 10.0)
w = int(vstream.get("width", 0))
h = int(vstream.get("height", 0))

def measure_ssim_img(vid_path, ref_img):
    p = subprocess.run(
        ["ffmpeg", "-i", vid_path, "-i", ref_img, "-lavfi", "[0]trim=end_frame=1,scale=256:256,format=gray[a];[1]scale=256:256,format=gray[b];[a][b]ssim", "-f", "null", "-"],
        capture_output=True, text=True
    )
    m = re.findall(r"All:([0-9.]+)", p.stderr)
    return float(m[-1]) if m else 0.0

ssim_val = measure_ssim_img(video, anexo1)

timestamps = [0.0, 0.2, 0.5, round(dur / 2.0, 2), round(max(0.6, dur - 0.2), 2)]
frame_files = []
for idx, ts in enumerate(timestamps, 1):
    fp = f"{prefix}_qc_f{idx}.png"
    subprocess.run(["ffmpeg", "-y", "-v", "error", "-ss", str(ts), "-i", video, "-frames:v", "1", fp], check=True)
    frame_files.append(fp)

p_f02 = subprocess.run(
    ["ffmpeg", "-i", frame_files[0], "-i", frame_files[1], "-lavfi", "[0]scale=256:256,format=gray[a];[1]scale=256:256,format=gray[b];[a][b]ssim", "-f", "null", "-"],
    capture_output=True, text=True
)
m02 = re.findall(r"All:([0-9.]+)", p_f02.stderr)
ssim_00_02 = float(m02[-1]) if m02 else 0.0

sheet = f"{prefix}_qc_sheet.png"
subprocess.run(
    ["ffmpeg", "-y", "-v", "error", "-i", frame_files[0], "-i", frame_files[1], "-i", frame_files[2], "-i", frame_files[3], "-i", frame_files[4], "-filter_complex", "hstack=inputs=5", sheet],
    check=True
)

has_audio = astream is not None
gate_pass = (w == exp_w and h == exp_h and has_audio and ssim_val >= 0.85 and ssim_00_02 >= 0.85)

res = {
    "video": os.path.abspath(video),
    "anexo1": os.path.abspath(anexo1),
    "width": w,
    "height": h,
    "fps": vstream.get("r_frame_rate"),
    "duration_sec": round(dur, 3),
    "has_audio": has_audio,
    "ssim_start": ssim_val,
    "ssim_00_02": ssim_00_02,
    "gate_pass": gate_pass,
    "timestamps": timestamps,
    "frames": [os.path.abspath(f) for f in frame_files],
    "sheet": os.path.abspath(sheet)
}
with open(out_json, "w", encoding="utf-8") as fh:
    json.dump(res, fh, indent=2, ensure_ascii=False)
print(json.dumps(res, ensure_ascii=False))
