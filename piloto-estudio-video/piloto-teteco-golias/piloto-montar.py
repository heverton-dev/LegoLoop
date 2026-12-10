import sys, subprocess, re

# Montagem v3 (piloto): corta arranque/fim quase parados, xfade 0.1s, normalizacao EBU R128 + afade 0.6s + amix.
out, clips = sys.argv[1], sys.argv[2:]
F, LIM, MAXC, L = 0.1, 1.0, 1.2, 0.6

def mov(f):
    o = subprocess.run(
        ['ffmpeg', '-v', 'error', '-i', f, '-vf',
         'scale=320:-1,format=gray,tblend=all_mode=difference,signalstats,metadata=print:key=lavfi.signalstats.YAVG:file=-',
         '-f', 'null', '-'],
        capture_output=True, text=True
    ).stdout
    return [float(x) for x in re.findall(r'YAVG=([0-9.]+)', o)]

def info(f):
    o = subprocess.run(
        ['ffprobe', '-v', 'error', '-show_entries', 'format=duration:stream=r_frame_rate', '-of', 'csv=p=0', f],
        capture_output=True, text=True
    ).stdout.split()
    a, b = o[0].strip(',').split('/')
    return float(o[-1]), float(a) / float(b)

def has_audio(f):
    o = subprocess.run(
        ['ffprobe', '-v', 'error', '-select_streams', 'a', '-show_entries', 'stream=codec_type', '-of', 'csv=p=0', f],
        capture_output=True, text=True
    ).stdout.strip()
    return bool(o)

def loud(f):
    if not has_audio(f):
        return None
    e = subprocess.run(
        ['ffmpeg', '-v', 'info', '-i', f, '-vn', '-af', 'ebur128', '-f', 'null', '-'],
        capture_output=True, text=True
    ).stderr
    m = re.findall(r'I:\s+(-?[0-9.]+) LUFS', e)
    return float(m[-1]) if m else None

seg, dur = [], []
for k, f in enumerate(clips):
    d, fps = info(f)
    m = mov(f)
    h = t = 0
    if k > 0:
        while h < len(m) and m[h] < LIM and h / fps < MAXC:
            h += 1
    if k < len(clips) - 1:
        while t < len(m) and m[-1 - t] < LIM and t / fps < MAXC:
            t += 1
    seg.append((h / fps, d - t / fps))
    dur.append(d)

lv = [loud(f) for f in clips]
ok = sorted(x for x in lv if x is not None and x > -70)
target = ok[len(ok) // 2] if ok else -23.0

fc, starts, off = [], [], 0.0
for i, (a, b) in enumerate(seg):
    fc.append(f'[{i}:v]trim=start={a:.3f}:end={b:.3f},setpts=PTS-STARTPTS,fps=24,format=yuv420p[v{i}]')
    starts.append(off)
    off += b - a - F

vl = 'v0'
for i in range(1, len(seg)):
    fc.append(f'[{vl}][v{i}]xfade=transition=fade:duration={F}:offset={starts[i]:.3f}[vx{i}]')
    vl = f'vx{i}'

mix = []
for i, (a, b) in enumerate(seg):
    if not has_audio(clips[i]):
        continue
    a2 = max(0.0, a - L / 2) if i > 0 else 0.0
    b2 = min(dur[i], b + L / 2) if i < len(seg) - 1 else b
    g = 0.0 if lv[i] is None or lv[i] <= -70 else max(-6.0, min(6.0, target - lv[i]))
    pos = max(0.0, starts[i] - (a - a2))
    fl = [
        f'atrim=start={a2:.3f}:end={b2:.3f}',
        'asetpts=PTS-STARTPTS',
        'aresample=48000',
        'aformat=channel_layouts=stereo',
        f'volume={g:.2f}dB'
    ]
    if i > 0:
        fl.append(f'afade=t=in:d={min(L, b2 - a2):.3f}:curve=qsin')
    if i < len(seg) - 1:
        fl.append(f'afade=t=out:st={max(0.0, b2 - a2 - L):.3f}:d={L:.3f}:curve=qsin')
    fl.append(f'adelay={int(pos * 1000)}:all=1')
    fc.append(f'[{i}:a]' + ','.join(fl) + f'[a{i}]')
    mix.append(f'[a{i}]')

total = starts[-1] + seg[-1][1] - seg[-1][0]
ins = sum([['-i', c] for c in clips], [])

if mix:
    fc.append(''.join(mix) + f'amix=inputs={len(mix)}:normalize=0:duration=longest,atrim=end={total:.3f}[aout]')
    cmd = [
        'ffmpeg', '-v', 'error', '-y', *ins, '-filter_complex', ';'.join(fc),
        '-map', f'[{vl}]', '-map', '[aout]',
        '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-crf', '16', '-movflags', '+faststart',
        '-c:a', 'aac', '-b:a', '192k', out
    ]
else:
    cmd = [
        'ffmpeg', '-v', 'error', '-y', *ins, '-filter_complex', ';'.join(fc),
        '-map', f'[{vl}]',
        '-c:v', 'libx264', '-pix_fmt', 'yuv420p', '-crf', '16', '-movflags', '+faststart', out
    ]

subprocess.run(cmd, check=True)
print('feito:', out, 'cenas:', len(clips), 'duracao:', round(total, 2), 's')
