package motion

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	// TargetSampleRate define a taxa de amostragem canônica de 48000 Hz.
	TargetSampleRate = 48000
	// TargetBitsPerSample define a profundidade canônica PCM 16-bit.
	TargetBitsPerSample = 16
	// TargetChannels define áudio mono PCM para stems determinísticos.
	TargetChannels = 1
	wavHeaderSize  = 44
)

// WritePCM16WAV grava amostras PCM 16-bit com cabeçalho RIFF/WAVE válido.
func WritePCM16WAV(path string, sampleRate int, samples []int16) error {
	if sampleRate <= 0 {
		return ErrInvalidAudioSpec
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("motion: erro criando pasta de áudio: %w", err)
	}
	dataSize := uint32(len(samples) * 2)
	out := make([]byte, wavHeaderSize+int(dataSize))
	writeWAVHeader(out[:wavHeaderSize], uint32(sampleRate), dataSize)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(out[wavHeaderSize+i*2:], uint16(s))
	}
	return os.WriteFile(path, out, 0o644)
}

func writeWAVHeader(hdr []byte, sampleRate, dataSize uint32) {
	byteRate := sampleRate * TargetChannels * (TargetBitsPerSample / 8)
	blockAlign := uint16(TargetChannels * (TargetBitsPerSample / 8))
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], 36+dataSize)
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1)
	binary.LittleEndian.PutUint16(hdr[22:24], TargetChannels)
	binary.LittleEndian.PutUint32(hdr[24:28], sampleRate)
	binary.LittleEndian.PutUint32(hdr[28:32], byteRate)
	binary.LittleEndian.PutUint16(hdr[32:34], blockAlign)
	binary.LittleEndian.PutUint16(hdr[34:36], TargetBitsPerSample)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], dataSize)
}

// SynthesizeToneWAV sintetiza uma onda senoidal em 48000Hz PCM 16-bit.
func SynthesizeToneWAV(path string, freqHz, durationSec, amplitude float64) error {
	if durationSec <= 0 {
		durationSec = 0.5
	}
	total := int(math.Round(durationSec * TargetSampleRate))
	samples := make([]int16, total)
	for i := 0; i < total; i++ {
		t := float64(i) / float64(TargetSampleRate)
		env := envelopeGain(i, total)
		val := amplitude * env * math.Sin(2*math.Pi*freqHz*t)
		samples[i] = int16(val * 32767)
	}
	return WritePCM16WAV(path, TargetSampleRate, samples)
}

func envelopeGain(idx, total int) float64 {
	fade := TargetSampleRate / 50
	if fade > total/4 {
		fade = total / 4
	}
	if fade <= 0 {
		return 1.0
	}
	if idx < fade {
		return float64(idx) / float64(fade)
	}
	if idx > total-fade {
		return float64(total-idx) / float64(fade)
	}
	return 1.0
}

// GenerateAudioStems cria os stems separados de música e SFX em WAV 48000Hz.
func GenerateAudioStems(outDir string, durationSec float64, scenes []Scene) (string, string, string, error) {
	stemsDir := filepath.Join(outDir, "audio")
	musicPath := filepath.Join(stemsDir, "music.wav")
	sfxPath := filepath.Join(stemsDir, "sfx.wav")
	if durationSec < 0.8 {
		durationSec = 0.8
	}
	if err := writeMusicStem(musicPath, durationSec); err != nil {
		return "", "", "", err
	}
	if err := writeSFXStem(sfxPath, durationSec, scenes); err != nil {
		return "", "", "", err
	}
	if err := ValidateAudioSpec(musicPath); err != nil {
		return "", "", "", err
	}
	if err := ValidateAudioSpec(sfxPath); err != nil {
		return "", "", "", err
	}
	return musicPath, sfxPath, stemsDir, nil
}

func writeMusicStem(path string, durationSec float64) error {
	total := int(math.Round(durationSec * TargetSampleRate))
	samples := make([]int16, total)
	for i := 0; i < total; i++ {
		t := float64(i) / float64(TargetSampleRate)
		env := envelopeGain(i, total)
		chord := 0.5*math.Sin(2*math.Pi*220*t) + 0.3*math.Sin(2*math.Pi*277.18*t) + 0.2*math.Sin(2*math.Pi*329.63*t)
		samples[i] = int16(0.25 * env * chord * 32767)
	}
	return WritePCM16WAV(path, TargetSampleRate, samples)
}

func writeSFXStem(path string, durationSec float64, scenes []Scene) error {
	total := int(math.Round(durationSec * TargetSampleRate))
	samples := make([]int16, total)
	cueLen := TargetSampleRate / 10
	for _, sc := range scenes {
		start := int(math.Round(sc.StartSec * TargetSampleRate))
		for j := 0; j < cueLen && start+j < total; j++ {
			t := float64(j) / float64(TargetSampleRate)
			decay := 1.0 - float64(j)/float64(cueLen)
			freq := 520.0 + 420.0*decay
			samples[start+j] = int16(0.35 * decay * math.Sin(2*math.Pi*freq*t) * 32767)
		}
	}
	return WritePCM16WAV(path, TargetSampleRate, samples)
}

// ValidateAudioSpec valida cabeçalho RIFF/WAVE, PCM 16-bit e taxa exata de 48000Hz.
func ValidateAudioSpec(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) < wavHeaderSize {
		return ErrInvalidAudioSpec
	}
	if string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" || string(raw[12:16]) != "fmt " {
		return ErrInvalidAudioSpec
	}
	audioFormat := binary.LittleEndian.Uint16(raw[20:22])
	sampleRate := binary.LittleEndian.Uint32(raw[24:28])
	bitsPerSample := binary.LittleEndian.Uint16(raw[34:36])
	if audioFormat != 1 || sampleRate != TargetSampleRate || bitsPerSample != TargetBitsPerSample {
		return ErrInvalidAudioSpec
	}
	if string(raw[36:40]) != "data" {
		return ErrInvalidAudioSpec
	}
	dataSize := binary.LittleEndian.Uint32(raw[40:44])
	if uint32(len(raw)-wavHeaderSize) < dataSize {
		return ErrInvalidAudioSpec
	}
	return nil
}
