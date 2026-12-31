mark=$1
known=
read -r group
read -r finished && exit

find_alive() {
	marked=
	if [ -r /proc/self/environ ]; then
		marked=$({
			grep -lsF "$mark" /proc/[0-9]*/environ
			grep -lsE "\) [^ZX] [0-9]+ $group " /proc/[0-9]*/stat
		} | cut -d/ -f3 | tr '\n' ' ')
	fi
	if ! command -v ps >/dev/null; then
		printf %s "$marked"
		return
	fi
	ps -axo pid=,ppid=,pgid=,stat= | awk -v group="$group" -v known="$known $marked" '
		BEGIN { count = split(known, pids, " "); while (count) ours[pids[count--]] = 1 }
		$4 !~ /^Z/ { parent[$1] = $2; if ($3 == group) ours[$1] = 1 }
		END {
			do { found = 0; for (pid in parent) if (!(pid in ours) && parent[pid] in ours) found = ours[pid] = 1 } while (found)
			for (pid in parent) if (pid in ours) print pid
		}'
}

signal_all() {
	known=$(find_alive | tr '\n' ' ')
	[ "$known" ] && kill -s "$1" $known 2>/dev/null
	[ "$known" ]
}

signal_all TERM
for _ in {1..50}; do
	signal_all 0 || exit
	sleep 0.02
done
for _ in {1..50}; do
	signal_all KILL || exit
	sleep 0.01
	signal_all 0 || exit
done
