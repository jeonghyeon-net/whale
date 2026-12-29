mark=$1
known=
read -r group || exit
read -r _

find_alive() {
	if [ -r /proc/self/environ ]; then
		{
			grep -lsF "$mark" /proc/[0-9]*/environ
			grep -lsE "\) [^ZX] [0-9]+ $group " /proc/[0-9]*/stat
		} | cut -d/ -f3
		return
	fi
	ps -axo pid=,ppid=,pgid=,stat= | awk -v group="$group" -v known="$known" '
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

wait_for_end() {
	for _ in $(seq "$1"); do
		signal_all 0 || exit
		sleep 0.05
	done
}

signal_all 0 || exit
exec 3>&-
wait_for_end 10
signal_all TERM
wait_for_end 40
signal_all KILL
wait_for_end 40
