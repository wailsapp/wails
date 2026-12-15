#!/usr/bin/env python3
"""Run one actual MobileSafari check in a new owned iOS simulator."""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import threading
import uuid

from build import CASES, build_runner
from server import create_server


def capture(command):
    return subprocess.check_output(command, text=True, timeout=60)


def inventory():
    data = json.loads(capture(["xcrun", "simctl", "list", "devices", "-j"]))
    return {device["udid"]: {"name": device["name"], "state": device["state"]}
            for group in data["devices"].values() for device in group}


def safari_path(runtime):
    data = json.loads(capture(["xcrun", "simctl", "list", "runtimes", "-j"]))
    selected = next((item for item in data["runtimes"] if item["identifier"] == runtime
                     and item.get("isAvailable")), None)
    if selected is None:
        raise RuntimeError("Requested iOS runtime is not installed and available")
    path = Path(selected["bundlePath"]) / "Contents/Resources/RuntimeRoot/Applications/MobileSafari.app"
    if not path.is_dir():
        raise RuntimeError("The installed runtime has no MobileSafari.app")
    return path


def run(command, timeout=120):
    subprocess.run(command, check=True, timeout=timeout)


def terminate_owned(process):
    if process is None or process.poll() is not None:
        return
    try:
        os.killpg(process.pid, signal.SIGTERM)
    except ProcessLookupError:
        return
    try:
        process.wait(timeout=10)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(process.pid, signal.SIGKILL)
        except ProcessLookupError:
            pass
        process.wait(timeout=10)


def stop_test(_signum, _frame):
    raise KeyboardInterrupt("Owned iOS check interrupted")


def execute(args):
    before = inventory()
    if any(device["state"] != "Shutdown" for device in before.values()):
        raise RuntimeError("An existing simulator is active; no device will be created")
    safari = safari_path(args.runtime)
    args.output.mkdir(parents=True, mode=0o700)
    (args.output / "original-devices.json").write_text(json.dumps(before, indent=2))
    report = {"case": args.case, "runtime": args.runtime, "originalDeviceCount": len(before),
              "success": False, "cleanupErrors": []}
    owned = process = server = thread = None
    previous_signals = {sig: signal.signal(sig, stop_test) for sig in (signal.SIGINT, signal.SIGTERM)}
    try:
        server = create_server(args.web_root, args.output, graphics_enabled=args.case.startswith(("lifecycle-", "keyboard-")))
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        app, config = build_runner(args.output, safari, args.case)
        owned = capture(["xcrun", "simctl", "create", "FluidUI Safari XCTest Audit",
                         args.device_type, args.runtime]).strip()
        uuid.UUID(owned)
        if owned in before:
            raise RuntimeError("Device creation returned an existing identifier")
        report["ownedUDID"] = owned
        # Journal ownership before booting or installing anything.
        (args.output / "owned-device.json").write_text(json.dumps(report, indent=2))
        run(["xcrun", "simctl", "boot", owned])
        run(["xcrun", "simctl", "bootstatus", owned, "-b"], timeout=180)
        run(["xcrun", "simctl", "install", owned, str(app)])
        command = ["xcodebuild", "test-without-building", "-xctestrun", str(config),
                   "-destination", f"platform=iOS Simulator,id={owned}", "-destination-timeout", "30",
                   "-parallel-testing-enabled", "NO", "-maximum-concurrent-test-simulator-destinations", "1",
                   "-resultBundlePath", str(args.output / "result.xcresult")]
        with (args.output / "xcodebuild.log").open("w") as log:
            process = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
            report["xcodebuildExit"] = process.wait(timeout=240)
            report["success"] = report["xcodebuildExit"] == 0
    except (Exception, KeyboardInterrupt) as error:
        report["error"] = str(error)
    finally:
        # A second signal must not interrupt device/server cleanup or its journal.
        for sig in previous_signals:
            signal.signal(sig, signal.SIG_IGN)
        cleanup = [("test process", lambda: terminate_owned(process))]
        if owned is not None and owned not in before:
            cleanup.extend([
                ("shutdown", lambda: subprocess.run(["xcrun", "simctl", "shutdown", owned],
                     stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=30)),
                ("delete", lambda: run(["xcrun", "simctl", "delete", owned], timeout=30)),
            ])
        if server is not None:
            if thread is not None and thread.is_alive():
                cleanup.append(("server shutdown", server.shutdown))
            cleanup.append(("server close", server.server_close))
        if thread is not None:
            cleanup.append(("server thread", lambda: thread.join(timeout=5)))
        for name, action in cleanup:
            try:
                action()
            except Exception as error:
                report["cleanupErrors"].append(f"{name}: {error}")
        try:
            after = inventory()
            report["originalDevicesUnchanged"] = after == before
            report["ownedDeviceDeleted"] = owned is None or owned not in after
        except Exception as error:
            report["cleanupErrors"].append(f"inventory: {error}")
        report["success"] = (report["success"] and not report["cleanupErrors"]
                             and report.get("originalDevicesUnchanged", False)
                             and report.get("ownedDeviceDeleted", False))
        (args.output / "report.json").write_text(json.dumps(report, indent=2) + "\n")
        for sig, handler in previous_signals.items():
            signal.signal(sig, handler)
    print(json.dumps(report, indent=2))
    return 0 if report["success"] else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--web-root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True, help="new private output directory")
    parser.add_argument("--runtime", required=True, help="installed simctl runtime identifier")
    parser.add_argument("--device-type", default="com.apple.CoreSimulator.SimDeviceType.iPhone-17-Pro")
    parser.add_argument("--case", choices=CASES, default="light")
    args = parser.parse_args()
    args.web_root, args.output = args.web_root.resolve(), args.output.resolve()
    required = "input-engine.test.wasm" if args.case == "protocol" else "fluidui.wasm"
    if not (args.web_root / required).is_file():
        parser.error(f"web-root is missing {required}")
    return execute(args)


if __name__ == "__main__":
    raise SystemExit(main())
