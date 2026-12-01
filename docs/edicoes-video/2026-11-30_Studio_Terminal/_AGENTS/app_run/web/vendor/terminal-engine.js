(function (root, factory) {
  if (typeof module === 'object' && module.exports) {
    module.exports = factory();
  } else {
    root.TerminalEngine = factory();
  }
}(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const MONTHS_24 = [
    '2025-01', '2025-02', '2025-03', '2025-04', '2025-05', '2025-06',
    '2025-07', '2025-08', '2025-09', '2025-10', '2025-11', '2025-12',
    '2026-01', '2026-02', '2026-03', '2026-04', '2026-05', '2026-06',
    '2026-07', '2026-08', '2026-09', '2026-10', '2026-11', '2026-12'
  ];

  const MACRO_SERIES_META = {
    selic: { id: 432, label: 'Selic Meta', unit: '% a.a.', source: 'BCB SGS 432' },
    cdi: { id: 4389, label: 'CDI Anualizado', unit: '% a.a.', source: 'BCB SGS 4389' },
    ipca: { id: 13522, label: 'IPCA 12m', unit: '% a.a.', source: 'BCB SGS 13522' },
    igpm: { id: 189, label: 'IGP-M 12m', unit: '% a.a.', source: 'BCB SGS 189' },
    ptax: { id: 1, label: 'PTAX USD/BRL', unit: 'R$', source: 'BCB SGS 1' },
    eur: { id: 21619, label: 'EUR/BRL', unit: 'R$', source: 'BCB SGS 21619' }
  };

  const MACRO_VALUES_24M = {
    selic: [13.25, 13.25, 14.25, 14.25, 14.75, 14.75, 14.75, 14.50, 14.50, 14.25, 14.25, 13.75, 13.75, 13.25, 13.25, 12.75, 12.75, 12.25, 12.25, 11.75, 11.75, 11.50, 11.25, 11.25],
    cdi:   [13.15, 13.15, 14.15, 14.15, 14.65, 14.65, 14.65, 14.40, 14.40, 14.15, 14.15, 13.65, 13.65, 13.15, 13.15, 12.65, 12.65, 12.15, 12.15, 11.65, 11.65, 11.40, 11.15, 11.15],
    ipca:  [4.56, 5.06, 5.48, 5.53, 5.32, 5.18, 4.95, 4.82, 4.71, 4.63, 4.55, 4.48, 4.42, 4.35, 4.28, 4.21, 4.15, 4.10, 4.05, 4.02, 3.98, 3.95, 3.92, 3.90],
    igpm:  [6.75, 7.12, 7.45, 7.20, 6.85, 6.40, 5.95, 5.60, 5.25, 4.98, 4.75, 4.60, 4.52, 4.45, 4.38, 4.30, 4.22, 4.18, 4.15, 4.12, 4.08, 4.05, 4.01, 3.98],
    ptax:  [5.84, 5.79, 5.74, 5.82, 5.68, 5.55, 5.58, 5.51, 5.46, 5.49, 5.44, 5.38, 5.41, 5.35, 5.31, 5.28, 5.32, 5.26, 5.24, 5.21, 5.19, 5.23, 5.18, 5.16],
    eur:   [6.08, 6.04, 6.18, 6.26, 6.14, 6.02, 6.05, 5.98, 5.94, 5.96, 5.91, 5.86, 5.89, 5.82, 5.79, 5.76, 5.80, 5.74, 5.71, 5.68, 5.66, 5.70, 5.65, 5.63]
  };

  const DI_CURVE_FALLBACK = [
    { vertex: '1M',  days: 21,   rate: 11.15, deltaBps: -2 },
    { vertex: '3M',  days: 63,   rate: 11.12, deltaBps: -4 },
    { vertex: '6M',  days: 126,  rate: 11.08, deltaBps: -5 },
    { vertex: '1A',  days: 252,  rate: 11.24, deltaBps: -3 },
    { vertex: '2A',  days: 504,  rate: 11.58, deltaBps: 2 },
    { vertex: '3A',  days: 756,  rate: 11.86, deltaBps: 5 },
    { vertex: '5A',  days: 1260, rate: 12.14, deltaBps: 8 },
    { vertex: '10A', days: 2520, rate: 12.38, deltaBps: 6 }
  ];

  const ASSETS_CATALOG = [
    {
      ticker: 'PETR4', name: 'Petrobras PN', class: 'Ação B3', sector: 'Petróleo & Gás',
      priceCents: 3845, changePct: 1.42, marketCapM: 498200,
      pl: 4.9, pvp: 1.18, evEbitda: 3.2, netMargin: 21.4, roe: 24.1, dy: 14.8, netDebtEbitda: 0.85,
      series: [31.2, 32.0, 31.8, 33.1, 34.0, 33.5, 34.8, 35.2, 34.9, 36.1, 35.8, 36.4, 36.9, 37.2, 36.7, 37.5, 37.9, 38.1, 37.6, 38.0, 38.3, 37.9, 37.91, 38.45]
    },
    {
      ticker: 'VALE3', name: 'Vale ON', class: 'Ação B3', sector: 'Mineração',
      priceCents: 6120, changePct: -0.65, marketCapM: 277800,
      pl: 6.4, pvp: 1.32, evEbitda: 3.9, netMargin: 19.8, roe: 20.6, dy: 8.9, netDebtEbitda: 0.62,
      series: [57.8, 58.4, 59.1, 58.0, 57.2, 58.6, 59.4, 60.1, 59.3, 58.9, 59.8, 60.5, 61.1, 60.4, 59.9, 60.8, 61.5, 62.0, 61.4, 61.8, 62.1, 61.9, 61.60, 61.20]
    },
    {
      ticker: 'WEGE3', name: 'WEG ON', class: 'Ação B3', sector: 'Bens Industriais',
      priceCents: 5490, changePct: 0.92, marketCapM: 230400,
      pl: 34.2, pvp: 11.4, evEbitda: 24.8, netMargin: 16.5, roe: 33.4, dy: 1.6, netDebtEbitda: -0.45,
      series: [41.5, 42.3, 43.8, 44.1, 45.0, 46.2, 45.9, 47.1, 48.0, 48.6, 49.2, 50.1, 50.8, 51.2, 51.9, 52.4, 52.0, 53.1, 53.6, 54.0, 54.2, 54.5, 54.40, 54.90]
    },
    {
      ticker: 'ITUB4', name: 'Itaú Unibanco PN', class: 'Ação B3', sector: 'Financeiro',
      priceCents: 3580, changePct: 0.56, marketCapM: 351200,
      pl: 8.7, pvp: 1.88, evEbitda: 0.0, netMargin: 22.1, roe: 21.8, dy: 7.4, netDebtEbitda: 0.0,
      series: [29.1, 29.8, 30.2, 30.7, 31.1, 31.5, 31.9, 32.2, 32.6, 33.0, 33.4, 33.8, 34.1, 34.5, 34.2, 34.7, 35.0, 35.2, 35.1, 35.4, 35.5, 35.7, 35.60, 35.80]
    },
    {
      ticker: 'BBAS3', name: 'Banco do Brasil ON', class: 'Ação B3', sector: 'Financeiro',
      priceCents: 2815, changePct: 0.35, marketCapM: 161400,
      pl: 4.4, pvp: 0.89, evEbitda: 0.0, netMargin: 20.5, roe: 20.3, dy: 9.8, netDebtEbitda: 0.0,
      series: [24.2, 24.6, 25.0, 25.4, 25.1, 25.8, 26.0, 26.3, 26.5, 26.2, 26.8, 27.0, 27.2, 27.5, 27.1, 27.4, 27.6, 27.8, 27.7, 27.9, 28.0, 28.1, 28.05, 28.15]
    },
    {
      ticker: 'PRIO3', name: 'PRIO ON', class: 'Ação B3', sector: 'Petróleo & Gás',
      priceCents: 4460, changePct: 2.15, marketCapM: 39600,
      pl: 7.8, pvp: 2.15, evEbitda: 4.5, netMargin: 38.2, roe: 27.5, dy: 0.0, netDebtEbitda: 1.12,
      series: [38.0, 39.2, 38.5, 39.8, 40.4, 41.0, 40.2, 41.5, 42.1, 41.8, 42.6, 43.0, 42.5, 43.2, 43.8, 43.4, 44.0, 44.2, 43.9, 44.1, 44.3, 44.0, 43.66, 44.60]
    },
    {
      ticker: 'EQTL3', name: 'Equatorial ON', class: 'Ação B3', sector: 'Utilidade Pública',
      priceCents: 3340, changePct: -0.24, marketCapM: 41800,
      pl: 13.5, pvp: 1.92, evEbitda: 7.6, netMargin: 9.4, roe: 14.2, dy: 2.8, netDebtEbitda: 3.15,
      series: [28.4, 28.9, 29.1, 29.5, 29.8, 30.2, 30.6, 31.0, 30.8, 31.4, 31.8, 32.1, 32.3, 32.5, 32.2, 32.7, 32.9, 33.1, 33.0, 33.2, 33.3, 33.5, 33.48, 33.40]
    },
    {
      ticker: 'HGLG11', name: 'CSHG Logística FII', class: 'FII', sector: 'Logística',
      priceCents: 15980, changePct: 0.18, marketCapM: 5400,
      pl: 0.0, pvp: 0.99, evEbitda: 0.0, netMargin: 82.0, roe: 8.6, dy: 8.4, netDebtEbitda: 0.0,
      series: [152.0, 152.5, 153.1, 153.8, 154.0, 154.6, 155.2, 155.8, 156.0, 156.5, 157.0, 157.4, 157.8, 158.1, 158.0, 158.4, 158.7, 159.0, 159.2, 159.4, 159.5, 159.6, 159.51, 159.80]
    },
    {
      ticker: 'NVDA', name: 'NVIDIA Corp (USD)', class: 'Ação US', sector: 'Semicondutores',
      priceCents: 14250, changePct: 1.85, marketCapM: 3490000,
      pl: 46.5, pvp: 38.2, evEbitda: 39.4, netMargin: 55.2, roe: 82.4, dy: 0.03, netDebtEbitda: -0.35,
      series: [98.0, 102.5, 105.0, 108.2, 111.0, 114.5, 112.8, 116.4, 119.0, 122.5, 125.1, 128.0, 130.2, 132.8, 131.5, 134.2, 136.0, 137.4, 138.9, 140.1, 141.0, 140.5, 139.91, 142.50]
    },
    {
      ticker: 'IBOV', name: 'Ibovespa B3 (pts/1k)', class: 'Índice', sector: 'Brasil',
      priceCents: 13420, changePct: 0.74, marketCapM: 0,
      pl: 8.9, pvp: 1.45, evEbitda: 5.1, netMargin: 15.2, roe: 16.4, dy: 6.1, netDebtEbitda: 1.25,
      series: [121.0, 122.4, 123.1, 124.0, 124.8, 125.6, 126.2, 127.0, 126.5, 127.8, 128.5, 129.2, 129.8, 130.4, 130.0, 131.1, 131.8, 132.4, 132.0, 132.8, 133.4, 133.6, 133.21, 134.20]
    }
  ];

  function getMacroSeriesFallback(seriesKey) {
    const key = String(seriesKey || 'selic').toLowerCase();
    const meta = MACRO_SERIES_META[key] || MACRO_SERIES_META.selic;
    const vals = MACRO_VALUES_24M[key] || MACRO_VALUES_24M.selic;
  
  function calcCorrelationMatrix(items) {
    return items.map(function (row) {
      return items.map(function (col) {
        return Number(calcPearsonCorrelation(row.values, col.values).toFixed(2));
      });
    });
  }

  function calcFixedIncomeEquivalence(lciPctCdi, days) {
    const d = Number(days || 360);
    let ir = 0.15;
    if (d <= 180) ir = 0.225;
    else if (d <= 360) ir = 0.20;
    else if (d <= 720) ir = 0.175;
    const equivCdb = Number(lciPctCdi || 0) / (1 - ir);
    return { irPct: Number((ir * 100).toFixed(1)), equivCdbPctCdi: Number(equivCdb.toFixed(2)) };
  }

  function calcBondMarkToMarket(faceValueCents, yieldPct, shockBps, durationYears) {
    const y = Number(yieldPct || 12) / 100;
    const dy = Number(shockBps || 0) / 10000;
    const dur = Number(durationYears || 4);
    const modDur = dur / (1 + y);
    const pctChange = -modDur * dy * 100;
    const newCents = Math.round(Number(faceValueCents || 100000) * (1 + pctChange / 100));
    return { modDuration: Number(modDur.toFixed(2)), pctChange: Number(pctChange.toFixed(2)), newCents: newCents };
  }

  return {
      key: key,
      meta: meta,
      points: MONTHS_24.map(function (m, idx) {
        return { date: m + '-01', label: m, value: vals[idx] };
      })
    };
  }

  function parseBcbSgsPayload(rawArray) {
    if (!Array.isArray(rawArray)) return [];
    return rawArray
      .map(function (item) {
        if (!item || typeof item.data !== 'string') return null;
        const parts = item.data.split('/');
        if (parts.length !== 3) return null;
        const isoDate = parts[2] + '-' + parts[1] + '-' + parts[0];
        const num = Number(String(item.valor).replace(',', '.'));
        if (!Number.isFinite(num)) return null;
        return { date: isoDate, label: parts[2] + '-' + parts[1], value: num };
      })
      .filter(Boolean);
  }

  function normalizeBase100(values) {
    if (!Array.isArray(values) || values.length === 0) return [];
    const base = Number(values[0]);
    if (!Number.isFinite(base) || base === 0) return values.map(function () { return 100; });
    return values.map(function (v) {
      return Number(((Number(v) / base) * 100).toFixed(4));
    });
  }

  function calcCumulativeReturn(values) {
    if (!Array.isArray(values) || values.length < 2) return 0;
    const first = Number(values[0]);
    const last = Number(values[values.length - 1]);
    if (!Number.isFinite(first) || !Number.isFinite(last) || first === 0) return 0;
    return ((last / first) - 1) * 100;
  }

  function calcCagr(firstVal, lastVal, years) {
    const f = Number(firstVal);
    const l = Number(lastVal);
    const y = Number(years);
    if (!Number.isFinite(f) || !Number.isFinite(l) || !Number.isFinite(y) || f <= 0 || l <= 0 || y <= 0) {
      return 0;
    }
    return (Math.pow(l / f, 1 / y) - 1) * 100;
  }

  function calcAnnualizedVolatility(values, periodsPerYear) {
    const ppy = periodsPerYear || 12;
    if (!Array.isArray(values) || values.length < 3) return 0;
    const returns = [];
    for (let i = 1; i < values.length; i++) {
      const prev = Number(values[i - 1]);
      const curr = Number(values[i]);
      if (prev > 0 && Number.isFinite(curr)) {
        returns.push((curr - prev) / prev);
      }
    }
    if (returns.length < 2) return 0;
    const mean = returns.reduce(function (a, b) { return a + b; }, 0) / returns.length;
    const variance = returns.reduce(function (acc, r) {
      return acc + Math.pow(r - mean, 2);
    }, 0) / (returns.length - 1);
    return Math.sqrt(variance) * Math.sqrt(ppy) * 100;
  }

  function calcSharpe(annualReturnPct, riskFreePct, annualVolPct) {
    if (!Number.isFinite(annualVolPct) || annualVolPct <= 0) return 0;
    return (annualReturnPct - riskFreePct) / annualVolPct;
  }

  function calcPearsonCorrelation(xs, ys) {
    if (!Array.isArray(xs) || !Array.isArray(ys) || xs.length !== ys.length || xs.length < 2) {
      return 0;
    }
    const n = xs.length;
    const meanX = xs.reduce(function (a, b) { return a + b; }, 0) / n;
    const meanY = ys.reduce(function (a, b) { return a + b; }, 0) / n;
    let num = 0, denX = 0, denY = 0;
    for (let i = 0; i < n; i++) {
      const dx = xs[i] - meanX;
      const dy = ys[i] - meanY;
      num += dx * dy;
      denX += dx * dx;
      denY += dy * dy;
    }
    const den = Math.sqrt(denX * denY);
    if (den === 0) return 0;
    return Math.max(-1, Math.min(1, num / den));
  }

  function calcForwardRates(vertices) {
    if (!Array.isArray(vertices) || vertices.length === 0) return [];
    return vertices.map(function (v, idx) {
      if (idx === 0) {
        return Object.assign({}, v, { forwardRate: v.rate });
      }
      const prev = vertices[idx - 1];
      const t1 = prev.days / 252;
      const t2 = v.days / 252;
      const f1 = 1 + prev.rate / 100;
      const f2 = 1 + v.rate / 100;
      const dt = t2 - t1;
      const fwd = dt > 0 ? (Math.pow(Math.pow(f2, t2) / Math.pow(f1, t1), 1 / dt) - 1) * 100 : v.rate;
      return Object.assign({}, v, { forwardRate: Number(fwd.toFixed(2)) });
    });
  }

  function formatCentsBRL(cents, currency) {
    const val = (Number(cents || 0) / 100).toFixed(2);
    const parts = val.split('.');
    parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    const prefix = currency === 'USD' ? 'US$ ' : 'R$ ';
    return prefix + parts[0] + ',' + parts[1];
  }

  function exportSeriesCsv(seriesLabel, points, delimiter) {
    const sep = delimiter || ';';
    const header = ['Data', seriesLabel].join(sep);
    const rows = (points || []).map(function (p) {
      const v = String(p.value).replace('.', sep === ';' ? ',' : '.');
      return [p.date || p.label, v].join(sep);
    });
    return [header].concat(rows).join('\n');
  }

  function pdfEscape(str) {
    return String(str || '')
      .replace(/[^\x20-\x7E]/g, function (ch) {
        const map = {
          'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'é': 'e', 'ê': 'e', 'í': 'i',
          'ó': 'o', 'ô': 'o', 'õ': 'o', 'ú': 'u', 'ç': 'c',
          'Á': 'A', 'À': 'A', 'Â': 'A', 'Ã': 'A', 'É': 'E', 'Ê': 'E', 'Í': 'I',
          'Ó': 'O', 'Ô': 'O', 'Õ': 'O', 'Ú': 'U', 'Ç': 'C', '•': '-', '©': '(c)'
        };
        return map[ch] || ' ';
      })
      .replace(/\\/g, '\\\\')
      .replace(/\(/g, '\\(')
      .replace(/\)/g, '\\)');
  }

  function generateOnePagerPdf(report) {
    const data = report || {};
    const title = data.title || 'Studio Terminal - Lamina de Pesquisa Macro & Ativos';
    const generatedAt = data.generatedAt || '2026-11-30';
    const macroRows = data.macroRows || [];
    const assetRows = data.assetRows || [];
    const thesis = data.thesis || 'Analise quantitativa gerada pelo Studio Terminal.';

    const cmds = [];
    cmds.push('0.89 0.91 0.94 rg 40 760 515 44 re f');
    cmds.push('0.07 0.09 0.15 RG 0.8 w 40 760 515 44 re S');
    cmds.push('BT /F1 14 Tf 0.07 0.09 0.15 rg 52 784 Td (' + pdfEscape(title) + ') Tj ET');
    cmds.push('BT /F1 9 Tf 0.29 0.33 0.39 rg 52 769 Td (' + pdfEscape('Gerado em ' + generatedAt + ' | Fonte: BCB SGS & Watchlist Studio Terminal') + ') Tj ET');

    let y = 732;
    cmds.push('BT /F1 11 Tf 0.07 0.09 0.15 rg 40 ' + y + ' Td (1. Indicadores Macroeconomicos BR) Tj ET');
    y -= 18;
    macroRows.slice(0, 6).forEach(function (r) {
      const line = r.label + ': ' + r.latest + ' ' + r.unit + ' (' + r.source + ')';
      cmds.push('BT /F1 9.5 Tf 0.15 0.18 0.23 rg 48 ' + y + ' Td (' + pdfEscape(line) + ') Tj ET');
      y -= 15;
    });

    y -= 14;
    cmds.push('BT /F1 11 Tf 0.07 0.09 0.15 rg 40 ' + y + ' Td (2. Watchlist & Multiplos Comparados) Tj ET');
    y -= 18;
    assetRows.slice(0, 8).forEach(function (a) {
      const line = a.ticker + ' | ' + a.name + ' | Preco: ' + a.price + ' | P/L: ' + a.pl + ' | DY: ' + a.dy + '% | ROE: ' + a.roe + '%';
      cmds.push('BT /F1 9 Tf 0.15 0.18 0.23 rg 48 ' + y + ' Td (' + pdfEscape(line) + ') Tj ET');
      y -= 15;
    });

    y -= 14;
    cmds.push('BT /F1 11 Tf 0.07 0.09 0.15 rg 40 ' + y + ' Td (3. Tese & Observacoes) Tj ET');
    y -= 16;
    const words = String(thesis).split(/\s+/);
    let lineBuf = '';
    words.forEach(function (w) {
      if ((lineBuf + ' ' + w).length > 88) {
        cmds.push('BT /F1 9.5 Tf 0.20 0.24 0.30 rg 48 ' + y + ' Td (' + pdfEscape(lineBuf) + ') Tj ET');
        y -= 14;
        lineBuf = w;
      } else {
        lineBuf = lineBuf ? lineBuf + ' ' + w : w;
      }
    });
    if (lineBuf) {
      cmds.push('BT /F1 9.5 Tf 0.20 0.24 0.30 rg 48 ' + y + ' Td (' + pdfEscape(lineBuf) + ') Tj ET');
    }

    cmds.push('0.80 0.82 0.85 RG 0.6 w 40 48 m 555 48 l S');
    cmds.push('BT /F1 8 Tf 0.42 0.45 0.50 rg 40 34 Td ((c) 2026 Desenvolvido por Heverton Eduardo Peres - Licenca MIT) Tj ET');
    cmds.push('BT /F1 8 Tf 0.42 0.45 0.50 rg 495 34 Td (Pagina 1 de 1) Tj ET');

    const stream = cmds.join('\n');
    const objs = [
      '1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n',
      '2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n',
      '3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>\nendobj\n',
      '4 0 obj\n<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>\nendobj\n',
      '5 0 obj\n<< /Length ' + stream.length + ' >>\nstream\n' + stream + '\nendstream\nendobj\n'
    ];

    let pdf = '%PDF-1.4\n';
    const offsets = [0];
    objs.forEach(function (o) {
      offsets.push(pdf.length);
      pdf += o;
    });
    const xrefPos = pdf.length;
    pdf += 'xref\n0 ' + (objs.length + 1) + '\n';
    pdf += '0000000000 65535 f \n';
    for (let i = 1; i <= objs.length; i++) {
      pdf += String(offsets[i]).padStart(10, '0') + ' 00000 n \n';
    }
    pdf += 'trailer\n<< /Size ' + (objs.length + 1) + ' /Root 1 0 R >>\nstartxref\n' + xrefPos + '\n%%EOF\n';
    return pdf;
  }


  function calcCorrelationMatrix(items) {
    return items.map(function (row) {
      return items.map(function (col) {
        return Number(calcPearsonCorrelation(row.values, col.values).toFixed(2));
      });
    });
  }

  function calcFixedIncomeEquivalence(lciPctCdi, days) {
    const d = Number(days || 360);
    let ir = 0.15;
    if (d <= 180) ir = 0.225;
    else if (d <= 360) ir = 0.20;
    else if (d <= 720) ir = 0.175;
    const equivCdb = Number(lciPctCdi || 0) / (1 - ir);
    return { irPct: Number((ir * 100).toFixed(1)), equivCdbPctCdi: Number(equivCdb.toFixed(2)) };
  }

  function calcBondMarkToMarket(faceValueCents, yieldPct, shockBps, durationYears) {
    const y = Number(yieldPct || 12) / 100;
    const dy = Number(shockBps || 0) / 10000;
    const dur = Number(durationYears || 4);
    const modDur = dur / (1 + y);
    const pctChange = -modDur * dy * 100;
    const newCents = Math.round(Number(faceValueCents || 100000) * (1 + pctChange / 100));
    return { modDuration: Number(modDur.toFixed(2)), pctChange: Number(pctChange.toFixed(2)), newCents: newCents };
  }

  return {
    MONTHS_24: MONTHS_24,
    MACRO_SERIES_META: MACRO_SERIES_META,
    DI_CURVE_FALLBACK: DI_CURVE_FALLBACK,
    ASSETS_CATALOG: ASSETS_CATALOG,
    getMacroSeriesFallback: getMacroSeriesFallback,
    parseBcbSgsPayload: parseBcbSgsPayload,
    normalizeBase100: normalizeBase100,
    calcCumulativeReturn: calcCumulativeReturn,
    calcCagr: calcCagr,
    calcAnnualizedVolatility: calcAnnualizedVolatility,
    calcSharpe: calcSharpe,
    calcPearsonCorrelation: calcPearsonCorrelation,
    calcForwardRates: calcForwardRates,
    formatCentsBRL: formatCentsBRL,
    exportSeriesCsv: exportSeriesCsv,
    generateOnePagerPdf: generateOnePagerPdf,
    calcCorrelationMatrix: calcCorrelationMatrix,
    calcFixedIncomeEquivalence: calcFixedIncomeEquivalence,
    calcBondMarkToMarket: calcBondMarkToMarket
  };
}));
