#!/usr/bin/env python3
"""Voice candidates: premade ElevenLabs voices steered with eleven_v3 audio tags -> voices/<n>_<concept>_<voice>.mp3"""
import json, os, urllib.request

KEY = os.environ["ELEVENLABS_API_KEY"]
VOICES = {"george": "JBFqnCBsd6RMkjVDRZzb", "brian": "nPczCjzI2devNBz1zQrb", "bill": "pqHfZKP75CvOlQylNhV4",
          "callum": "N2lVS1w4EtoT3dr4eOWO", "daniel": "onwK4e9ZLuTAKqWW03F9", "roger": "CwhRBWXzGAHq8TQ4Fs17"}
SAMPLE = ("Great Scott! Maintaining a slow-moving open source project is death by a thousand dependency bumps. "
          "So we built Project Hammock. Agents do the gruntwork. Maintainers chill. "
          "Chores? Where we're going, we don't need chores. Happy chilling!")
# (concept, voice, tag prefix)
CANDIDATES = [
    ("italian", "george", "[slight Italian accent][warm, wry]"),
    ("italian", "brian", "[slight Italian accent][warm, wry]"),
    ("italian", "bill", "[slight Italian accent][warm, wry]"),
    ("trailer", "callum", "[slight Italian accent][dramatic movie trailer voice]"),
    ("professor", "daniel", "[slight Italian accent][excited, theatrical]"),
    ("latenight", "roger", "[slight Italian accent][relaxed, smooth late-night radio host]"),
]

os.makedirs("voices", exist_ok=True)
for i, (concept, v, tag) in enumerate(CANDIDATES, 1):
    fn = f"voices/{i}_{concept}_{v}.mp3"
    body = {"text": f"{tag} {SAMPLE}", "model_id": "eleven_v3"}
    req = urllib.request.Request(f"https://api.elevenlabs.io/v1/text-to-speech/{VOICES[v]}?output_format=mp3_44100_128",
                                 data=json.dumps(body).encode(), headers={"xi-api-key": KEY, "Content-Type": "application/json"})
    open(fn, "wb").write(urllib.request.urlopen(req, timeout=180).read())
    print(fn)
