#!/bin/sh
# ARTEX supervised start script (Linux / macOS / Docker ENTRYPOINT)
#
# Usage:
#   ./start.sh                       run in the foreground (Ctrl-C to stop)
#   nohup ./start.sh >artex.log 2>&1 &   run in the background
#   ./start.sh -addr :9000           extra arguments are passed through to artex
#
# It does exactly one thing: run artex and decide, from the exit code, whether to start it again.
#
#   0      user stopped normally  -> leave the loop
#   75     restart requested      -> rerun immediately ("update" or "rollback" clicked in the UI)
#   other  crash                 -> rerun after a backoff (1, 2, 4 ... capped at 60 seconds)
#
# Downloads, SHA256 verification and swapping binaries deliberately do not live here: that logic would
# have to be written twice (sh and bat), and it is precisely the part that must never fail. If a broken
# binary were installed, this script would faithfully keep restarting it and the user would have to
# rescue the machine by hand. Verification and swapping therefore stay in Go (the selfupdate package),
# performed by artex itself at startup, while this script stays deliberately dumb.
set -u

cd "$(dirname "$0")" || exit 1

BIN=./artex
[ -x "$BIN" ] || { echo "[artex] cannot find executable $BIN" >&2; exit 1; }

RESTART_CODE=75
MAX_DELAY=60

child=0
stopping=0

# Forward the stop signal to the artex process itself.
#
# This is required under Docker: docker stop only sends SIGTERM to PID 1 (this script) and never to the
# child process. Without forwarding, artex never receives the signal and cannot shut down gracefully; ten
# seconds later SIGKILL cuts it off mid-task.
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	"$BIN" "$@" &
	child=$!

	# A signal interrupts wait and makes it return >128 while the child is still shutting down gracefully,
	# so a second wait is needed to obtain its real exit code.
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ]; then
		wait "$child"
		code=$?
	fi
	child=0

	if [ "$stopping" -eq 1 ]; then
		echo "[artex] stopped"
		exit 0
	fi

	case "$code" in
		0)
			echo "[artex] exited normally"
			exit 0
			;;
		"$RESTART_CODE")
			# Update or rollback is ready: on rerun artex completes the swap at startup (see selfupdate.Bootstrap).
			echo "[artex] restart requested (applying the new version)..."
			delay=1
			;;
		*)
			echo "[artex] exited abnormally (code=$code), restarting in ${delay}s" >&2
			sleep "$delay"
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done
