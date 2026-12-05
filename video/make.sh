#!/bin/sh
# Build the Hack Week video: VO -> frames -> soundtrack -> mux.
# ELEVENLABS_API_KEY / ELEVENLABS_VOICE select the real voice; without them a placeholder tone keeps timings.
set -e
cd "$(dirname "$0")"
export UV_CACHE_DIR="$PWD/.uvcache" npm_config_cache="$PWD/.npmcache"
PY="uv run -q --no-project --with numpy --with scipy python"
python3 tts.py
node render.mjs "$@"
$PY audio.py
ls build/s?.mp4 | sed "s/^build\//file '/; s/$/'/" > build/concat.txt
ffmpeg -v error -y -f concat -safe 0 -i build/concat.txt -i build/mix.wav -c:v copy -c:a aac -b:a 192k -shortest -movflags +faststart hammock_hackweek26.mp4
ffprobe -v error -show_entries format=duration -of csv=p=0 hammock_hackweek26.mp4
