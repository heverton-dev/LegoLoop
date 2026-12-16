// Autor: Heverton Eduardo Peres | Licenca: MIT
export interface VoiceSegment { segment_id: number; emotion: string; speed: number; pause_after_ms: number; start: number; end: number; }
export interface WordItem { word: string; start: number; end: number; segment_id: number; emotion: string; }
export const VOICE_SEGMENTS: VoiceSegment[] = [
  {
    "segment_id": 0,
    "emotion": "gancho",
    "speed": 1.05,
    "pause_after_ms": 300,
    "start": 0.0,
    "end": 6.825
  },
  {
    "segment_id": 1,
    "emotion": "narrativo",
    "speed": 1.04,
    "pause_after_ms": 250,
    "start": 6.825,
    "end": 14.65
  },
  {
    "segment_id": 2,
    "emotion": "suspense",
    "speed": 0.94,
    "pause_after_ms": 550,
    "start": 14.65,
    "end": 21.075
  },
  {
    "segment_id": 3,
    "emotion": "urgencia",
    "speed": 1.18,
    "pause_after_ms": 400,
    "start": 21.075,
    "end": 27.825
  },
  {
    "segment_id": 4,
    "emotion": "suspense",
    "speed": 0.94,
    "pause_after_ms": 550,
    "start": 27.825,
    "end": 35.475
  },
  {
    "segment_id": 5,
    "emotion": "urgencia",
    "speed": 1.18,
    "pause_after_ms": 400,
    "start": 35.475,
    "end": 42.275
  },
  {
    "segment_id": 6,
    "emotion": "climax",
    "speed": 1.14,
    "pause_after_ms": 500,
    "start": 42.275,
    "end": 49.025
  },
  {
    "segment_id": 7,
    "emotion": "urgencia",
    "speed": 1.18,
    "pause_after_ms": 400,
    "start": 49.025,
    "end": 54.675
  },
  {
    "segment_id": 8,
    "emotion": "climax",
    "speed": 1.14,
    "pause_after_ms": 500,
    "start": 54.675,
    "end": 60.625
  },
  {
    "segment_id": 9,
    "emotion": "introspectivo",
    "speed": 0.92,
    "pause_after_ms": 600,
    "start": 60.625,
    "end": 68.925
  },
  {
    "segment_id": 10,
    "emotion": "desfecho",
    "speed": 0.98,
    "pause_after_ms": 0,
    "start": 68.925,
    "end": 76.85
  }
];
export const WORDS: WordItem[] = [
  {
    "word": "Imagine",
    "start": 0.2,
    "end": 0.53,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "passar",
    "start": 0.53,
    "end": 0.99,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "meses",
    "start": 0.99,
    "end": 1.37,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "cavando",
    "start": 1.37,
    "end": 1.88,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "concreto",
    "start": 1.97,
    "end": 2.5,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "úmido",
    "start": 2.5,
    "end": 3.03,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "com",
    "start": 3.17,
    "end": 3.25,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "uma",
    "start": 3.25,
    "end": 3.37,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "colher",
    "start": 3.48,
    "end": 3.74,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "enquanto",
    "start": 3.74,
    "end": 4.27,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "uma",
    "start": 4.36,
    "end": 4.56,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "cabeça",
    "start": 4.56,
    "end": 5.0,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "falsa",
    "start": 5.04,
    "end": 5.38,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "dorme",
    "start": 5.38,
    "end": 5.75,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "no",
    "start": 5.75,
    "end": 5.9,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "seu",
    "start": 5.9,
    "end": 6.12,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "lugar.",
    "start": 6.12,
    "end": 6.68,
    "segment_id": 0,
    "emotion": "gancho"
  },
  {
    "word": "Em",
    "start": 6.81,
    "end": 6.85,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "junho",
    "start": 6.84,
    "end": 7.24,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "de",
    "start": 7.24,
    "end": 7.41,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "1962,",
    "start": 7.41,
    "end": 8.64,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "três",
    "start": 8.64,
    "end": 8.93,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "prisioneiros",
    "start": 9.03,
    "end": 10.01,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "decidiram",
    "start": 10.12,
    "end": 10.82,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "desafiar",
    "start": 10.82,
    "end": 11.52,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "a",
    "start": 11.52,
    "end": 11.6,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "ilha",
    "start": 11.6,
    "end": 11.83,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "mais",
    "start": 11.96,
    "end": 12.29,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "vigiada",
    "start": 12.29,
    "end": 12.87,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "dos",
    "start": 12.87,
    "end": 12.97,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "Estados",
    "start": 13.67,
    "end": 13.78,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "Unidos.",
    "start": 13.78,
    "end": 14.63,
    "segment_id": 1,
    "emotion": "narrativo"
  },
  {
    "word": "Cercada",
    "start": 14.84,
    "end": 15.01,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "por",
    "start": 15.02,
    "end": 15.17,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "águas",
    "start": 15.17,
    "end": 15.4,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "geladas",
    "start": 15.4,
    "end": 15.71,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "e",
    "start": 15.77,
    "end": 16.25,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "correntes",
    "start": 16.25,
    "end": 16.32,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "brutais,",
    "start": 16.32,
    "end": 16.93,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "Alcatraz",
    "start": 17.03,
    "end": 17.84,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "parecia",
    "start": 17.8,
    "end": 18.01,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "impossível",
    "start": 18.12,
    "end": 18.45,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "de",
    "start": 18.45,
    "end": 19.03,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "vencer.",
    "start": 19.03,
    "end": 19.84,
    "segment_id": 2,
    "emotion": "suspense"
  },
  {
    "word": "Toda",
    "start": 19.96,
    "end": 20.02,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "noite,",
    "start": 20.02,
    "end": 20.82,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "durante",
    "start": 21.04,
    "end": 21.12,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "a",
    "start": 21.12,
    "end": 21.61,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "hora",
    "start": 21.61,
    "end": 22.1,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "da",
    "start": 22.17,
    "end": 22.45,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "música,",
    "start": 22.45,
    "end": 22.59,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "eles",
    "start": 22.59,
    "end": 23.13,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "alargavam",
    "start": 23.23,
    "end": 23.43,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "os",
    "start": 23.43,
    "end": 24.04,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "dutos",
    "start": 24.03,
    "end": 24.16,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "atrás",
    "start": 24.16,
    "end": 24.49,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "das",
    "start": 24.49,
    "end": 24.83,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "celas",
    "start": 24.83,
    "end": 25.03,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "usando",
    "start": 25.03,
    "end": 25.51,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "uma",
    "start": 25.51,
    "end": 25.92,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "furadeira",
    "start": 25.92,
    "end": 26.03,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "improvisada.",
    "start": 26.16,
    "end": 26.72,
    "segment_id": 3,
    "emotion": "urgencia"
  },
  {
    "word": "Para",
    "start": 26.72,
    "end": 27.84,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "ganhar",
    "start": 28.0,
    "end": 28.1,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "tempo",
    "start": 28.1,
    "end": 28.55,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "na",
    "start": 28.55,
    "end": 28.9,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "ronda",
    "start": 28.92,
    "end": 29.07,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "matinal,",
    "start": 29.07,
    "end": 29.44,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "moldaram",
    "start": 29.44,
    "end": 30.09,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "bonecos",
    "start": 30.19,
    "end": 30.67,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "com",
    "start": 30.96,
    "end": 31.17,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "sabão,",
    "start": 31.28,
    "end": 31.45,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "papel",
    "start": 31.45,
    "end": 31.97,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "higiênico,",
    "start": 31.97,
    "end": 32.34,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "tinta",
    "start": 32.34,
    "end": 33.0,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "e",
    "start": 33.12,
    "end": 33.45,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "cabelo",
    "start": 33.45,
    "end": 33.5,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "real",
    "start": 33.51,
    "end": 33.96,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "da",
    "start": 33.96,
    "end": 34.13,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "barbearia.",
    "start": 34.13,
    "end": 34.27,
    "segment_id": 4,
    "emotion": "suspense"
  },
  {
    "word": "Nas",
    "start": 34.62,
    "end": 35.44,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "sombras",
    "start": 35.58,
    "end": 35.62,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "de",
    "start": 35.64,
    "end": 36.07,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "um",
    "start": 36.07,
    "end": 36.21,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "corredor",
    "start": 36.21,
    "end": 36.35,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "esquecido,",
    "start": 36.35,
    "end": 36.91,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "costuraram",
    "start": 36.91,
    "end": 37.5,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "uma",
    "start": 37.6,
    "end": 38.19,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "balsa",
    "start": 38.25,
    "end": 38.42,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "e",
    "start": 38.6,
    "end": 38.81,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "coletes",
    "start": 38.81,
    "end": 38.85,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "com",
    "start": 38.92,
    "end": 39.28,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "mais",
    "start": 39.38,
    "end": 39.58,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "de",
    "start": 39.58,
    "end": 39.86,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "cinquenta",
    "start": 39.86,
    "end": 40.0,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "capas",
    "start": 40.0,
    "end": 40.43,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "de",
    "start": 40.43,
    "end": 40.8,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "chuva",
    "start": 40.78,
    "end": 40.92,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "roubadas.",
    "start": 40.92,
    "end": 41.27,
    "segment_id": 5,
    "emotion": "urgencia"
  },
  {
    "word": "Na",
    "start": 41.27,
    "end": 42.28,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "noite",
    "start": 42.25,
    "end": 42.31,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "de",
    "start": 42.44,
    "end": 42.67,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "onze",
    "start": 42.67,
    "end": 42.81,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "de",
    "start": 42.81,
    "end": 43.24,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "junho,",
    "start": 43.24,
    "end": 43.38,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "deixaram",
    "start": 43.38,
    "end": 43.87,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "as",
    "start": 43.87,
    "end": 44.45,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "cabeças",
    "start": 44.45,
    "end": 44.53,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "falsas",
    "start": 44.63,
    "end": 45.09,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "sob",
    "start": 45.09,
    "end": 45.52,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "os",
    "start": 45.52,
    "end": 45.73,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "cobertores",
    "start": 45.73,
    "end": 45.87,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "e",
    "start": 45.87,
    "end": 46.51,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "subiram",
    "start": 46.6,
    "end": 46.66,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "pelos",
    "start": 46.66,
    "end": 47.16,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "dutos",
    "start": 47.16,
    "end": 47.43,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "até",
    "start": 47.56,
    "end": 47.88,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "o",
    "start": 47.88,
    "end": 48.09,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "telhado.",
    "start": 48.09,
    "end": 48.16,
    "segment_id": 6,
    "emotion": "climax"
  },
  {
    "word": "Desceram",
    "start": 48.16,
    "end": 49.08,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "pelos",
    "start": 49.18,
    "end": 49.53,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "canos",
    "start": 49.53,
    "end": 49.89,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "externos",
    "start": 49.89,
    "end": 50.23,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "e",
    "start": 50.23,
    "end": 50.81,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "desapareceram",
    "start": 50.81,
    "end": 50.88,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "nas",
    "start": 50.88,
    "end": 51.79,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "ondas",
    "start": 51.79,
    "end": 51.91,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "escuras",
    "start": 52.01,
    "end": 52.36,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "da",
    "start": 52.36,
    "end": 52.85,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "baía",
    "start": 52.85,
    "end": 52.99,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "de",
    "start": 52.99,
    "end": 53.31,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "São",
    "start": 53.4,
    "end": 53.47,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "Francisco.",
    "start": 53.51,
    "end": 53.69,
    "segment_id": 7,
    "emotion": "urgencia"
  },
  {
    "word": "Só",
    "start": 53.69,
    "end": 54.68,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "na",
    "start": 54.69,
    "end": 54.86,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "manhã",
    "start": 54.88,
    "end": 54.96,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "seguinte",
    "start": 54.96,
    "end": 55.32,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "o",
    "start": 55.32,
    "end": 55.9,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "guarda",
    "start": 55.9,
    "end": 55.97,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "tocou",
    "start": 55.97,
    "end": 56.54,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "na",
    "start": 56.54,
    "end": 56.9,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "cabeça",
    "start": 56.9,
    "end": 56.97,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "falsa",
    "start": 57.07,
    "end": 57.43,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "e",
    "start": 57.49,
    "end": 57.88,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "percebeu",
    "start": 57.85,
    "end": 57.91,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "que",
    "start": 57.91,
    "end": 58.48,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "o",
    "start": 58.48,
    "end": 58.7,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "golpe",
    "start": 58.81,
    "end": 59.11,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "já",
    "start": 59.15,
    "end": 59.27,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "havia",
    "start": 59.27,
    "end": 59.63,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "acontecido.",
    "start": 59.63,
    "end": 60.68,
    "segment_id": 8,
    "emotion": "climax"
  },
  {
    "word": "O",
    "start": 60.73,
    "end": 60.8,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "FBI",
    "start": 60.92,
    "end": 61.04,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "vasculhou",
    "start": 61.04,
    "end": 61.76,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "a",
    "start": 61.76,
    "end": 61.81,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "baía",
    "start": 61.84,
    "end": 62.23,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "por",
    "start": 62.31,
    "end": 62.48,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "dezessete",
    "start": 62.48,
    "end": 62.97,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "anos",
    "start": 62.97,
    "end": 63.3,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "sem",
    "start": 63.3,
    "end": 63.54,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "encontrar",
    "start": 63.54,
    "end": 64.28,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "nenhum",
    "start": 64.28,
    "end": 64.77,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "corpo,",
    "start": 64.77,
    "end": 65.44,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "enquanto",
    "start": 65.44,
    "end": 66.05,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "as",
    "start": 66.05,
    "end": 66.2,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "famílias",
    "start": 66.2,
    "end": 66.8,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "diziam",
    "start": 66.8,
    "end": 67.05,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "que",
    "start": 67.49,
    "end": 67.53,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "eles",
    "start": 67.75,
    "end": 67.79,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "sobreviveram.",
    "start": 67.79,
    "end": 68.99,
    "segment_id": 9,
    "emotion": "introspectivo"
  },
  {
    "word": "E",
    "start": 69.01,
    "end": 69.07,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "você,",
    "start": 69.2,
    "end": 69.35,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "acha",
    "start": 69.35,
    "end": 69.63,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "que",
    "start": 69.63,
    "end": 69.84,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "o",
    "start": 69.84,
    "end": 69.91,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "trio",
    "start": 69.91,
    "end": 70.19,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "venceu",
    "start": 70.19,
    "end": 70.61,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "a",
    "start": 70.61,
    "end": 70.68,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "correnteza",
    "start": 70.68,
    "end": 71.29,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "gelada",
    "start": 71.39,
    "end": 71.75,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "ou",
    "start": 71.81,
    "end": 71.88,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "sumiu",
    "start": 72.15,
    "end": 72.29,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "para",
    "start": 72.29,
    "end": 72.57,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "sempre",
    "start": 72.57,
    "end": 72.99,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "no",
    "start": 72.99,
    "end": 73.05,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "fundo",
    "start": 73.13,
    "end": 73.48,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "do",
    "start": 73.48,
    "end": 73.62,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "mar?",
    "start": 73.62,
    "end": 74.12,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "Comenta",
    "start": 74.12,
    "end": 74.66,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "aqui",
    "start": 74.66,
    "end": 74.97,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "e",
    "start": 74.97,
    "end": 75.01,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "segue",
    "start": 75.04,
    "end": 75.27,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "para",
    "start": 75.74,
    "end": 75.78,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "o",
    "start": 75.81,
    "end": 75.85,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "próximo",
    "start": 76.03,
    "end": 76.35,
    "segment_id": 10,
    "emotion": "desfecho"
  },
  {
    "word": "mistério.",
    "start": 76.35,
    "end": 77.14,
    "segment_id": 10,
    "emotion": "desfecho"
  }
];

