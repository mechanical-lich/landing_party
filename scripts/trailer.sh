#!/bin/sh
# trailer.sh JOBS [SHOT...] : record the trailer shots in vmtest/trailer/
# (make trailer). Each shot is a vmtest script played with -record, so every
# frame lands in vmtest/out/<shot>/trailer/rec/NNNNNN.png at 60 fps (a
# script's record op pauses the recording for setup and sets time-lapse
# stretches). With ffmpeg on the PATH each shot is encoded to
# vmtest/out/trailer/<shot>.mp4 and the shots, in file order, are joined
# into vmtest/out/trailer/trailer.mp4. Titles and music go on in an editor.
#
# Fixed seeds: the same build records the same footage every time.
set -e
jobs=$1
shift
if [ $# -eq 0 ]; then
	set -- vmtest/trailer/*.jsonl
fi
out=vmtest/out/trailer
mkdir -p "$out"

if ! go tool vmtest run -h 2>&1 | grep -q -- -record; then
	echo "trailer: this module's vmtest has no -record flag; it needs an mlge with it (see docs/developer/vmtest.md, \"Recording a trailer\")" >&2
	exit 1
fi
go build -o /dev/null -tags ebitenginevmguest ./cmd/game

printf '%s\n' "$@" | xargs -P "$jobs" -n 1 sh -c '
	log="$1/$(basename "$2" .jsonl).log"
	if go tool vmtest run -record -label trailer "$2" > "$log" 2>&1; then
		tail -1 "$log"
	else
		echo "--- $(basename "$2" .jsonl) failed:"; tail -20 "$log"; exit 1
	fi' sh "$out"

if ! command -v ffmpeg > /dev/null; then
	echo "trailer: frames recorded; install ffmpeg (brew install ffmpeg) to encode them"
	exit 0
fi
for s in "$@"; do
	name=$(sed -n '1s/.*"name":"\([^"]*\)".*/\1/p' "$s")
	ffmpeg -loglevel error -y -framerate 60 -i "vmtest/out/$name/trailer/rec/%06d.png" \
		-c:v libx264 -preset slow -crf 18 -pix_fmt yuv420p "$out/$(basename "$s" .jsonl).mp4"
done
# Join every shot encoded so far, in file order, so re-recording one shot
# (SHOTS=...) still gives the whole trailer.
list="$out/shots.txt"
: > "$list"
for s in vmtest/trailer/*.jsonl; do
	mp4="$(basename "$s" .jsonl).mp4"
	[ -f "$out/$mp4" ] && echo "file '$mp4'" >> "$list"
done
ffmpeg -loglevel error -y -f concat -safe 0 -i "$list" -c copy "$out/trailer.mp4"
echo "trailer: $out/trailer.mp4 (shots in $out/)"
