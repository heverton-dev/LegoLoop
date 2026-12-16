import React from "react";
import { Composition } from "remotion";
import { StudioTerminalVideo } from "./compositions/StudioTerminalVideo";
import { StudioRachaVideo } from "./compositions/StudioRachaVideo";
import { StudioPontoVideo } from "./compositions/StudioPontoVideo";
import { RemotionShowcase } from "./compositions/RemotionShowcase";
import { RemotionMaxPower } from "./compositions/RemotionMaxPower";
import { RemotionProStudio } from "./compositions/RemotionProStudio";
import {
  Lab01EditorialMono,
  Lab02Hardware3D,
  Lab03AnalyticsVivo,
  Lab04SwissPop,
  Lab05CodeTerminal,
} from "./compositions/showcase/RemotionLabSetA";
import {
  Lab06BlueprintDAG,
  Lab07PodcastKaraoke,
  Lab08SplitCompare,
  Lab09TimelineDoc,
  Lab10WidescreenPitch,
} from "./compositions/showcase/RemotionLabSetB";
import { StudioAppsBlockIntro } from "../../../../motion-style/library/StudioAppsBlockIntro";
import { Ep009AlcatrazRemotion } from "./compositions/ep009/Ep009AlcatrazRemotion";

export const RemotionRoot: React.FC = () => {
  return (
    <>
      <Composition
        id="Ep009AlcatrazRemotion-9x16"
        component={Ep009AlcatrazRemotion}
        durationInFrames={2420}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{ mostrarLegenda: true }}
      />
      <Composition id="Lab01EditorialMono-9x16" component={Lab01EditorialMono} durationInFrames={480} fps={30} width={1080} height={1920} />
      <Composition id="Lab02Hardware3D-9x16" component={Lab02Hardware3D} durationInFrames={540} fps={30} width={1080} height={1920} />
      <Composition id="Lab03AnalyticsVivo-9x16" component={Lab03AnalyticsVivo} durationInFrames={540} fps={30} width={1080} height={1920} />
      <Composition id="Lab04SwissPop-9x16" component={Lab04SwissPop} durationInFrames={450} fps={30} width={1080} height={1920} />
      <Composition id="Lab05CodeTerminal-9x16" component={Lab05CodeTerminal} durationInFrames={600} fps={30} width={1080} height={1920} />
      <Composition id="Lab06BlueprintDAG-9x16" component={Lab06BlueprintDAG} durationInFrames={540} fps={30} width={1080} height={1920} />
      <Composition id="Lab07PodcastKaraoke-9x16" component={Lab07PodcastKaraoke} durationInFrames={480} fps={30} width={1080} height={1920} />
      <Composition id="Lab08SplitCompare-9x16" component={Lab08SplitCompare} durationInFrames={480} fps={30} width={1080} height={1920} />
      <Composition id="Lab09TimelineDoc-9x16" component={Lab09TimelineDoc} durationInFrames={600} fps={30} width={1080} height={1920} />
      <Composition id="Lab10WidescreenPitch-16x9" component={Lab10WidescreenPitch} durationInFrames={540} fps={30} width={1920} height={1080} />
      <Composition
        id="RemotionProDark-9x16"
        component={RemotionProStudio}
        durationInFrames={390}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{ theme: "dark" }}
      />
      <Composition
        id="RemotionProLight-9x16"
        component={RemotionProStudio}
        durationInFrames={390}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{ theme: "light" }}
      />
      <Composition
        id="RemotionMaxPower-9x16"
        component={RemotionMaxPower}
        durationInFrames={390}
        fps={30}
        width={1080}
        height={1920}
        defaultProps={{
          titulo: "POTENCIA MAXIMA",
          loteQtd: 12,
          crf: 14,
        }}
      />
      <Composition
        id="RemotionShowcase-9x16"
        component={RemotionShowcase}
        durationInFrames={300}
        fps={30}
        width={1080}
        height={1920}
      />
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
