import React from "react";
import {
  Audio,
  Easing,
  interpolate,
  staticFile,
  useCurrentFrame,
  useVideoConfig,
} from "remotion";
import { useAudioData, visualizeAudio } from "@remotion/media-utils";
import { loadFont as loadJakarta } from "@remotion/google-fonts/PlusJakartaSans";
import { loadFont as loadSerif } from "@remotion/google-fonts/InstrumentSerif";
import { loadFont as loadMono } from "@remotion/google-fonts/JetBrainsMono";
import { loadFont as loadSpace } from "@remotion/google-fonts/SpaceGrotesk";

const jakarta = loadJakarta("normal", {
  weights: ["300", "500", "700", "800"],
  subsets: ["latin"],
});
const serifItalic = loadSerif("italic", {
  weights: ["400"],
  subsets: ["latin"],
});
const serifNormal = loadSerif("normal", {
  weights: ["400"],
  subsets: ["latin"],
});
const mono = loadMono("normal", {
  weights: ["400", "600"],
  subsets: ["latin"],
});
const space = loadSpace("normal", {
  weights: ["500", "700"],
  subsets: ["latin"],
});

export const FONTES = {
  sans: jakarta.fontFamily,
  serifItalic: serifItalic.fontFamily,
  serif: serifNormal.fontFamily,
  mono: mono.fontFamily,
  space: space.fontFamily,
};

export const CURVA_PRO = Easing.bezier(0.22, 1, 0.36, 1);

export const RevelarLinha: React.FC<{
  delay?: number;
  duracao?: number;
  children: React.ReactNode;
}> = ({ delay = 0, duracao = 22, children }) => {
  const frame = useCurrentFrame();
  const t = interpolate(frame - delay, [0, duracao], [0, 1], {
    extrapolateLeft: "clamp",
    extrapolateRight: "clamp",
    easing: CURVA_PRO,
  });
  return (
    <div style={{ overflow: "hidden" }}>
      <div
        style={{
          transform: `translateY(${(1 - t) * 105}%)`,
          opacity: interpolate(t, [0, 0.35, 1], [0, 1, 1]),
        }}
      >
        {children}
      </div>
    </div>
  );
};

export const GraoSutil: React.FC<{ opacidade?: number; id?: string }> = ({
  opacidade = 0.025,
  id = "graoLab",
}) => (
  <svg
    width="100%"
    height="100%"
    style={{
      position: "absolute",
      inset: 0,
      opacity: opacidade,
      pointerEvents: "none",
    }}
  >
    <filter id={id}>
      <feTurbulence
        type="fractalNoise"
        baseFrequency="0.8"
        numOctaves="3"
        stitchTiles="stitch"
      />
    </filter>
    <rect width="100%" height="100%" filter={`url(#${id})`} />
  </svg>
);

export const TrilhaComFade: React.FC<{ arquivo: string }> = ({ arquivo }) => {
  const { durationInFrames } = useVideoConfig();
  return (
    <Audio
      src={staticFile(arquivo)}
      volume={(f) =>
        interpolate(
          f,
          [0, 15, Math.max(16, durationInFrames - 30), durationInFrames],
          [0, 0.85, 0.85, 0],
          { extrapolateLeft: "clamp", extrapolateRight: "clamp" }
        )
      }
    />
  );
};

export function useEspectro(arquivo: string, numberOfSamples = 32): {
  spectrum: number[];
  bass: number;
} {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();
  const audioData = useAudioData(staticFile(arquivo));

  const spectrum = audioData
    ? visualizeAudio({
        fps,
        frame,
        audioData,
        numberOfSamples,
      })
    : new Array(numberOfSamples).fill(0.05);

  const bass =
    (spectrum[0] + spectrum[1] + spectrum[2] + spectrum[3]) / 4 || 0;

  return { spectrum, bass };
}
