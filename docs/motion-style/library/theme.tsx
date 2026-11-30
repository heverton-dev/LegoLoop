import React from "react";

export interface BrandTheme {
  brandName: string;
  handle: string;
  tagline: string;
  badge: string;
  bg: string;
  panel: string;
  text: string;
  muted: string;
  accent: string;
  accent2: string;
  statusOk: string;
  font: string;
  logoPath?: string;
}

export const Highlight: React.FC<{brand: BrandTheme; children: React.ReactNode}> = ({brand, children}) => (
  <span
    style={{
      background: `linear-gradient(90deg, ${brand.accent}, ${brand.accent2})`,
      WebkitBackgroundClip: "text",
      WebkitTextFillColor: "transparent",
      filter: `drop-shadow(0 0 20px ${brand.accent}88)`,
    }}
  >
    {children}
  </span>
);
