package videofeature

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
)

const sampleRate48k = 48000

var errWAVInvalido = errors.New("videofeature: arquivo WAV invalido")

func writeMonoWAV16(path string, sr int, samples []float64) error {
	dataSize := uint32(len(samples) * 2)
	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], 36+dataSize)
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16)
	binary.LittleEndian.PutUint16(buf[20:22], 1)
	binary.LittleEndian.PutUint16(buf[22:24], 1)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sr))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(sr*2))
	binary.LittleEndian.PutUint16(buf[32:34], 2)
	binary.LittleEndian.PutUint16(buf[34:36], 16)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], dataSize)
	encodePCM16(buf[44:], samples)
	return os.WriteFile(path, buf, 0o644)
}

func encodePCM16(dst []byte, samples []float64) {
	for i, s := range samples {
		clamped := math.Max(-1.0, math.Min(1.0, s))
		v := int16(clamped * 32767)
		binary.LittleEndian.PutUint16(dst[i*2:(i+1)*2], uint16(v))
	}
}

func readMonoWAV16(path string) ([]float64, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 44 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, errWAVInvalido
	}
	offset := findDataChunk(raw)
	if offset < 0 || offset+8 > len(raw) {
		return nil, errWAVInvalido
	}
	sz := int(binary.LittleEndian.Uint32(raw[offset+4 : offset+8]))
	pcm := raw[offset+8:]
	if sz < len(pcm) {
		pcm = pcm[:sz]
	}
	n := len(pcm) / 2
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		v := int16(binary.LittleEndian.Uint16(pcm[i*2 : (i+1)*2]))
		out[i] = float64(v) / 32768.0
	}
	return out, nil
}

func findDataChunk(raw []byte) int {
	pos := 12
	for pos+8 <= len(raw) {
		if string(raw[pos:pos+4]) == "data" {
			return pos
		}
		chunkSz := int(binary.LittleEndian.Uint32(raw[pos+4 : pos+8]))
		pos += 8 + chunkSz
		if chunkSz%2 == 1 {
			pos++
		}
	}
	return -1
}

func buildAudioTracks(tl Timeline, clipPaths []string, narrPath, musicPath, sfxPath string) error {
	totalSamples := int(math.Round(tl.TotalSec * sampleRate48k))
	voice := make([]float64, totalSamples)
	for i, sc := range tl.Scenes {
		clip, err := readMonoWAV16(clipPaths[i])
		if err != nil {
			return err
		}
		start := int(math.Round(sc.StartSec * sampleRate48k))
		for k := 0; k < len(clip) && start+k < totalSamples; k++ {
			voice[start+k] = clip[k]
		}
	}
	if err := writeMonoWAV16(narrPath, sampleRate48k, voice); err != nil {
		return err
	}
	if err := writeMonoWAV16(musicPath, sampleRate48k, synthPadBed(totalSamples, tl.TotalSec)); err != nil {
		return err
	}
	return writeMonoWAV16(sfxPath, sampleRate48k, synthCueSFX(totalSamples, tl.Scenes))
}

func synthPadBed(n int, totalSec float64) []float64 {
	freqs := [3]float64{220.0, 277.18, 329.63}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i) / sampleRate48k
		pad := (math.Sin(2*math.Pi*freqs[0]*t) + 0.7*math.Sin(2*math.Pi*freqs[1]*t) + 0.5*math.Sin(2*math.Pi*freqs[2]*t)) / 2.2
		env := 1.0
		if t < 0.5 {
			env = t / 0.5
		} else if t > totalSec-1.2 {
			env = math.Max(0, (totalSec-t)/1.2)
		}
		out[i] = pad * env * 0.28
	}
	return out
}

func synthCueSFX(n int, scenes []TimelineScene) []float64 {
	out := make([]float64, n)
	for _, sc := range scenes {
		addPopSample(out, sc.StartSec+0.08, 0.30)
	}
	return out
}

func addPopSample(buf []float64, startSec, amp float64) {
	s0 := int(startSec * sampleRate48k)
	ln := int(0.09 * sampleRate48k)
	phase := 0.0
	for k := 0; k < ln; k++ {
		idx := s0 + k
		if idx >= 0 && idx < len(buf) {
			u := float64(k) / float64(ln)
			freq := 580.0 * math.Pow(190.0/580.0, u)
			phase += 2 * math.Pi * freq / sampleRate48k
			buf[idx] += math.Sin(phase) * math.Exp(-u*6.0) * amp
		}
	}
}
