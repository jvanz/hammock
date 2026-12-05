#!/usr/bin/env python3
"""Soundtrack: one leitmotif re-orchestrated per era (key rises at each time jump) + SFX + VO, ducked -> build/mix.wav"""
import json, sys
import numpy as np
from scipy.io import wavfile
from synth import SR, tt, mtof, lp, hp, env, osc, noise, reverb, put, sfx

PROG = [(48, [60, 64, 67]), (43, [59, 62, 67]), (45, [57, 60, 64]), (41, [57, 60, 65])]  # C G Am F
THEME = [[76, 79, 81, 79], [74, None, 71, 74], [72, 76, 81, 79], [77, 81, 79, None]]


def kick(d=.4, f0=150, f1=45, k=30):
    t = tt(d); return np.sin(2 * np.pi * np.cumsum(f1 + (f0 - f1) * np.exp(-t * k)) / SR) * np.exp(-t * 7)


def snare(d=.25, tone=190):
    t = tt(d); return (hp(noise(len(t)), 1200) * .8 + np.sin(2 * np.pi * tone * t) * .5) * np.exp(-t * 18)


def hat(d=.05, f=7000):
    t = tt(d); return hp(noise(len(t)), f) * np.exp(-t * 80)


def voice(kind, m, d, **k):
    """A single note for the given instrument; d = gate in seconds."""
    f = mtof(m)
    if kind == 'sqlead':
        t = tt(d + .05); vib = 1 + .006 * np.sin(2 * np.pi * 6 * t) * (t > .15)
        return osc('sq', 1, np.cumsum(f * vib) / SR, .25) * env(len(t), .002, .05, .7, .05, d)
    if kind == 'sqarp':
        t = tt(d); return osc('sq', f, t, .125) * env(len(t), .001, .04, .4, .02)
    if kind == 'tribass':
        t = tt(d); return osc('tri', f, t) * env(len(t), .002, .05, .9, .02)
    if kind == 'bell':  # FM bell
        t = tt(d + .6); return np.sin(2 * np.pi * f * t + 2.2 * np.exp(-t * 4) * np.sin(2 * np.pi * f * 3.5 * t)) * np.exp(-t * 3.5)
    if kind == 'flute':
        t = tt(d + .2); vib = 1 + .005 * np.sin(2 * np.pi * 5 * t)
        x = np.sin(2 * np.pi * np.cumsum(f * vib) / SR) + .25 * np.sin(4 * np.pi * np.cumsum(f * vib) / SR)
        return (x + lp(noise(len(t)), 3000) * .05) * env(len(t), .05, .1, .8, .2, d)
    if kind == 'sawbass':
        t = tt(d); return lp(osc('saw', f, t), k.get('cut', 700)) * env(len(t), .003, .1, .7, .03)
    if kind in ('pad', 'strings', 'supersaw', 'horn'):
        det = {'pad': [-.006, 0, .006], 'strings': [-.008, -.003, .003, .008], 'supersaw': [-.012, -.007, -.003, 0, .003, .007, .012], 'horn': [-.002, .002]}[kind]
        a, r, cut = {'pad': (.3, .5, 1400), 'strings': (.6, 1.2, 1600), 'supersaw': (.005, .08, 4200), 'horn': (.12, .4, 1800)}[kind]
        t = tt(d + r); rr = np.random.default_rng(m)
        x = sum(osc('saw', f * (1 + dd), t, ph=rr.random()) for dd in det) / len(det)
        return lp(x, k.get('cut', cut)) * env(len(t), a, .2, .85, r, d)
    if kind == 'rhodes':
        t = tt(d + .8); trem = 1 + .15 * np.sin(2 * np.pi * 4.5 * t)
        return (np.sin(2 * np.pi * f * t) + .35 * np.sin(4 * np.pi * f * t) * np.exp(-t * 6) + .2 * np.sin(2 * np.pi * f * 7 * t) * np.exp(-t * 20)) * np.exp(-t * 1.6) * trem
    if kind == 'pluck':
        t = tt(d + .5); return lp(osc('saw', f, t), 2500) * np.exp(-t * 9)
    if kind == 'sub':
        t = tt(d); return np.sin(2 * np.pi * f * t) * env(len(t), .01, .1, .9, .05)
    raise KeyError(kind)


def era(i, dur):
    """Music for era i (0..4), dur seconds."""
    bpm, key = [(140, 0), (116, 2), (136, 3), (96, 5), (72, 7)][i]
    q = 60 / bpm; bar = 4 * q; nb = int(np.ceil(dur / bar)) + 1
    out = np.zeros(int((dur + 4) * SR)); dr = np.zeros_like(out)
    def n(kind, m, st, d, g, **k):
        put(out, voice(kind, m + key, d, **k), st, g)
    for b in range(nb):
        t0 = b * bar; root, ch = PROG[b % 4]; th = THEME[b % 4]
        if i == 0:  # 16-bit: square lead, 12.5% arps, triangle bass, noise kit
            for s in range(16): n('sqarp', ch[s % 3] + 12, t0 + s * q / 4, q / 4, .12)
            for s in range(8): n('tribass', root - (0 if s % 2 else 12) + 12, t0 + s * q / 2, q / 2 * .9, .5)
            for s, m in enumerate(th):
                if m and b >= 2: n('sqlead', m, t0 + s * q, q * .9, .22)
            for s in range(8): put(dr, hat(.04), t0 + s * q / 2, .25)
            for s in (0, 2): put(dr, kick(.25, 120, 50, 40), t0 + s * q, .6)
            for s in (1, 3): put(dr, snare(.15), t0 + s * q, .35)
        elif i == 1:  # 32-bit: FM bells, saw bass, pad, gated snare, flute theme
            for s in range(8): n('bell', ch[(s * 2) % 3] + 12 + (12 if s % 4 == 3 else 0), t0 + s * q / 2, q / 2, .16)
            for s in range(8): n('sawbass', root + (12 if s % 2 else 0), t0 + s * q / 2, q / 2 * .8, .38, cut=900)
            for m in ch: n('pad', m, t0, bar, .1)
            for s, m in enumerate(th):
                if m and b >= 2: n('flute', m, t0 + s * q, q * .95, .2)
            for s in (0, 2.5): put(dr, kick(), t0 + s * q, .7)
            for s in (1, 3): put(dr, reverb(snare(.2), .6, .4)[:int(.8 * SR)], t0 + s * q, .4)
            for s in range(8): put(dr, hat(.03), t0 + s * q / 2 + q / 4, .15)
        elif i == 2:  # 128-bit trance: offbeat supersaw, rolling bass, 4-on-floor
            for s in range(8):
                for m in ch: n('supersaw', m + 12, t0 + s * q / 2 + q / 4, q / 4, .08)
            for s in range(4):
                for k in (1, 2, 3): n('sawbass', root + 12, t0 + s * q + k * q / 4, q / 4 * .8, .3, cut=1200)
            for s, m in enumerate(th):
                if m and b % 4 >= 2: n('supersaw', m + 12, t0 + s * q, q * .9, .07, cut=6000)
            for s in range(4): put(dr, kick(.35, 170, 48, 28), t0 + s * q, .8); put(dr, hat(.08, 6000), t0 + s * q + q / 2, .3)
            for s in (1, 3): put(dr, snare(.18, 230) * .6, t0 + s * q, .3)
        elif i == 3:  # HD chill: rhodes, plucks, sub, soft kit
            for st in (0, 1.5, 2.5):
                for m in ch: n('rhodes', m, t0 + st * q, q, .12)
            for s in range(8): n('pluck', ch[[0, 1, 2, 1, 2, 0, 1, 2][s]] + 24, t0 + s * q / 2, q / 2, .07)
            n('sub', root, t0, q * 1.5, .45); n('sub', root, t0 + 2.5 * q, q * 1.4, .4)
            for s, m in enumerate(th):
                if m and b >= 1: n('bell', m + 12, t0 + s * q, q, .07)
            put(dr, kick(.4, 110, 45, 30), t0, .6); put(dr, kick(.4, 110, 45, 30), t0 + 2.5 * q, .45)
            for s in (1, 3): put(dr, reverb(snare(.12, 300) * .5, .8, .5)[:int(SR)], t0 + s * q, .3)
        else:  # AAA: strings, cello ostinato, taikos, horn theme
            for m in ch: n('strings', m, t0, bar, .16)
            n('strings', root + 12, t0, bar, .14)
            for s in range(8): n('sawbass', root + (12 if s % 4 == 2 else 0), t0 + s * q / 2, q / 2 * .7, .25, cut=500)
            for s, m in enumerate(th):
                if m and b >= 2: n('horn', m - 12, t0 + s * q, q * .95, .2)
            for st in (0, 2.5, 3): put(dr, reverb(kick(.9, 90, 38, 12), 1.5, .35)[:int(2 * SR)], t0 + st * q, .7)
    mix = out + dr
    if i in (1, 3, 4): mix = reverb(mix, 2.2 if i == 4 else 1.4, .22 if i != 4 else .3)[:len(out)]
    return mix[:int(dur * SR)]


def main():
    tl = json.load(open('timeline.json')); total = tl['total']
    N = int((total + .5) * SR)
    music, fxb, vo = np.zeros(N), np.zeros(N), np.zeros(N)
    intro_b = 2.4
    for i, s in enumerate(tl['scenes']):
        st = intro_b if i == 0 else s['start']; d = s['end'] - st
        m = era(i, d + (0 if i == 4 else 1.0)); tm = np.arange(len(m)) / SR
        fade_at = d - 1.6 if i < 4 else d - 2.0  # duck under the warp riser
        g = np.clip(1 - (tm - fade_at) / 1.2, 0, 1) * np.clip(tm / .05, 0, 1)
        put(music, m * g, st)
    for s in tl['scenes']:
        for l in s['lines']:
            sr, x = wavfile.read(f"vo/{l['id']}.wav"); x = x.astype(np.float64) / 32768
            put(vo, x, l['start'])
    GAIN = {'warp': .5, 'boom': .7, 'bump': .3, 'land': .5, 'blip': .3, 'hit': .45, 'coin': .35, 'oneup': .35, 'whoosh': .35, 'menu': .35, 'ok': .35,
            'jump': .35, 'fanfare': .5, 'stamp': .55, 'node': .35, 'alert': .6, 'click': .5, 'glitch': .5, 'trophy': .5, 'typing': .4, 'braam': .7, 'glint': .6}
    cache = {}
    for e in json.load(open('build/sfx.json')):
        if e['name'] not in cache: cache[e['name']] = sfx(e['name'])
        put(fxb, cache[e['name']], e['t'], GAIN[e['name']])
    # duck music under voice
    a = np.abs(vo); k = int(.25 * SR)
    envv = np.convolve(a, np.ones(k) / k, 'same')
    duck = 1 - .55 * np.clip(envv / .02, 0, 1)
    duck = np.convolve(duck, np.ones(int(.15 * SR)) / int(.15 * SR), 'same')
    if vo.max() > 0: vo *= .8 / np.abs(vo).max()
    mix = vo * (tl['voice'] != 'placeholder') + music * .32 * duck + fxb * .8
    mix = np.tanh(mix) * .97
    st = np.stack([mix, mix], 1)
    wavfile.write('build/mix.wav', SR, (st * 32000).astype(np.int16))
    print(f'mix {len(mix) / SR:.1f}s peak {np.abs(mix).max():.2f}', file=sys.stderr)


if __name__ == '__main__':
    main()
