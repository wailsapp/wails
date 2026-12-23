"""Exercise the LD_PRELOAD observer's ABI without a desktop or an X server."""

import ctypes
import json
import os
import pathlib
import shutil
import subprocess
import sys
import tempfile
import unittest


PROVIDER = r'''
#include <X11/Xlib.h>
#include <X11/extensions/sync.h>
#include <errno.h>
#include <string.h>

static void supply(XEvent *event) {
    memset(event, 0, sizeof(*event));
    event->type = ClientMessage;
    event->xclient.window = 17;
    event->xclient.data.l[0] = 88;
    errno = E2BIG;
}
int XNextEvent(Display *display, XEvent *event) {
    (void)display; supply(event); return 17;
}
int XIfEvent(Display *display, XEvent *event,
        Bool (*predicate)(Display *, XEvent *, XPointer), XPointer arg) {
    (void)display; (void)predicate; (void)arg; supply(event); return 19;
}
Bool XCheckIfEvent(Display *display, XEvent *event,
        Bool (*predicate)(Display *, XEvent *, XPointer), XPointer arg) {
    (void)display; (void)predicate; (void)arg; supply(event); return True;
}
Atom XInternAtom(Display *display, const char *name, Bool only_existing) {
    (void)display; (void)name; (void)only_existing;
    errno = EBUSY; return 88;
}
Status XSyncSetCounter(Display *display, XSyncCounter counter, XSyncValue value) {
    (void)display; (void)counter; (void)value; errno = E2BIG; return 1;
}
'''

PROBE = r'''
#include <X11/Xlib.h>
#include <X11/extensions/sync.h>
#include <errno.h>
#include <poll.h>
#include <string.h>
int main(int argc, char **argv) {
    if (argc != 2) return 10;
    if (!strcmp(argv[1], "poll")) {
        for (int i = 0; i < 4096; i++) {
            if (poll(0, 0, 0) != 0) return 22;
        }
        return 0;
    }
    Display *display = (Display *)1;
    if (!strcmp(argv[1], "sync-stress")) {
        XSyncValue value = {.hi = -1, .lo = 0xffffffffU};
        for (int i = 0; i < 4096; i++) {
            if (XSyncSetCounter(display, (XSyncCounter)~0UL, value) != 1) return 23;
        }
        return 0;
    }
    XEvent event;
    int result, wanted;
    errno = EINTR;
    if (!strcmp(argv[1], "next")) {
        result = XNextEvent(display, &event); wanted = 17;
    } else if (!strcmp(argv[1], "if")) {
        result = XIfEvent(display, &event, 0, 0); wanted = 19;
    } else if (!strcmp(argv[1], "check")) {
        result = XCheckIfEvent(display, &event, 0, 0); wanted = True;
    } else if (!strcmp(argv[1], "sync")) {
        XSyncValue value = {0, 5};
        result = XSyncSetCounter(display, 23, value); wanted = 1;
    } else return 11;
    if (result != wanted) return 20;
    if (errno != E2BIG) return 21;
    return 0;
}
'''


@unittest.skipUnless(sys.platform.startswith("linux") and shutil.which("cc"),
                     "Linux observer C compiler required")
class ObserverErrnoTests(unittest.TestCase):
    observer_source = pathlib.Path(__file__).with_name("x11_trace.c")

    @classmethod
    def setUpClass(cls):
        cls.directory = tempfile.TemporaryDirectory(prefix="fluidui-observer-abi-")
        cls.addClassCleanup(cls.directory.cleanup)
        cls.root = pathlib.Path(cls.directory.name)
        (cls.root / "provider.c").write_text(PROVIDER)
        (cls.root / "probe.c").write_text(PROBE)
        common = ["cc", "-std=c11", "-Wall", "-Wextra", "-Werror"]
        commands = [
            common + ["-shared", "-fPIC", "-O2", str(cls.observer_source),
                      "-o", str(cls.root / "observer.so"), "-ldl", "-lX11", "-lXext", "-pthread"],
            common + ["-shared", "-fPIC", str(cls.root / "provider.c"),
                      "-o", str(cls.root / "libprovider.so")],
            common + [str(cls.root / "probe.c"), "-L" + str(cls.root),
                      "-Wl,-rpath," + str(cls.root), "-lprovider", "-o", str(cls.root / "probe")],
        ]
        for command in commands:
            subprocess.run(command, check=True, capture_output=True, text=True)

    def test_real_call_errno_and_return_survive_observation(self):
        for method in ("next", "if", "check", "sync"):
            with self.subTest(method=method):
                output = self.root / (method + ".jsonl")
                env = dict(os.environ, LD_PRELOAD=str(self.root / "observer.so") + ":" +
                           str(self.root / "libprovider.so"), FLUIDUI_BORDER_TRACE=str(output))
                result = subprocess.run([str(self.root / "probe"), method], env=env,
                                        capture_output=True, text=True, timeout=5)
                self.assertEqual(result.returncode, 0, result.stderr)
                events = [json.loads(line) for line in output.read_text().splitlines()]
                self.assertTrue(events, "observer did not run")
                self.assertTrue(all(event["mono_ns"] > 0 for event in events))

    def test_inherited_processes_append_complete_records(self):
        cases = (("poll", ["poll-start", "poll-end"] * 4096),
                 ("sync-stress", ["sync-set-counter"] * 4096))
        for method, expected in cases:
            with self.subTest(method=method):
                output = self.root / (method + "-concurrent.jsonl")
                env = dict(os.environ, LD_PRELOAD=str(self.root / "observer.so") + ":" +
                           str(self.root / "libprovider.so"), FLUIDUI_BORDER_TRACE=str(output))
                processes = []
                try:
                    for _ in range(8):
                        processes.append(subprocess.Popen([str(self.root / "probe"), method],
                                                          env=env, stdout=subprocess.PIPE,
                                                          stderr=subprocess.PIPE, text=True))
                    for process in processes:
                        _, stderr = process.communicate(timeout=15)
                        self.assertEqual(process.returncode, 0, stderr)
                finally:
                    for process in processes:
                        if process.poll() is None:
                            process.kill()
                            process.wait(timeout=5)
                events = [json.loads(line) for line in output.read_text().splitlines()]
                self.assertEqual(len(events), 8 * len(expected))
                self.assertEqual({event["pid"] for event in events},
                                 {process.pid for process in processes})
                maximum_counter = (1 << (8 * ctypes.sizeof(ctypes.c_ulong))) - 1
                for process in processes:
                    records = [event for event in events if event["pid"] == process.pid]
                    self.assertEqual([event["kind"] for event in records], expected)
                    if method == "sync-stress":
                        self.assertTrue(all(event["id"] == maximum_counter and
                                            event["value"] == (1 << 64) - 1 for event in records))


if __name__ == "__main__":
    unittest.main()
