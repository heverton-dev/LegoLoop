import React from "react";
import { AbsoluteFill, Easing, interpolate, spring, useCurrentFrame, useVideoConfig } from "remotion";

export interface SceneMotionWrapProps {
  children: React.ReactNode;
  durationInFrames: number;
  enterFrom?: "right" | "bottom" | "zoom";
}

/** Envelope de transição cinética de entrada (spring) e saída suave para cenas Remotion */
export const SceneMotionWrap: React.FC<SceneMotionWrapProps> = ({
  children,
  durationInFrames,
  enterFrom = "right",
}) => {
  const frame = useCurrentFrame();
  const { fps } = useVideoConfig();

  const enter = spring({
    frame,
    fps,
    config: { damping: 18, stiffness: 210, mass: 0.7 },
  });

  const exitProgress = interpolate(
    frame,
    [durationInFrames - 10, durationInFrames],
    [0, 1],
    { extrapolateLeft: "clamp", extrapolateRight: "clamp", easing: Easing.in(Easing.cubic) }
  );

  let tx = 0;
  let ty = 0;
  let sc = 1;
  if (enterFrom === "right") {
    tx = interpolate(enter, [0, 1], [100, 0]) - exitProgress * 85;
  } else if (enterFrom === "bottom") {
    ty = interpolate(enter, [0, 1], [75, 0]) - exitProgress * 55;
  } else {
    sc = interpolate(enter, [0, 1], [1.06, 1]) * (1 - exitProgress * 0.04);
  }

  const opacity =
    interpolate(frame, [0, 7], [0, 1], { extrapolateRight: "clamp" }) * (1 - exitProgress);

  return (
    <AbsoluteFill
      style={{
        opacity,
        transform: `translate3d(${tx}px, ${ty}px, 0) scale(${sc})`,
      }}
    >
      {children}
    </AbsoluteFill>
  );
};
