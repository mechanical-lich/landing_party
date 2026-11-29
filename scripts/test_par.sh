#!/bin/sh
# test_par.sh PKG [TESTFLAG...] : one package's tests split across
# TESTJOBS processes side by side (make test). The game package's tests share
# package globals and chdir, so they cannot be t.Parallel; separate processes
# share nothing but the disk, and every test that writes keeps to its own
# t.TempDir or its own file name.
#
# The test binary is built once. Its top-level tests are dealt into TESTJOBS
# shards, longest first onto the least loaded shard, by the times the last
# run recorded (.cache/test_times/, gitignored; an unknown test counts as
# 0.3s). Each shard is one process running -test.run '^(A|B|...)$', so
# TestMain's loading is paid once per shard. A failing test's output is
# printed and the script fails; the shard logs are in a temporary directory
# that is left for the system to clear.
#
# TESTFLAGs go to the test binary, e.g. -test.short or -test.run Foo (a
# -test.run of your own narrows the list first). TESTJOBS defaults to the
# number of CPUs.
set -e
pkg=$1
shift
root=$(pwd)
jobs=${TESTJOBS:-$(getconf _NPROCESSORS_ONLN 2>/dev/null || echo 4)}
name=$(echo "$pkg" | sed 's|^\./||; s|/|_|g')
times_dir="$root/.cache/test_times"
times="$times_dir/$name"
mkdir -p "$times_dir"
[ -f "$times" ] || : > "$times"

work=$(mktemp -d "${TMPDIR:-/tmp}/lp-test.XXXXXX")
bin="$work/pkg.test"
go test -c -o "$bin" "$pkg"
[ -x "$bin" ] || { echo "ok  	$pkg	[no test files]"; exit 0; }
cd "$pkg"

# A -test.run among the flags narrows the list.
run='.*'
prev=
for a in "$@"; do
	case $a in
	-test.run=*) run=${a#-test.run=} ;;
	esac
	[ "$prev" = "-test.run" ] && run=$a
	prev=$a
done
"$bin" -test.list "$run" 2>/dev/null | grep -E '^(Test|Example|Fuzz)' > "$work/list" || true
count=$(wc -l < "$work/list" | tr -d ' ')
if [ "$count" -eq 0 ]; then
	echo "ok  	$pkg	[no tests to run]"
	exit 0
fi
[ "$jobs" -gt "$count" ] && jobs=$count

# Deal the tests into shards: shard i is $work/shard.i, one name per line.
awk -v jobs="$jobs" -v dir="$work" -v times="$times" '
	FILENAME == times { t[$1] = $2; next }
	{ n++; name[n] = $1; w[n] = ($1 in t) ? t[$1] + 0.05 : 0.3 }
	END {
		# longest first (an insertion sort: a few hundred names)
		for (i = 2; i <= n; i++)
			for (j = i; j > 1 && w[j] > w[j-1]; j--) {
				tw = w[j]; w[j] = w[j-1]; w[j-1] = tw
				tn = name[j]; name[j] = name[j-1]; name[j-1] = tn
			}
		for (s = 1; s <= jobs; s++) load[s] = 0
		for (i = 1; i <= n; i++) {
			best = 1
			for (s = 2; s <= jobs; s++) if (load[s] < load[best]) best = s
			load[best] += w[i]
			print name[i] > (dir "/shard." best)
		}
	}' "$times" "$work/list"

start=$(date +%s)
pids=
for f in "$work"/shard.*; do
	re="^($(paste -sd'|' "$f"))\$"
	( s=0; "$bin" -test.v -test.count=1 "$@" -test.run "$re" > "$f.log" 2>&1 || s=$?; echo $s > "$f.status" ) &
	pids="$pids $!"
done
wait $pids

failed=0
for f in "$work"/shard.*.log; do
	s=$(cat "${f%.log}.status")
	[ "$s" = 0 ] && continue
	failed=1
	# Each failed top-level test's output, from its === RUN to its --- FAIL;
	# a shard that died (a panic, a timeout) without one gets its last lines.
	awk '
		/^=== RUN   [^\/]*$/ { buf = ""; }
		{ buf = buf $0 "\n" }
		/^--- FAIL: / { printf "%s", buf; buf = ""; shown = 1 }
		END { if (!shown) printf "%s", buf }
	' "$f" | tail -n 400
	echo "(log: $f)"
done

# Record this run's times for the next deal.
cat "$work"/shard.*.log | sed -n 's/^--- [A-Z]*: \([^ /]*\) (\([0-9.]*\)s)$/\1 \2/p' > "$work/new_times"
awk -v new="$work/new_times" 'FILENAME == new { t[$1] = $2; next } !($1 in t) { t[$1] = $2 } END { for (k in t) print k, t[k] }' \
	"$work/new_times" "$times" | sort > "$times.tmp" && mv "$times.tmp" "$times"

took=$(( $(date +%s) - start ))
if [ $failed -ne 0 ]; then
	echo "FAIL	$pkg	${took}s ($count tests, $jobs processes)"
	exit 1
fi
echo "ok  	$pkg	${took}s ($count tests, $jobs processes)"
