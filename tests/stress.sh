#!/bin/bash
# fpnote.go with GOMAXPROCS as the guest's processors (FPNOTE_STRESS=1) while notes
# arrive on all of its procs (NOTES.md, 2026-11-28/29). Fixed: the hangs (the note handler
# took a lock) and 'cannot read /dev/bintime' (an interrupted read). Still failing, on
# every plan9 arch: the child dies of its own interrupt when Go's note queue (64) is full
# (Go's design: the default action), with after-effects seen on amd64 (Killed, a fault at
# pc 0). Each run gets 40 s; a hang is reported with ps and killed. Not part of run.sh's
# count. Exit status 0 only if every run passed.
# usage: [objtype=amd64|386|arm64|riscv64] [SMP=4] [RUNS=10] tests/stress.sh
set -e
TOP=$(cd "$(dirname "$0")/.." && pwd)
A=${objtype:-amd64}
B=$TOP/build/stress-$A
export GOCACHE=$TOP/build/gocache	# scripts/build.sh's
rm -rf "$B"; mkdir -p "$B"
GOOS=plan9 GOARCH=$A CGO_ENABLED=0 "$TOP/go/bin/go" build -o "$B/fpnote" "$TOP/tests/prog/fpnote.go"
runs=$(seq -s ' ' ${RUNS:-10})
cat > "$B/stress.rc" <<EOR
#!/bin/rc
rfork e
FPNOTE_STRESS=1
for(i in $runs){
	/tests/fpnote > /tmp/fp.\$i >[2=1] &
	pid=\$apid
	n=0
	while(! ~ \$n 40 && test -d /proc/\$pid){
		sleep 1
		n=\`{echo \$n+1 | hoc}
	}
	if(test -d /proc/\$pid){
		echo stress \$i HANG
		ps | grep fpnote
		for(p in \`{ps | grep fpnote | awk '{print \$2}'}) echo kill > /proc/\$p/ctl
	}
	if not
		echo stress \$i \`{grep -h 'ok fpnote|FAIL|fatal' /tmp/fp.\$i | sed 1q} .
}
# procs that outlived their program (an exit note the kernel dropped)
sleep 2
echo stress left \`{ps | grep -c fpnote}
EOR
log=$(objtype=$A SMP=${SMP:-4} MEM=${MEM:-1024} GUEST_TIMEOUT=$((60*${RUNS:-10}+300)) \
	"$TOP/tests/guest.sh" "$B/fpnote" "$B/stress.rc" -- "rc /tests/stress.rc" 2>&1 | tee /dev/stderr)
grep -q '^init: starting' <<<"$log" || { echo "$(basename "$0"): the guest did not boot" >&2; exit 1; }
ok=$(grep -c '^stress [0-9]* ok fpnote' <<<"$log" || true)
left=$(grep -ao 'stress left [0-9]*' <<<"$log" | awk '{print $3}')
echo "$A stress: $ok/${RUNS:-10} runs passed, ${left:-?} procs left over"
[ "$ok" = "${RUNS:-10}" ] && [ "$left" = 0 ]
