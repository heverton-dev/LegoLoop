import React from "react";
import { Composition } from "remotion";
import { StudioTerminalVideo } from "./compositions/StudioTerminalVideo";
import { StudioRachaVideo } from "./compositions/StudioRachaVideo";
import { StudioPontoVideo } from "./compositions/StudioPontoVideo";
import { StudioAppsBlockIntro } from "../../../../motion-style/library/StudioAppsBlockIntro";

export const RemotionRoot: React.FC = () => {
  return (
    <>
      <Composition
        id="StudioAppsBlockIntro"
        component={StudioAppsBlockIntro}
        durationInFrames={54}
        fps={30}
        width={1920}
        height={1080}
      />
      <Composition
        id="StudioTerminal-16x9"
        component={StudioTerminalVideo}
        durationInFrames={2615}
        fps={30}
        width={1920}
        height={1080}
        defaultProps={{ vertical: false }}
      />
      <Composition
        id="StudioTerminal-9x16"
        component={StudioTerminalVideo}
        durationInFrames={1770}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{ vertical: true }}
      />
      <Composition
        id="StudioPonto-16x9"
        component={StudioPontoVideo}
        durationInFrames={2605}
        fps={30}
        width={1920}
        height={1080}
        defaultProps={{ audio: true }}
      />
      <Composition
        id="StudioRacha-16x9"
        component={StudioRachaVideo}
        durationInFrames={2440}
        fps={30}
        width={1920}
        height={1080}
        defaultProps={{ vertical: false }}
      />
      <Composition
        id="StudioRacha-9x16"
        component={StudioRachaVideo}
        durationInFrames={2440}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{ vertical: true }}
      />
    </>
  );
};
