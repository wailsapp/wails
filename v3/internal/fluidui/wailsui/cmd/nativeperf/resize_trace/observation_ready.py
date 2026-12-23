"""Synchronize the owned driver to an active external observation interval."""

import json
import time

PREFIX = "NATIVEPERF_EXTERNAL_READY "


def find_ready(text, pid, nonce):
    if not nonce:
        raise ValueError("an owned run nonce is required")
    matching = []
    for line in text.splitlines(keepends=True):
        if not line.endswith("\n") or not line.startswith(PREFIX):
            continue
        marker = json.loads(line[len(PREFIX):])
        if marker.get("pid") != pid or marker.get("nonce") != nonce:
            continue
        if type(marker.get("start_ns")) is not int or marker["start_ns"] <= 0:
            raise ValueError("owned readiness marker has no observation timestamp")
        matching.append(marker)
    if len(matching) > 1:
        raise ValueError("duplicate owned readiness marker")
    return matching[0] if matching else None


def wait_ready(process, logfile, nonce, timeout=10):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if process.poll() is not None:
            raise RuntimeError("owned probe exited before observation readiness")
        marker = find_ready(logfile.read_text(errors="replace"), process.pid, nonce)
        if marker is not None:
            return marker
        time.sleep(min(.01, max(0, deadline - time.monotonic())))
    raise TimeoutError("owned probe did not begin external observation")
