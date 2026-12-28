mark=$1
read -r group
read -r finished && exit

signal_all() {
	kill -s "$1" -- "-$group" $(grep -lsF "$mark" /proc/[0-9]*/environ | cut -d/ -f3) 2>/dev/null
}

signal_all TERM
for _ in {1..50}; do
	signal_all 0 || exit
	sleep 0.05
done
for _ in {1..50}; do
	signal_all KILL || exit
	sleep 0.05
done
