#!/usr/bin/env python3
"""Voice-over: script.json -> vo/<id>.wav + timeline.json (line and word timings).

Uses ElevenLabs (with-timestamps) when ELEVENLABS_API_KEY is set, else a quiet tone of estimated length as a timing placeholder.
Responses are cached in vo/cache so re-runs cost no credits.
"""
import array, base64, hashlib, json, os, re, subprocess, sys, urllib.request, wave

KEY = os.environ.get("ELEVENLABS_API_KEY")
VOICE = os.environ.get("ELEVENLABS_VOICE", "CwhRBWXzGAHq8TQ4Fs17")  # Roger
MODEL = os.environ.get("ELEVENLABS_MODEL", "eleven_v3")
SETTINGS = {"stability": 0.5}
TAG = "[slight Italian accent][relaxed, smooth late-night radio host]"

os.makedirs("vo/cache", exist_ok=True)
script = json.load(open("script.json"))


def eleven(text, tag):
    """Returns (mp3, [(char, start)] for `text` only, without the tag prefix)."""
    body = {"text": f"{TAG}{tag} {text}", "model_id": MODEL, "voice_settings": SETTINGS}
    h = hashlib.sha1(json.dumps([VOICE, body], sort_keys=True).encode()).hexdigest()[:16]
    path = f"vo/cache/{h}.json"
    if not os.path.exists(path):
        req = urllib.request.Request(
            f"https://api.elevenlabs.io/v1/text-to-speech/{VOICE}/with-timestamps?output_format=mp3_44100_128",
            data=json.dumps(body).encode(), headers={"xi-api-key": KEY, "Content-Type": "application/json"})
        open(path, "w").write(urllib.request.urlopen(req).read().decode())
    r = json.load(open(path))
    open(path[:-5] + ".mp3", "wb").write(base64.b64decode(r["audio_base64"]))
    a = r["alignment"]
    chars = list(zip(a["characters"], a["character_start_times_seconds"]))
    return path[:-5] + ".mp3", chars[len(body["text"]) - len(text):]


def silence(text):
    path = "vo/cache/silence-" + hashlib.sha1(text.encode()).hexdigest()[:16] + ".wav"
    dur = len(text.split()) / 2.6  # ~155 wpm
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "sine=f=220:d=%.2f" % dur, "-af", "volume=0.3", path], check=True)
    return path, None


def onset(src, db=-40):
    """Seconds until the voice first rises above `db`, skipping the decoder's 30 ms start click.
    eleven_v3 alignment starts each line up to 0.3 s late, so cutting at its first char clips the first word."""
    pcm = array.array("h", subprocess.run(["ffmpeg", "-v", "error", "-i", src, "-f", "s16le", "-ac", "1", "-ar", "16000", "-"],
                                          capture_output=True, check=True).stdout)
    lim = 32768 * 10 ** (db / 20)
    return next((i for i in range(480, len(pcm)) if abs(pcm[i]) > lim), 0) / 16000


def to_wav(src, dst, start):
    # cut the lead-in just before the voice starts and trim trailing silence, so gaps are controlled by script.json
    af = "areverse,silenceremove=start_periods=1:start_threshold=-45dB,areverse,afade=t=in:d=0.03"
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-ss", str(start), "-i", src, "-af", af, "-ar", "48000", "-ac", "1", dst], check=True)
    with wave.open(dst) as w:
        return w.getnframes() / w.getframerate()


def words(text, chars, dur):
    out = []
    for m in re.finditer(r"[\w'.-]+", text):
        if chars:
            # anchor the first word where the clip starts, not at its (late) alignment stamp
            t = chars[m.start()][1] - chars[0][1] + 0.04 if m.start() < len(chars) else dur
        else:
            t = dur * m.start() / len(text)
        out.append({"w": m.group(0).strip(".'"), "t": round(t, 3)})
    return out


t = 0.0
timeline = {"scenes": [], "voice": "elevenlabs" if KEY else "placeholder"}
for s in script["scenes"]:
    sc = {"id": s["id"], "start": round(t, 3), "lines": []}
    t += s["pre"]
    for l in s["lines"]:
        src, chars = eleven(l["say"], l.get("tag", "")) if KEY else silence(l["say"])
        start = max(0.0, onset(src) - 0.04) if chars else 0.0
        dur = to_wav(src, f"vo/{l['id']}.wav", start)
        sc["lines"].append({"id": l["id"], "start": round(t, 3), "end": round(t + dur, 3), "text": l["say"],
                            "words": [{"w": w["w"], "t": round(t + w["t"], 3)} for w in words(l["say"], chars, dur)]})
        t += dur + l.get("gap", script["gap"])
    t += s["post"] - script["gap"]
    sc["end"] = round(t, 3)
    timeline["scenes"].append(sc)
timeline["total"] = round(t, 3)
json.dump(timeline, open("timeline.json", "w"), indent=1)
print(f"{timeline['voice']}: total {t:.1f}s", *[f"{s['id']} {s['end'] - s['start']:.1f}s" for s in timeline["scenes"]], file=sys.stderr)
