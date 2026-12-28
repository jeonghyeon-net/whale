mark=$1
read -r group || exit
read -r _

signal_all() {
	kill -s "$1" -- "-$group" $(grep -lsF "$mark" /proc/[0-9]*/environ | cut -d/ -f3) 2>/dev/null
}

for signal in 0 TERM KILL; do
	signal_all $signal
	for _ in {1..40}; do
		signal_all 0 || exit
		sleep 0.05
	done
done
