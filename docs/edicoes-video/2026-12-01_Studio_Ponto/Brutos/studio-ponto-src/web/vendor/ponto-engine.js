(function (root, factory) {
  if (typeof module === 'object' && module.exports) {
    module.exports = factory();
  } else {
    root.PontoEngine = factory();
  }
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const ENGINE_VERSION = '5.0.0';

  const REGIMES = {
    '5x2': {
      id: '5x2',
      label: '5x2 (Seg–Sex • 44h/sem)',
      shortLabel: '5x2',
      defaultDailyMinutes: 528, // 8h48
      weeklyHours: 44,
      workWeekdays: [1, 2, 3, 4, 5],
      description: 'Segunda a sexta, 8h48/dia (ou 8h00 para 40h/sem) com folga sábado e domingo.'
    },
    '6x1': {
      id: '6x1',
      label: '6x1 (Seg–Sáb • 44h/sem)',
      shortLabel: '6x1',
      defaultDailyMinutes: 440, // 7h20
      weeklyHours: 44,
      workWeekdays: [1, 2, 3, 4, 5, 6],
      description: 'Seis dias trabalhados (7h20/dia) e um descanso semanal remunerado.'
    },
    '12x36': {
      id: '12x36',
      label: '12x36 (Plantão • 12h/36h)',
      shortLabel: '12x36',
      defaultDailyMinutes: 720, // 12h00
      weeklyHours: 42,
      workWeekdays: [0, 1, 2, 3, 4, 5, 6],
      description: 'Plantão de 12 horas seguidas por 36 horas de descanso (suporta virada noturna).'
    },
    '24x72': {
      id: '24x72',
      label: '24x72 (Plantão • 24h/72h)',
      shortLabel: '24x72',
      defaultDailyMinutes: 1440, // 24h00
      weeklyHours: 42,
      workWeekdays: [0, 1, 2, 3, 4, 5, 6],
      description: 'Plantão contínuo de 24 horas seguido por 72 horas de descanso.'
    },
    'domestica_lc150': {
      id: 'domestica_lc150',
      label: 'Doméstica (LC 150/2015 • 44h)',
      shortLabel: 'LC 150',
      defaultDailyMinutes: 480, // 8h00 seg-sex + 4h sáb (ou 8h48)
      weeklyHours: 44,
      workWeekdays: [1, 2, 3, 4, 5, 6],
      saturdayMinutes: 240,
      description: 'Lei Complementar 150/2015: 8h seg–sex + 4h sábado, adicional noturno 20% e banco de horas.'
    },
    'autonomo_hora': {
      id: 'autonomo_hora',
      label: 'Autônomo / Por Hora (Livre)',
      shortLabel: 'Autônomo',
      defaultDailyMinutes: 0,
      weeklyHours: 0,
      workWeekdays: [0, 1, 2, 3, 4, 5, 6],
      description: 'Sem meta fixa obrigatória: contabiliza horas trabalhadas por obra/cliente e valor a faturar.'
    }
  };

  const DEFAULT_CONFIG = {
    workerName: '',
    workerRole: '',
    employerName: '',
    regime: '5x2',
    dailyMinutesTarget: 528,
    hourlyRate: 35.0,
    overtimeMultiplier50: 1.5,
    overtimeMultiplier100: 2.0,
    nightBonusPct: 20,
    nightReductionEnabled: true,
    roundingMode: 'clt_art58', // clt_art58 | none | nearest
    roundingMinutes: 5,
    initialBankMinutes: 0
  };

  const WEEKDAYS_PT = ['Dom', 'Seg', 'Ter', 'Qua', 'Qui', 'Sex', 'Sáb'];
  const MONTHS_PT = [
    'Janeiro', 'Fevereiro', 'Março', 'Abril', 'Maio', 'Junho',
    'Julho', 'Agosto', 'Setembro', 'Outubro', 'Novembro', 'Dezembro'
  ];

  function pad2(n) {
    return String(Math.floor(Math.abs(n))).padStart(2, '0');
  }

  function parseTimeToMinutes(hhmm) {
    if (!hhmm || typeof hhmm !== 'string') return null;
    const m = hhmm.trim().match(/^(\d{1,2}):(\d{2})$/);
    if (!m) return null;
    const h = parseInt(m[1], 10);
    const min = parseInt(m[2], 10);
    if (h < 0 || h > 23 || min < 0 || min > 59) return null;
    return h * 60 + min;
  }

  function minutesToHHMM(totalMinutes, signed) {
    const val = Math.round(Number(totalMinutes) || 0);
    const neg = val < 0;
    const abs = Math.abs(val);
    const h = Math.floor(abs / 60);
    const m = abs % 60;
    const prefix = neg ? '-' : (signed && val > 0 ? '+' : '');
    return prefix + String(h).padStart(2, '0') + ':' + String(m).padStart(2, '0');
  }

  function secondsToHHMMSS(totalSeconds) {
    const abs = Math.max(0, Math.floor(Number(totalSeconds) || 0));
    const h = Math.floor(abs / 3600);
    const m = Math.floor((abs % 3600) / 60);
    const s = abs % 60;
    return String(h).padStart(2, '0') + ':' + String(m).padStart(2, '0') + ':' + String(s).padStart(2, '0');
  }

  function minutesToDecimal(totalMinutes) {
    const val = (Number(totalMinutes) || 0) / 60;
    return val.toFixed(2);
  }

  function minutesToDecimalBR(totalMinutes) {
    return minutesToDecimal(totalMinutes).replace('.', ',');
  }

  function formatBRL(amount) {
    const n = Number(amount) || 0;
    return n.toLocaleString('pt-BR', { style: 'currency', currency: 'BRL' });
  }

  function formatDateBR(isoDate) {
    if (!isoDate || typeof isoDate !== 'string') return '';
    const parts = isoDate.split('-');
    if (parts.length !== 3) return isoDate;
    return parts[2] + '/' + parts[1] + '/' + parts[0];
  }

  function getWeekdayIndex(isoDate) {
    if (!isoDate) return 0;
    const p = isoDate.split('-').map(Number);
    if (p.length !== 3 || p.some(isNaN)) return 0;
    return new Date(p[0], p[1] - 1, p[2]).getDay();
  }

  function weekdayShortBR(isoDate) {
    return WEEKDAYS_PT[getWeekdayIndex(isoDate)] || '';
  }

  function formatMonthLabel(ym) {
    if (!ym || !/^\d{4}-\d{2}$/.test(ym)) return ym || '';
    const [y, m] = ym.split('-').map(Number);
    return (MONTHS_PT[m - 1] || '') + ' de ' + y;
  }

  function getDaysInMonth(ym) {
    const [y, m] = ym.split('-').map(Number);
    return new Date(y, m, 0).getDate();
  }

  function todayISO(now) {
    const d = now instanceof Date ? now : new Date();
    return d.getFullYear() + '-' + pad2(d.getMonth() + 1) + '-' + pad2(d.getDate());
  }

  function currentYM(now) {
    const d = now instanceof Date ? now : new Date();
    return d.getFullYear() + '-' + pad2(d.getMonth() + 1);
  }

  function nowHHMM(now) {
    const d = now instanceof Date ? now : new Date();
    return pad2(d.getHours()) + ':' + pad2(d.getMinutes());
  }

  // Calcula minutos reais dentro da faixa noturna CLT (22:00 às 05:00)
  // Recebe pares [startMin, endMin] em timeline contínua (endMin pode passar de 1440 se virar a noite)
  function calcNightWindowMinutes(workIntervals) {
    let clockMinutes = 0;
    for (let i = 0; i < workIntervals.length; i++) {
      const start = Math.floor(workIntervals[i][0]);
      const end = Math.floor(workIntervals[i][1]);
      for (let t = start; t < end; t++) {
        const mod = ((t % 1440) + 1440) % 1440;
        if (mod >= 1320 || mod < 300) { // 22:00 (1320) até 05:00 (300)
          clockMinutes++;
        }
      }
    }
    return clockMinutes;
  }

  // Constrói segmentos trabalhados contínuos [start, end] lidando com virada de meia-noite e intervalo
  function buildWorkSegments(inTime, breakStart, breakEnd, outTime) {
    const tIn = parseTimeToMinutes(inTime);
    const tOutRaw = parseTimeToMinutes(outTime);
    if (tIn === null || tOutRaw === null) {
      return { segments: [], breakMinutes: 0, hasOvernight: false };
    }
    let tOut = tOutRaw;
    let hasOvernight = false;
    if (tOut <= tIn) {
      tOut += 1440;
      hasOvernight = true;
    }

    const tBsRaw = parseTimeToMinutes(breakStart);
    const tBeRaw = parseTimeToMinutes(breakEnd);
    if (tBsRaw !== null && tBeRaw !== null) {
      let tBs = tBsRaw;
      let tBe = tBeRaw;
      if (tBs < tIn) tBs += 1440;
      if (tBe <= tBs) tBe += 1440;
      if (tBs >= tIn && tBe <= tOut && tBe > tBs) {
        return {
          segments: [[tIn, tBs], [tBe, tOut]],
          breakMinutes: tBe - tBs,
          hasOvernight
        };
      }
    }
    return {
      segments: [[tIn, tOut]],
      breakMinutes: 0,
      hasOvernight
    };
  }

  function applyRounding(rawMinutes, targetMinutes, roundingMode, roundingMinutes) {
    if (roundingMode === 'none') return rawMinutes;
    if (roundingMode === 'clt_art58') {
      // Art. 58 §1º CLT: tolerância de até 10 min diários totais (5 min por batida)
      if (targetMinutes > 0 && Math.abs(rawMinutes - targetMinutes) <= 10) {
        return targetMinutes;
      }
      return rawMinutes;
    }
    if (roundingMode === 'nearest') {
      const step = Math.max(1, Number(roundingMinutes) || 5);
      return Math.round(rawMinutes / step) * step;
    }
    return rawMinutes;
  }

  function getTargetForDay(isoDate, config) {
    const cfg = Object.assign({}, DEFAULT_CONFIG, config || {});
    if (cfg.regime === 'autonomo_hora') return 0;
    const wd = getWeekdayIndex(isoDate);
    if (cfg.regime === 'domestica_lc150' && wd === 6) {
      return Math.min(240, Number(cfg.dailyMinutesTarget) || 480);
    }
    return Math.max(0, Number(cfg.dailyMinutesTarget) || 0);
  }

  function calculatePunch(punch, config) {
    const cfg = Object.assign({}, DEFAULT_CONFIG, config || {});
    const dayType = (punch && punch.dayType) || 'normal';
    const targetMinutes = dayType === 'sunday_holiday'
      ? 0
      : (dayType === 'off' ? 0 : getTargetForDay(punch.date, cfg));

    if (dayType === 'absence') {
      const deficit = cfg.regime === 'autonomo_hora' ? 0 : targetMinutes;
      return {
        workedMinutes: 0,
        breakMinutes: 0,
        nightClockMinutes: 0,
        nightComputedMinutes: 0,
        nightBonusMinutes: 0,
        effectiveMinutes: 0,
        targetMinutes,
        extra50Minutes: 0,
        extra100Minutes: 0,
        deficitMinutes: deficit,
        bankDeltaMinutes: -deficit,
        regularPay: 0,
        overtime50Pay: 0,
        overtime100Pay: 0,
        nightAddPay: 0,
        estimatedPay: 0,
        hasOvernight: false,
        status: 'absence'
      };
    }

    if (dayType === 'off') {
      return {
        workedMinutes: 0,
        breakMinutes: 0,
        nightClockMinutes: 0,
        nightComputedMinutes: 0,
        nightBonusMinutes: 0,
        effectiveMinutes: 0,
        targetMinutes: 0,
        extra50Minutes: 0,
        extra100Minutes: 0,
        deficitMinutes: 0,
        bankDeltaMinutes: 0,
        regularPay: 0,
        overtime50Pay: 0,
        overtime100Pay: 0,
        nightAddPay: 0,
        estimatedPay: 0,
        hasOvernight: false,
        status: 'off'
      };
    }

    const built = buildWorkSegments(punch.inTime, punch.breakStart, punch.breakEnd, punch.outTime);
    if (!built.segments.length) {
      return {
        workedMinutes: 0,
        breakMinutes: 0,
        nightClockMinutes: 0,
        nightComputedMinutes: 0,
        nightBonusMinutes: 0,
        effectiveMinutes: 0,
        targetMinutes,
        extra50Minutes: 0,
        extra100Minutes: 0,
        deficitMinutes: 0,
        bankDeltaMinutes: 0,
        regularPay: 0,
        overtime50Pay: 0,
        overtime100Pay: 0,
        nightAddPay: 0,
        estimatedPay: 0,
        hasOvernight: false,
        status: punch.inTime ? 'open' : 'empty'
      };
    }

    let rawWorked = 0;
    for (let i = 0; i < built.segments.length; i++) {
      rawWorked += (built.segments[i][1] - built.segments[i][0]);
    }

    const nightClockMinutes = calcNightWindowMinutes(built.segments);
    const nightComputedMinutes = cfg.nightReductionEnabled !== false
      ? Math.round(nightClockMinutes * (60 / 52.5))
      : nightClockMinutes;
    const nightBonusMinutes = Math.max(0, nightComputedMinutes - nightClockMinutes);

    const effectiveRaw = rawWorked + nightBonusMinutes;
    const effectiveMinutes = applyRounding(effectiveRaw, targetMinutes, cfg.roundingMode, cfg.roundingMinutes);

    let extra50Minutes = 0;
    let extra100Minutes = 0;
    let deficitMinutes = 0;
    let bankDeltaMinutes = 0;
    let regularMinutes = 0;

    if (cfg.regime === 'autonomo_hora') {
      regularMinutes = effectiveMinutes;
      bankDeltaMinutes = effectiveMinutes;
    } else if (dayType === 'sunday_holiday') {
      extra100Minutes = effectiveMinutes;
      bankDeltaMinutes = effectiveMinutes;
    } else {
      const diff = effectiveMinutes - targetMinutes;
      if (diff > 0) {
        regularMinutes = targetMinutes;
        extra50Minutes = diff;
        bankDeltaMinutes = diff;
      } else if (diff < 0) {
        regularMinutes = effectiveMinutes;
        deficitMinutes = -diff;
        bankDeltaMinutes = diff;
      } else {
        regularMinutes = effectiveMinutes;
        bankDeltaMinutes = 0;
      }
    }

    const rate = Math.max(0, Number(cfg.hourlyRate) || 0);
    const mult50 = Number(cfg.overtimeMultiplier50) || 1.5;
    const mult100 = Number(cfg.overtimeMultiplier100) || 2.0;
    const nightPct = (Number(cfg.nightBonusPct) >= 0 ? Number(cfg.nightBonusPct) : 20) / 100;

    const regularPay = (regularMinutes / 60) * rate;
    const overtime50Pay = (extra50Minutes / 60) * rate * mult50;
    const overtime100Pay = (extra100Minutes / 60) * rate * mult100;
    const nightAddPay = (nightComputedMinutes / 60) * rate * nightPct;
    const estimatedPay = regularPay + overtime50Pay + overtime100Pay + nightAddPay;

    return {
      workedMinutes: rawWorked,
      breakMinutes: built.breakMinutes,
      nightClockMinutes,
      nightComputedMinutes,
      nightBonusMinutes,
      effectiveMinutes,
      targetMinutes,
      extra50Minutes,
      extra100Minutes,
      deficitMinutes,
      bankDeltaMinutes,
      regularPay,
      overtime50Pay,
      overtime100Pay,
      nightAddPay,
      estimatedPay,
      hasOvernight: built.hasOvernight,
      status: 'complete'
    };
  }

  function calculateMonthSummary(punches, config, ym) {
    const cfg = Object.assign({}, DEFAULT_CONFIG, config || {});
    const filtered = (punches || [])
      .filter((p) => p && p.date && (!ym || p.date.startsWith(ym)))
      .slice()
      .sort((a, b) => a.date.localeCompare(b.date));

    let daysWorked = 0;
    let absences = 0;
    let sundaysHolidays = 0;
    let totalWorkedMinutes = 0;
    let totalEffectiveMinutes = 0;
    let totalBreakMinutes = 0;
    let totalNightClockMinutes = 0;
    let totalNightComputedMinutes = 0;
    let totalNightBonusMinutes = 0;
    let totalExtra50Minutes = 0;
    let totalExtra100Minutes = 0;
    let totalDeficitMinutes = 0;
    let monthBankDeltaMinutes = 0;
    let regularPay = 0;
    let overtime50Pay = 0;
    let overtime100Pay = 0;
    let nightAddPay = 0;
    let totalEstimatedPay = 0;

    const rows = filtered.map((p) => {
      const calc = calculatePunch(p, cfg);
      if (calc.status === 'complete') daysWorked++;
      if (calc.status === 'absence') absences++;
      if (p.dayType === 'sunday_holiday' && calc.status === 'complete') sundaysHolidays++;
      totalWorkedMinutes += calc.workedMinutes;
      totalEffectiveMinutes += calc.effectiveMinutes;
      totalBreakMinutes += calc.breakMinutes;
      totalNightClockMinutes += calc.nightClockMinutes;
      totalNightComputedMinutes += calc.nightComputedMinutes;
      totalNightBonusMinutes += calc.nightBonusMinutes;
      totalExtra50Minutes += calc.extra50Minutes;
      totalExtra100Minutes += calc.extra100Minutes;
      totalDeficitMinutes += calc.deficitMinutes;
      monthBankDeltaMinutes += calc.bankDeltaMinutes;
      regularPay += calc.regularPay;
      overtime50Pay += calc.overtime50Pay;
      overtime100Pay += calc.overtime100Pay;
      nightAddPay += calc.nightAddPay;
      totalEstimatedPay += calc.estimatedPay;
      return Object.assign({}, p, { calc });
    });

    const initialBank = Number(cfg.initialBankMinutes) || 0;
    const accumulatedBankMinutes = cfg.regime === 'autonomo_hora'
      ? monthBankDeltaMinutes
      : initialBank + monthBankDeltaMinutes;

    return {
      ym: ym || currentYM(),
      daysWorked,
      absences,
      sundaysHolidays,
      totalWorkedMinutes,
      totalEffectiveMinutes,
      totalBreakMinutes,
      totalNightClockMinutes,
      totalNightComputedMinutes,
      totalNightBonusMinutes,
      totalExtra50Minutes,
      totalExtra100Minutes,
      totalDeficitMinutes,
      initialBankMinutes: initialBank,
      monthBankDeltaMinutes,
      accumulatedBankMinutes,
      regularPay,
      overtime50Pay,
      overtime100Pay,
      nightAddPay,
      totalEstimatedPay,
      rows
    };
  }

  function getNextTapStep(punch) {
    if (!punch || !punch.inTime) {
      return { field: 'inTime', label: 'Registrar Entrada', short: 'Entrada', state: 'idle' };
    }
    if (!punch.breakStart && !punch.outTime) {
      return { field: 'breakStart', label: 'Iniciar Intervalo', short: 'Início Int.', state: 'working' };
    }
    if (punch.breakStart && !punch.breakEnd && !punch.outTime) {
      return { field: 'breakEnd', label: 'Voltar do Intervalo', short: 'Fim Int.', state: 'on_break' };
    }
    if (!punch.outTime) {
      return { field: 'outTime', label: 'Registrar Saída', short: 'Saída', state: 'working' };
    }
    return { field: 'done', label: 'Expediente Encerrado', short: 'Concluído', state: 'finished' };
  }

  function computeLiveElapsed(punch, nowDate) {
    const now = nowDate instanceof Date ? nowDate : new Date();
    const nowSec = now.getHours() * 3600 + now.getMinutes() * 60 + now.getSeconds();
    if (!punch || !punch.inTime) {
      return { workedSeconds: 0, breakSeconds: 0, state: 'idle', statusLabel: 'Aguardando entrada' };
    }
    const inMin = parseTimeToMinutes(punch.inTime);
    if (inMin === null) {
      return { workedSeconds: 0, breakSeconds: 0, state: 'idle', statusLabel: 'Aguardando entrada' };
    }
    const inSec = inMin * 60;
    const bsMin = parseTimeToMinutes(punch.breakStart);
    const beMin = parseTimeToMinutes(punch.breakEnd);
    const outMin = parseTimeToMinutes(punch.outTime);

    if (outMin !== null) {
      const built = buildWorkSegments(punch.inTime, punch.breakStart, punch.breakEnd, punch.outTime);
      let mins = 0;
      for (let i = 0; i < built.segments.length; i++) {
        mins += (built.segments[i][1] - built.segments[i][0]);
      }
      return {
        workedSeconds: mins * 60,
        breakSeconds: built.breakMinutes * 60,
        state: 'finished',
        statusLabel: 'Expediente encerrado'
      };
    }

    let curSec = nowSec;
    if (curSec < inSec) curSec += 86400;

    if (bsMin !== null && beMin === null) {
      let bsSec = bsMin * 60;
      if (bsSec < inSec) bsSec += 86400;
      return {
        workedSeconds: Math.max(0, bsSec - inSec),
        breakSeconds: Math.max(0, curSec - bsSec),
        state: 'on_break',
        statusLabel: 'Em intervalo'
      };
    }

    if (bsMin !== null && beMin !== null) {
      let bsSec = bsMin * 60;
      let beSec = beMin * 60;
      if (bsSec < inSec) bsSec += 86400;
      if (beSec <= bsSec) beSec += 86400;
      const breakSec = Math.max(0, beSec - bsSec);
      return {
        workedSeconds: Math.max(0, (curSec - inSec) - breakSec),
        breakSeconds: breakSec,
        state: 'working',
        statusLabel: 'Em expediente (pós-intervalo)'
      };
    }

    return {
      workedSeconds: Math.max(0, curSec - inSec),
      breakSeconds: 0,
      state: 'working',
      statusLabel: 'Em expediente'
    };
  }

  // SHA-256 puro FIPS 180-4 (síncrono, funciona em HTTP local e Canvas sandbox)
  const SHA256_K = [
    0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
    0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
    0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
    0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
    0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
    0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
    0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
    0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2
  ];

  function utf8ToBytes(str) {
    const out = [];
    for (let i = 0; i < str.length; i++) {
      let c = str.charCodeAt(i);
      if (c < 0x80) {
        out.push(c);
      } else if (c < 0x800) {
        out.push(0xc0 | (c >> 6), 0x80 | (c & 0x3f));
      } else if ((c & 0xfc00) === 0xd800 && i + 1 < str.length && (str.charCodeAt(i + 1) & 0xfc00) === 0xdc00) {
        c = 0x10000 + ((c & 0x3ff) << 10) + (str.charCodeAt(++i) & 0x3ff);
        out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 0x3f), 0x80 | ((c >> 6) & 0x3f), 0x80 | (c & 0x3f));
      } else {
        out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 0x3f), 0x80 | (c & 0x3f));
      }
    }
    return out;
  }

  function sha256HexSync(str) {
    const bytes = utf8ToBytes(String(str));
    const bitLen = bytes.length * 8;
    bytes.push(0x80);
    while ((bytes.length % 64) !== 56) bytes.push(0);
    const hi = Math.floor(bitLen / 0x100000000);
    const lo = bitLen >>> 0;
    bytes.push(
      (hi >>> 24) & 0xff, (hi >>> 16) & 0xff, (hi >>> 8) & 0xff, hi & 0xff,
      (lo >>> 24) & 0xff, (lo >>> 16) & 0xff, (lo >>> 8) & 0xff, lo & 0xff
    );

    let h0 = 0x6a09e667, h1 = 0xbb67ae85, h2 = 0x3c6ef372, h3 = 0xa54ff53a;
    let h4 = 0x510e527f, h5 = 0x9b05688c, h6 = 0x1f83d9ab, h7 = 0x5be0cd19;
    const w = new Uint32Array(64);

    for (let i = 0; i < bytes.length; i += 64) {
      for (let j = 0; j < 16; j++) {
        w[j] = ((bytes[i + j * 4] << 24) | (bytes[i + j * 4 + 1] << 16) | (bytes[i + j * 4 + 2] << 8) | bytes[i + j * 4 + 3]) >>> 0;
      }
      for (let j = 16; j < 64; j++) {
        const s0 = ((w[j - 15] >>> 7) | (w[j - 15] << 25)) ^ ((w[j - 15] >>> 18) | (w[j - 15] << 14)) ^ (w[j - 15] >>> 3);
        const s1 = ((w[j - 2] >>> 17) | (w[j - 2] << 15)) ^ ((w[j - 2] >>> 19) | (w[j - 2] << 13)) ^ (w[j - 2] >>> 10);
        w[j] = (w[j - 16] + s0 + w[j - 7] + s1) >>> 0;
      }
      let a = h0, b = h1, c = h2, d = h3, e = h4, f = h5, g = h6, h = h7;
      for (let j = 0; j < 64; j++) {
        const S1 = ((e >>> 6) | (e << 26)) ^ ((e >>> 11) | (e << 21)) ^ ((e >>> 25) | (e << 7));
        const ch = (e & f) ^ ((~e) & g);
        const t1 = (h + S1 + ch + SHA256_K[j] + w[j]) >>> 0;
        const S0 = ((a >>> 2) | (a << 30)) ^ ((a >>> 13) | (a << 19)) ^ ((a >>> 22) | (a << 10));
        const maj = (a & b) ^ (a & c) ^ (b & c);
        const t2 = (S0 + maj) >>> 0;
        h = g; g = f; f = e; e = (d + t1) >>> 0;
        d = c; c = b; b = a; a = (t1 + t2) >>> 0;
      }
      h0 = (h0 + a) >>> 0; h1 = (h1 + b) >>> 0; h2 = (h2 + c) >>> 0; h3 = (h3 + d) >>> 0;
      h4 = (h4 + e) >>> 0; h5 = (h5 + f) >>> 0; h6 = (h6 + g) >>> 0; h7 = (h7 + h) >>> 0;
    }

    return [h0, h1, h2, h3, h4, h5, h6, h7].map((v) => v.toString(16).padStart(8, '0')).join('');
  }

  function computeMirrorHash(ym, config, summary) {
    const payload = {
      app: 'studio-ponto',
      v: ENGINE_VERSION,
      ym: ym,
      regime: (config && config.regime) || '5x2',
      workerName: (config && config.workerName) || '',
      employerName: (config && config.employerName) || '',
      totalWorkedMinutes: summary.totalWorkedMinutes,
      totalNightComputedMinutes: summary.totalNightComputedMinutes,
      totalExtra50Minutes: summary.totalExtra50Minutes,
      totalExtra100Minutes: summary.totalExtra100Minutes,
      accumulatedBankMinutes: summary.accumulatedBankMinutes,
      rows: (summary.rows || []).map((r) => [
        r.date, r.dayType || 'normal', r.inTime || '', r.breakStart || '', r.breakEnd || '', r.outTime || '', r.note || ''
      ])
    };
    return sha256HexSync(JSON.stringify(payload));
  }

  function csvEscape(val) {
    const s = String(val == null ? '' : val).replace(/"/g, '""');
    return '"' + s + '"';
  }

  function dayTypeLabel(dt) {
    if (dt === 'sunday_holiday') return 'Dom/Feriado';
    if (dt === 'absence') return 'Falta';
    if (dt === 'off') return 'Folga/Atestado';
    return 'Normal';
  }

  function buildMonthlyCSV(ym, config, summary) {
    const header = [
      'Data', 'Dia', 'Tipo', 'Entrada', 'Inicio Intervalo', 'Fim Intervalo', 'Saida',
      'Trabalhado (HH:MM)', 'Trabalhado (Decimal)', 'Noturno 52m30s (HH:MM)',
      'HE 50% (HH:MM)', 'HE 100% (HH:MM)', 'Saldo Banco (HH:MM)', 'Valor Estimado (R$)', 'Obra / Observacao'
    ];
    const lines = [header.map(csvEscape).join(';')];
    (summary.rows || []).forEach((r) => {
      const c = r.calc;
      lines.push([
        formatDateBR(r.date),
        weekdayShortBR(r.date),
        dayTypeLabel(r.dayType),
        r.inTime || '',
        r.breakStart || '',
        r.breakEnd || '',
        r.outTime || '',
        minutesToHHMM(c.workedMinutes),
        minutesToDecimalBR(c.workedMinutes),
        minutesToHHMM(c.nightComputedMinutes),
        minutesToHHMM(c.extra50Minutes),
        minutesToHHMM(c.extra100Minutes),
        minutesToHHMM(c.bankDeltaMinutes, true),
        c.estimatedPay.toFixed(2).replace('.', ','),
        r.note || ''
      ].map(csvEscape).join(';'));
    });

    lines.push([
      'TOTAIS ' + ym,
      summary.daysWorked + ' dias',
      (REGIMES[config.regime] && REGIMES[config.regime].shortLabel) || config.regime,
      '', '', '', '',
      minutesToHHMM(summary.totalWorkedMinutes),
      minutesToDecimalBR(summary.totalWorkedMinutes),
      minutesToHHMM(summary.totalNightComputedMinutes),
      minutesToHHMM(summary.totalExtra50Minutes),
      minutesToHHMM(summary.totalExtra100Minutes),
      minutesToHHMM(summary.accumulatedBankMinutes, true),
      summary.totalEstimatedPay.toFixed(2).replace('.', ','),
      'SHA-256: ' + computeMirrorHash(ym, config, summary).slice(0, 16)
    ].map(csvEscape).join(';'));

    return '\uFEFF' + lines.join('\r\n');
  }

  // ===== Gerador PDF 1.4 Nativo Client-Side (Zero dependências, WinAnsi PT-BR) =====
  function toPdfText(str) {
    const s = String(str == null ? '' : str);
    let out = '';
    for (let i = 0; i < s.length; i++) {
      let code = s.charCodeAt(i);
      if (code === 0x2022) code = 0x95; // • bullet WinAnsi
      else if (code === 0x2013) code = 0x96; // – en-dash
      else if (code === 0x2014) code = 0x97; // — em-dash
      else if (code > 255) code = 63; // ?
      const ch = String.fromCharCode(code);
      if (ch === '\\' || ch === '(' || ch === ')') {
        out += '\\' + ch;
      } else if (code < 32 || code > 126) {
        out += '\\' + code.toString(8).padStart(3, '0');
      } else {
        out += ch;
      }
    }
    return '(' + out + ')';
  }

  function truncateStr(s, maxLen) {
    const str = String(s == null ? '' : s);
    return str.length > maxLen ? str.slice(0, maxLen - 1) + '.' : str;
  }

  function buildMonthlyPDF(opts) {
    const mode = (opts && opts.mode) || 'filled'; // 'filled' | 'blank'
    const ym = (opts && opts.ym) || currentYM();
    const config = Object.assign({}, DEFAULT_CONFIG, (opts && opts.config) || {});
    const summary = (opts && opts.summary) || calculateMonthSummary([], config, ym);
    const mirrorHash = (opts && opts.mirrorHash) || computeMirrorHash(ym, config, summary);
    const shareUrl = (opts && opts.shareUrl) || '';

    const pageW = 595.28;
    const pageH = 841.89;
    const marginX = 36;
    const contentW = pageW - marginX * 2;
    const regimeObj = REGIMES[config.regime] || REGIMES['5x2'];

    const pagesStreams = [];

    function drawHeader(cmds, titleText, subtitleText) {
      // Gold accent squircle + Title
      cmds.push('0.980 0.800 0.082 rg');
      cmds.push(marginX + ' ' + (pageH - 54) + ' 22 22 re f');
      cmds.push('0.067 0.094 0.153 rg');
      cmds.push('BT /F2 13 Tf ' + (marginX + 30) + ' ' + (pageH - 42) + ' Td ' + toPdfText('Studio Ponto') + ' Tj ET');
      cmds.push('0.294 0.333 0.388 rg');
      cmds.push('BT /F1 8.5 Tf ' + (marginX + 30) + ' ' + (pageH - 53) + ' Td ' + toPdfText(subtitleText) + ' Tj ET');
      // Right title
      cmds.push('0.067 0.094 0.153 rg');
      cmds.push('BT /F2 11 Tf ' + (pageW - marginX - 180) + ' ' + (pageH - 42) + ' Td ' + toPdfText(titleText) + ' Tj ET');
      cmds.push('0.294 0.333 0.388 rg');
      cmds.push('BT /F1 8.5 Tf ' + (pageW - marginX - 180) + ' ' + (pageH - 53) + ' Td ' + toPdfText('Referencia: ' + formatMonthLabel(ym)) + ' Tj ET');
      // Divider line
      cmds.push('0.898 0.906 0.922 RG 0.8 w');
      cmds.push(marginX + ' ' + (pageH - 64) + ' m ' + (pageW - marginX) + ' ' + (pageH - 64) + ' l S');

      // Info box
      cmds.push('0.953 0.957 0.965 rg');
      cmds.push(marginX + ' ' + (pageH - 104) + ' ' + contentW + ' 32 re f');
      cmds.push('0.898 0.906 0.922 RG 0.6 w');
      cmds.push(marginX + ' ' + (pageH - 104) + ' ' + contentW + ' 32 re S');
      cmds.push('0.067 0.094 0.153 rg');
      const wName = config.workerName || '________________________________';
      const eName = config.employerName || '________________________________';
      cmds.push('BT /F2 8 Tf ' + (marginX + 8) + ' ' + (pageH - 85) + ' Td ' + toPdfText('Colaborador: ' + truncateStr(wName, 36)) + ' Tj ET');
      cmds.push('BT /F1 8 Tf ' + (marginX + 265) + ' ' + (pageH - 85) + ' Td ' + toPdfText('Empresa/Cliente: ' + truncateStr(eName, 34)) + ' Tj ET');
      cmds.push('BT /F1 8 Tf ' + (marginX + 8) + ' ' + (pageH - 98) + ' Td ' + toPdfText('Escala: ' + regimeObj.label + '  |  Meta: ' + (config.dailyMinutesTarget ? minutesToHHMM(config.dailyMinutesTarget) + '/dia' : 'Livre')) + ' Tj ET');
      cmds.push('BT /F1 8 Tf ' + (marginX + 265) + ' ' + (pageH - 98) + ' Td ' + toPdfText('Noturno: 22h-05h (52m30s ' + (config.nightReductionEnabled !== false ? 'ativo' : 'off') + ')') + ' Tj ET');
    }

    function drawFooter(cmds, pageIdx, totalPages) {
      cmds.push('0.898 0.906 0.922 RG 0.6 w');
      cmds.push(marginX + ' 34 m ' + (pageW - marginX) + ' 34 l S');
      cmds.push('0.420 0.447 0.502 rg');
      cmds.push('BT /F1 7.5 Tf ' + marginX + ' 22 Td ' + toPdfText('© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT') + ' Tj ET');
      cmds.push('BT /F1 7.5 Tf ' + (pageW - marginX - 64) + ' 22 Td ' + toPdfText('Página ' + pageIdx + ' de ' + totalPages) + ' Tj ET');
    }

    if (mode === 'blank') {
      const daysCount = getDaysInMonth(ym);
      const cmds = [];
      drawHeader(cmds, 'FOLHA DE PONTO EM BRANCO', 'Registro Manual Mensal • Kraften V5');
      let y = pageH - 122;
      // Table Header
      cmds.push('0.067 0.094 0.153 rg');
      cmds.push(marginX + ' ' + (y - 16) + ' ' + contentW + ' 18 re f');
      cmds.push('1 1 1 rg');
      const cols = [
        [marginX + 6, 'Data'],
        [marginX + 62, 'Dia'],
        [marginX + 100, 'Entrada'],
        [marginX + 165, 'Int. Inicio'],
        [marginX + 235, 'Int. Fim'],
        [marginX + 300, 'Saida'],
        [marginX + 365, 'Total'],
        [marginX + 425, 'Rubrica / Obs.']
      ];
      cols.forEach((c) => {
        cmds.push('BT /F2 7.5 Tf ' + c[0] + ' ' + (y - 10) + ' Td ' + toPdfText(c[1]) + ' Tj ET');
      });
      y -= 16;

      const rowH = 17.2;
      for (let d = 1; d <= daysCount; d++) {
        const iso = ym + '-' + pad2(d);
        const wd = weekdayShortBR(iso);
        const isWknd = (wd === 'Dom' || wd === 'Sáb');
        if (isWknd) {
          cmds.push('0.965 0.969 0.976 rg');
          cmds.push(marginX + ' ' + (y - rowH) + ' ' + contentW + ' ' + rowH + ' re f');
        }
        cmds.push('0.898 0.906 0.922 RG 0.4 w');
        cmds.push(marginX + ' ' + (y - rowH) + ' ' + contentW + ' ' + rowH + ' re S');
        cmds.push('0.067 0.094 0.153 rg');
        cmds.push('BT /F1 7.5 Tf ' + (marginX + 6) + ' ' + (y - 11.5) + ' Td ' + toPdfText(formatDateBR(iso)) + ' Tj ET');
        cmds.push('BT /F1 7.5 Tf ' + (marginX + 62) + ' ' + (y - 11.5) + ' Td ' + toPdfText(wd) + ' Tj ET');
        y -= rowH;
      }

      // Signature block
      const sigY = Math.max(54, y - 34);
      cmds.push('0.067 0.094 0.153 RG 0.6 w');
      cmds.push((marginX + 10) + ' ' + sigY + ' m ' + (marginX + 220) + ' ' + sigY + ' l S');
      cmds.push((pageW - marginX - 220) + ' ' + sigY + ' m ' + (pageW - marginX - 10) + ' ' + sigY + ' l S');
      cmds.push('0.294 0.333 0.388 rg');
      cmds.push('BT /F1 7.5 Tf ' + (marginX + 55) + ' ' + (sigY - 11) + ' Td ' + toPdfText('Assinatura do Colaborador') + ' Tj ET');
      cmds.push('BT /F1 7.5 Tf ' + (pageW - marginX - 175) + ' ' + (sigY - 11) + ' Td ' + toPdfText('Assinatura do Empregador') + ' Tj ET');

      drawFooter(cmds, 1, 1);
      pagesStreams.push(cmds.join('\n'));
    } else {
      const rows = summary.rows || [];
      const rowsPerPage = 24;
      const totalPages = Math.max(1, Math.ceil(rows.length / rowsPerPage));

      for (let p = 0; p < totalPages; p++) {
        const cmds = [];
        drawHeader(cmds, 'ESPELHO DE PONTO MENSAL', 'Comprovante de Jornada e Banco de Horas');
        let y = pageH - 118;

        // KPI Summary Strip on page 1
        if (p === 0) {
          const boxW = (contentW - 18) / 4;
          const kpis = [
            ['Horas Trabalhadas', minutesToHHMM(summary.totalWorkedMinutes) + ' (' + minutesToDecimalBR(summary.totalWorkedMinutes) + 'h)'],
            ['Banco Acumulado', minutesToHHMM(summary.accumulatedBankMinutes, true)],
            ['Noturno (52m30s)', minutesToHHMM(summary.totalNightComputedMinutes)],
            ['Valor Estimado', formatBRL(summary.totalEstimatedPay)]
          ];
          kpis.forEach((k, idx) => {
            const bx = marginX + idx * (boxW + 6);
            cmds.push('1 1 1 rg');
            cmds.push(bx + ' ' + (y - 34) + ' ' + boxW + ' 34 re f');
            cmds.push('0.898 0.906 0.922 RG 0.6 w');
            cmds.push(bx + ' ' + (y - 34) + ' ' + boxW + ' 34 re S');
            cmds.push('0.420 0.447 0.502 rg');
            cmds.push('BT /F1 7 Tf ' + (bx + 6) + ' ' + (y - 12) + ' Td ' + toPdfText(k[0]) + ' Tj ET');
            cmds.push('0.067 0.094 0.153 rg');
            cmds.push('BT /F2 9.5 Tf ' + (bx + 6) + ' ' + (y - 26) + ' Td ' + toPdfText(k[1]) + ' Tj ET');
          });
          y -= 44;
        }

        // Table Header
        cmds.push('0.067 0.094 0.153 rg');
        cmds.push(marginX + ' ' + (y - 17) + ' ' + contentW + ' 17 re f');
        cmds.push('1 1 1 rg');
        const cols = [
          [marginX + 5, 'Data'],
          [marginX + 56, 'Dia'],
          [marginX + 82, 'Ent.'],
          [marginX + 118, 'Int.I'],
          [marginX + 154, 'Int.F'],
          [marginX + 190, 'Sai.'],
          [marginX + 228, 'Trab.'],
          [marginX + 268, 'Not.'],
          [marginX + 308, 'Banco'],
          [marginX + 354, 'Tipo / Observacao']
        ];
        cols.forEach((c) => {
          cmds.push('BT /F2 7.2 Tf ' + c[0] + ' ' + (y - 11.5) + ' Td ' + toPdfText(c[1]) + ' Tj ET');
        });
        y -= 17;

        const slice = rows.slice(p * rowsPerPage, (p + 1) * rowsPerPage);
        const rowH = 17.5;
        if (!slice.length) {
          cmds.push('0.420 0.447 0.502 rg');
          cmds.push('BT /F1 8.5 Tf ' + (marginX + 10) + ' ' + (y - 16) + ' Td ' + toPdfText('Nenhuma batida registrada neste mes.') + ' Tj ET');
          y -= 26;
        } else {
          slice.forEach((r, idx) => {
            if (idx % 2 === 1) {
              cmds.push('0.975 0.978 0.982 rg');
              cmds.push(marginX + ' ' + (y - rowH) + ' ' + contentW + ' ' + rowH + ' re f');
            }
            cmds.push('0.898 0.906 0.922 RG 0.35 w');
            cmds.push(marginX + ' ' + (y - rowH) + ' m ' + (pageW - marginX) + ' ' + (y - rowH) + ' l S');
            cmds.push('0.067 0.094 0.153 rg');
            const c = r.calc;
            const infoTxt = (r.dayType && r.dayType !== 'normal' ? '[' + dayTypeLabel(r.dayType) + '] ' : '') + (r.note || '');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 5) + ' ' + (y - 12) + ' Td ' + toPdfText(formatDateBR(r.date)) + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 56) + ' ' + (y - 12) + ' Td ' + toPdfText(weekdayShortBR(r.date)) + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 82) + ' ' + (y - 12) + ' Td ' + toPdfText(r.inTime || '--:--') + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 118) + ' ' + (y - 12) + ' Td ' + toPdfText(r.breakStart || '--:--') + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 154) + ' ' + (y - 12) + ' Td ' + toPdfText(r.breakEnd || '--:--') + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 190) + ' ' + (y - 12) + ' Td ' + toPdfText(r.outTime || '--:--') + ' Tj ET');
            cmds.push('BT /F2 7.2 Tf ' + (marginX + 228) + ' ' + (y - 12) + ' Td ' + toPdfText(minutesToHHMM(c.workedMinutes)) + ' Tj ET');
            cmds.push('BT /F1 7.2 Tf ' + (marginX + 268) + ' ' + (y - 12) + ' Td ' + toPdfText(c.nightComputedMinutes ? minutesToHHMM(c.nightComputedMinutes) : '-') + ' Tj ET');
            cmds.push('BT /F2 7.2 Tf ' + (marginX + 308) + ' ' + (y - 12) + ' Td ' + toPdfText(minutesToHHMM(c.bankDeltaMinutes, true)) + ' Tj ET');
            cmds.push('BT /F1 7.0 Tf ' + (marginX + 354) + ' ' + (y - 12) + ' Td ' + toPdfText(truncateStr(infoTxt, 32)) + ' Tj ET');
            y -= rowH;
          });
        }

        // Integrity Hash + Signatures on last page
        if (p === totalPages - 1) {
          const boxY = Math.max(94, y - 50);
          cmds.push('0.953 0.957 0.965 rg');
          cmds.push(marginX + ' ' + boxY + ' ' + contentW + ' 38 re f');
          cmds.push('0.898 0.906 0.922 RG 0.6 w');
          cmds.push(marginX + ' ' + boxY + ' ' + contentW + ' 38 re S');
          cmds.push('0.067 0.094 0.153 rg');
          cmds.push('BT /F2 7.5 Tf ' + (marginX + 8) + ' ' + (boxY + 25) + ' Td ' + toPdfText('Carimbo de Integridade SHA-256 (Espelho Mensal):') + ' Tj ET');
          cmds.push('0.294 0.333 0.388 rg');
          cmds.push('BT /F1 7.0 Tf ' + (marginX + 8) + ' ' + (boxY + 14) + ' Td ' + toPdfText(mirrorHash) + ' Tj ET');
          if (shareUrl) {
            cmds.push('BT /F1 7.0 Tf ' + (marginX + 8) + ' ' + (boxY + 4) + ' Td ' + toPdfText('Validacao Publica: ' + truncateStr(shareUrl, 86)) + ' Tj ET');
          }

          const sigY = Math.max(54, boxY - 30);
          cmds.push('0.067 0.094 0.153 RG 0.6 w');
          cmds.push((marginX + 10) + ' ' + sigY + ' m ' + (marginX + 220) + ' ' + sigY + ' l S');
          cmds.push((pageW - marginX - 220) + ' ' + sigY + ' m ' + (pageW - marginX - 10) + ' ' + sigY + ' l S');
          cmds.push('0.294 0.333 0.388 rg');
          cmds.push('BT /F1 7.5 Tf ' + (marginX + 55) + ' ' + (sigY - 11) + ' Td ' + toPdfText('Assinatura do Colaborador') + ' Tj ET');
          cmds.push('BT /F1 7.5 Tf ' + (pageW - marginX - 175) + ' ' + (sigY - 11) + ' Td ' + toPdfText('Assinatura do Empregador') + ' Tj ET');
        }

        drawFooter(cmds, p + 1, totalPages);
        pagesStreams.push(cmds.join('\n'));
      }
    }

    // Assemble PDF 1.4 objects
    const objects = [];
    objects.push('<< /Type /Catalog /Pages 2 0 R >>');
    const pageObjNums = [];
    const firstPageObj = 5;
    for (let i = 0; i < pagesStreams.length; i++) {
      pageObjNums.push(firstPageObj + i * 2);
    }
    objects.push('<< /Type /Pages /Kids [' + pageObjNums.map((n) => n + ' 0 R').join(' ') + '] /Count ' + pagesStreams.length + ' >>');
    objects.push('<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>');
    objects.push('<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>');

    for (let i = 0; i < pagesStreams.length; i++) {
      const stream = pagesStreams[i];
      const contentObjNum = firstPageObj + i * 2 + 1;
      objects.push('<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595.28 841.89] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents ' + contentObjNum + ' 0 R >>');
      objects.push('<< /Length ' + stream.length + ' >>\nstream\n' + stream + '\nendstream');
    }

    let pdf = '%PDF-1.4\n';
    const offsets = [0];
    for (let i = 0; i < objects.length; i++) {
      offsets.push(pdf.length);
      pdf += (i + 1) + ' 0 obj\n' + objects[i] + '\nendobj\n';
    }
    const xrefPos = pdf.length;
    pdf += 'xref\n0 ' + (objects.length + 1) + '\n';
    pdf += '0000000000 65535 f \n';
    for (let i = 1; i < offsets.length; i++) {
      pdf += String(offsets[i]).padStart(10, '0') + ' 00000 n \n';
    }
    pdf += 'trailer\n<< /Size ' + (objects.length + 1) + ' /Root 1 0 R >>\nstartxref\n' + xrefPos + '\n%%EOF';

    const bytes = new Uint8Array(pdf.length);
    for (let i = 0; i < pdf.length; i++) bytes[i] = pdf.charCodeAt(i) & 0xff;
    return bytes;
  }

  return {
    ENGINE_VERSION,
    REGIMES,
    DEFAULT_CONFIG,
    pad2,
    parseTimeToMinutes,
    minutesToHHMM,
    secondsToHHMMSS,
    minutesToDecimal,
    minutesToDecimalBR,
    formatBRL,
    formatDateBR,
    weekdayShortBR,
    formatMonthLabel,
    getDaysInMonth,
    todayISO,
    currentYM,
    nowHHMM,
    dayTypeLabel,
    calcNightWindowMinutes,
    buildWorkSegments,
    applyRounding,
    getTargetForDay,
    calculatePunch,
    calculateMonthSummary,
    getNextTapStep,
    computeLiveElapsed,
    sha256HexSync,
    computeMirrorHash,
    buildMonthlyCSV,
    buildMonthlyPDF
  };
});
