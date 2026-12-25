"""Exercise the long-running worker on POSIX systems."""

import signal
import subprocess
import sys
import time


def check_shutdown(stop_signal):
    with subprocess.Popen([sys.argv[1]], stdout=subprocess.PIPE, text=True) as worker:
        try:
            first = worker.stdout.readline()
            started = time.monotonic()
            second = worker.stdout.readline()
            elapsed = time.monotonic() - started
            if (first, second) != ("tick 1\n", "tick 2\n") or elapsed < 0.8:
                raise RuntimeError(f"unexpected ticks {first!r}, {second!r} in {elapsed}s")
            worker.send_signal(stop_signal)
            if worker.wait(timeout=2) != 0 or worker.stdout.read():
                raise RuntimeError(f"unclean shutdown after {stop_signal.name}")
        finally:
            if worker.poll() is None:
                worker.kill()


for sig in (signal.SIGINT, signal.SIGTERM):
    check_shutdown(sig)
