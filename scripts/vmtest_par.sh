#!/bin/sh
# vmtest_par.sh JOBS [RUN FLAG...] -- SCRIPT... : play vmtest scripts JOBS at
# once (make vmtest-all). Each run has its own output directory and sandbox,
# so runs do not share files; a run's progress goes to a log, and only its
# PASS/FAIL line is printed (a failed run's last lines too). The script fails
# if any run fails.
#
# Asserts and state are the same run alone or side by side. Frames carry a
# little more wall-clock animation noise under load (docs/developer/
# vmtest.md, "Expected noise"), so for a make vmtest-diff compare two runs
# made the same way.
set -e
jobs=$1
shift
flags=
while [ $# -gt 0 ] && [ "$1" != "--" ]; do
	flags="$flags $1"
	shift
done
[ "$1" = "--" ] && shift

# Build the host and the guest once first, so the runs find both in the
# build cache instead of compiling side by side.
go build -o /dev/null -tags ebitenginevmguest ./cmd/game
go tool vmtest -h > /dev/null 2>&1 || true

logs=$(mktemp -d "${TMPDIR:-/tmp}/lp-vmtest.XXXXXX")
start=$(date +%s)
# Each script is the last argument ($3) of its own sh: BSD xargs -I caps
# the command it builds at 255 bytes.
printf '%s\n' "$@" | xargs -P "$jobs" -n 1 sh -c '
	log="$1/$(basename "$3" .jsonl).log"
	if go tool vmtest run $2 "$3" > "$log" 2>&1; then
		tail -1 "$log"
	else
		echo "--- $(basename "$3" .jsonl) failed:"; tail -20 "$log"; exit 1
	fi' sh "$logs" "$flags" && failed=0 || failed=1
echo "vmtest: $# scripts, $jobs at once, $(( $(date +%s) - start ))s; logs in $logs"
exit $failed
