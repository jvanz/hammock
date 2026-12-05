"""Synth primitives and sound effects (numpy/scipy), 48 kHz mono float."""
import numpy as np
from scipy.signal import butter, sosfilt

SR = 48000
R = np.random.default_rng(7)


def tt(d):
    return np.arange(int(d * SR)) / SR


def mtof(m):
    return 440.0 * 2 ** ((m - 69) / 12)


def lp(x, f, order=2):
    return sosfilt(butter(order, min(f, SR / 2 - 100), 'low', fs=SR, output='sos'), x)


def hp(x, f, order=2):
    return sosfilt(butter(order, f, 'high', fs=SR, output='sos'), x)


def bp(x, lo, hi):
    return sosfilt(butter(2, [lo, hi], 'band', fs=SR, output='sos'), x)


def env(n, a=.005, d=.1, s=.6, r=.1, dur=None):
    """ADSR over n samples; dur = gate length in seconds (defaults to whole note minus release)."""
    t = np.arange(n) / SR
    g = dur if dur is not None else n / SR - r
    e = np.where(t < a, t / max(a, 1e-6), np.where(t < a + d, 1 - (1 - s) * (t - a) / max(d, 1e-6), s))
    return e * np.where(t > g, np.clip(1 - (t - g) / max(r, 1e-6), 0, 1), 1)


def osc(kind, f, t, duty=.5, ph=0.0):
    p = (t * f + ph) % 1
    if kind == 'sq': return np.where(p < duty, 1.0, -1.0)
    if kind == 'tri': return 4 * np.abs(p - .5) - 1
    if kind == 'saw': return 2 * p - 1
    return np.sin(2 * np.pi * p)


def noise(n):
    return R.uniform(-1, 1, n)


def reverb(x, secs=1.6, wet=.25, tone=5000):
    n = int(secs * SR)
    ir = noise(n) * np.exp(-np.arange(n) / SR * (6.9 / secs))
    ir = lp(ir, tone)
    ir /= np.sqrt((ir ** 2).sum())
    L = len(x) + n
    y = np.fft.irfft(np.fft.rfft(x, L) * np.fft.rfft(ir, L), L)
    out = np.zeros(len(x) + n); out[:len(x)] += x * (1 - wet); out += y * wet * 3
    return out


def put(buf, x, t, g=1.0):
    i = int(t * SR)
    if i < 0: x, i = x[-i:], 0
    j = min(len(buf), i + len(x))
    if j > i: buf[i:j] += x[:j - i] * g


# ---------------------------------------------------------------- sound effects
def sweep(f0, f1, d, kind='sq', duty=.5):
    t = tt(d); f = f0 * (f1 / f0) ** (t / d)
    ph = np.cumsum(f) / SR
    return osc(kind, 1, ph, duty)


def sfx(name):
    if name == 'warp':  # 1.7s riser
        d = 1.7; t = tt(d); n = noise(len(t))
        x = np.zeros(len(t))
        for k in range(8):  # rising filtered noise
            seg = slice(int(k / 8 * len(t)), int((k + 1) / 8 * len(t)))
            x[seg] = bp(n, 300 + k * 500, 900 + k * 900)[seg]
        x = x * (t / d) ** 1.5 * 1.4 + sweep(120, 1800, d, 'saw') * (t / d) ** 2 * .25
        return x
    if name == 'boom':
        d = 2.0; t = tt(d)
        body = np.sin(2 * np.pi * np.cumsum(30 + 70 * np.exp(-t * 6)) / SR) * np.exp(-t * 2.2)
        crack = hp(noise(len(t)), 800) * np.exp(-t * 14) * .6
        return reverb(body * 1.2 + crack, 2.0, .3)[:len(t) * 2]
    if name == 'bump':
        return sweep(420, 160, .07, 'sq', .5) * env(int(.07 * SR), .001, .05, .3, .02) * .5
    if name == 'land':
        d = .25; t = tt(d); return (np.sin(2 * np.pi * np.cumsum(60 + 120 * np.exp(-t * 30)) / SR) + lp(noise(len(t)), 900) * .5) * np.exp(-t * 12)
    if name == 'blip':
        return osc('sq', 880, tt(.08), .25) * env(int(.08 * SR), .001, .06, .2, .02) * .6
    if name == 'hit':
        d = .22; t = tt(d); return (lp(noise(len(t)), 3000) * .7 + osc('sq', 110, t) * .5) * np.exp(-t * 14)
    if name == 'coin':
        a = osc('sq', 988, tt(.07), .5); b = osc('sq', 1319, tt(.35), .5) * np.exp(-tt(.35) * 8)
        return np.concatenate([a, b]) * .45
    if name == 'oneup':
        return np.concatenate([osc('sq', mtof(m), tt(.07), .25) for m in [76, 79, 88, 84, 86, 91]]) * .4
    if name == 'whoosh':
        d = .6; t = tt(d); n = noise(len(t)); e = np.sin(np.pi * t / d) ** 2
        return (bp(n, 400, 1600) * (1 - t / d) + bp(n, 1500, 5000) * (t / d)) * e * 1.2
    if name == 'menu':
        t = tt(.06); return np.sin(2 * np.pi * 1250 * t + 2 * np.sin(2 * np.pi * 2500 * t)) * np.exp(-t * 50) * .5
    if name == 'ok':
        return np.concatenate([np.sin(2 * np.pi * f * tt(.09)) * np.exp(-tt(.09) * 20) for f in (880, 1320)]) * .5
    if name == 'jump':
        return sweep(300, 1100, .16, 'sq', .25) * env(int(.16 * SR), .001, .12, .3, .03) * .35
    if name == 'fanfare':
        out = np.zeros(int(1.4 * SR))
        seq = [(0, 72, .1), (.12, 72, .1), (.24, 72, .1), (.36, 79, .5)]
        for st, m, d in seq:
            t = tt(d + .4); f = mtof(m)
            v = sum(osc('saw', f * (1 + .004 * k), t) for k in (-1, 0, 1)) / 3
            put(out, lp(v, 3000) * env(len(t), .01, .1, .7, .3, d), st, .45)
        return reverb(out, 1.2, .25)
    if name == 'stamp':
        d = .3; t = tt(d); return (np.sin(2 * np.pi * np.cumsum(50 + 90 * np.exp(-t * 25)) / SR) * 1.1 + hp(noise(len(t)), 2000) * np.exp(-t * 40)) * np.exp(-t * 9)
    if name == 'node':
        t = tt(.18); return (np.sin(2 * np.pi * 1760 * t) + .5 * np.sin(2 * np.pi * 2637 * t)) * np.exp(-t * 22) * .35
    if name == 'alert':  # stealth-game "!"
        d = .5; t = tt(d)
        x = np.concatenate([osc('saw', mtof(88), tt(.06)), osc('saw', mtof(93), tt(.44))]) * env(int(d * SR), .002, .3, .4, .2)
        return reverb(lp(x, 6000) * .6, 1.0, .3)
    if name == 'click':
        t = tt(.03); return hp(noise(len(t)), 3000) * np.exp(-t * 200) * .8
    if name == 'glitch':
        d = .45; t = tt(d); x = np.round(noise(len(t)) * 3) / 3 * (np.sin(t * 90) > 0)
        return lp(x, 6000) * np.exp(-t * 4) * .4
    if name == 'trophy':
        d = 1.0; t = tt(d)
        x = (np.sin(2 * np.pi * 1568 * t) + .6 * np.sin(2 * np.pi * 2349 * t) + .3 * np.sin(2 * np.pi * 3136 * t)) * np.exp(-t * 5)
        return reverb(x * .3, 1.2, .3)
    if name == 'typing':
        out = np.zeros(int(1.3 * SR))
        for i in range(26):
            c = hp(noise(int(.012 * SR)), 2500) * np.exp(-tt(.012) * 300) * (.3 + .2 * R.random())
            put(out, c, i * .045 + R.random() * .01)
        return out
    if name == 'braam':
        d = 3.0; t = tt(d); e = np.minimum(t / .08, 1) * np.exp(-t * .9)
        x = sum(osc('saw', f * (1 + k * .003), t) for f in (55, 110, 82.4) for k in (-1, 1))
        x = np.tanh(lp(x, 900) * 1.5) * e + np.sin(2 * np.pi * 41 * t) * e
        return reverb(x * .5, 2.5, .3)
    if name == 'glint':
        d = .8; t = tt(d); x = np.sin(2 * np.pi * np.cumsum(3000 + 4000 * t / d) / SR) * np.sin(np.pi * t / d) ** 2
        return reverb(x * .18, 1.5, .4)
    raise KeyError(name)
