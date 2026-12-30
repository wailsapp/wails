"""Observe only the owned physical-control client; never synthesize text events."""
import json
from pathlib import Path
import subprocess
import sys
import time


FLAGS = ("appActive", "keyWindow", "firstResponderIsEditor", "currentContextIsEditorContext",
         "contextClientIsEditor", "currentClientIsEditor")


def valid(state, pid):
    return (state["PID"] == pid and all(state.get(key) for key in FLAGS) and
            state.get("NativeSource") == "com.apple.inputmethod.SCIM.ITABC")


def observe(root, pid, capture):
    def state():
        return json.loads((root / "state.json").read_text())

    end = time.monotonic() + 90
    while time.monotonic() < end:
        if valid(state(), pid):
            break
        time.sleep(.05)
    else:
        raise TimeoutError("Owned Pinyin context not ready; no input requested")
    (root / "ready-for-physical-input.json").write_text(json.dumps({
        "ownedPID": pid, "window": "Owned Cocoa input-context diagnostic",
        "action": "Type nihao physically without Space or Enter, then pause",
        "syntheticTextEvents": 0}))
    while time.monotonic() < end:
        if not valid(state(), pid):
            raise RuntimeError("Owned context identity changed; stop")
        # A final partial JSON line can be observed while the fixture writes it.
        complete = (root / "fixture.log").read_text().split("\n")[:-1]
        events = [json.loads(line) for line in complete if line.startswith("{")]
        presses = [event for event in events if event.get("stage") == "keyDown.before"]
        if len(presses) >= 5:
            break
        time.sleep(.05)
    else:
        raise TimeoutError("Physical key control timed out")
    time.sleep(.5)
    current = state()
    if not valid(current, pid):
        raise RuntimeError("Owned context changed before capture")
    marked = any(event.get("stage") == "setMarkedText.after" and event.get("marked") for event in events)
    report = {"ownedPID": pid, "physicalTypingRequested": True, "syntheticTextEventsSent": 0,
              "keyDownCount": len(presses), "markedTextObserved": marked,
              "markedAtCapture": current.get("marked"), "contextIdentityMatches": True,
              "caretScreenRect": current.get("caretScreenRect"),
              "primaryScreenHeight": current.get("primaryScreenHeight"),
              "scope": "Physical reference preedit discriminator only; not full native/browser acceptance"}
    result = subprocess.run([str(capture), str(pid), str(root / "physical-preedit")],
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    report["windowCaptureExit"] = result.returncode
    (root / "physical-control.json").write_text(json.dumps(report, indent=2) + "\n")
    if not marked:
        raise RuntimeError("Physical input produced no marked text; preserve failure without retry")


if __name__ == "__main__":
    observe(Path(sys.argv[1]), int(sys.argv[2]), Path(sys.argv[3]))
