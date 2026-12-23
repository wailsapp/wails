"""Owned loopback telemetry, with opt-in graphics-only lifecycle stress."""
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import threading

ASSETS = Path(__file__).resolve().parent


def create_server(web_root, output, *, graphics_enabled=False, port=8849):
    latest = {}
    graphics = {"id": 0, "action": None}
    lock = threading.Lock()

    class Handler(SimpleHTTPRequestHandler):
        def __init__(self, *args, **kwargs):
            super().__init__(*args, directory=str(web_root), **kwargs)

        def send_data(self, data, content_type):
            self.send_response(200)
            self.send_header("Content-Type", content_type)
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_GET(self):
            if self.path == "/__audit/latest":
                with lock:
                    data = json.dumps(latest).encode()
                self.send_data(data, "application/json")
            elif self.path == "/__audit/graphics" and graphics_enabled:
                with lock:
                    data = json.dumps(graphics).encode()
                self.send_data(data, "application/json")
            elif self.path == "/engine-tests":
                self.send_data((ASSETS / "engine-tests.html").read_bytes(), "text/html")
            elif self.path.split("?")[0] == "/":
                page = (web_root / "index.html").read_text()
                scripts = (ASSETS / "telemetry.html").read_text()
                if graphics_enabled:
                    scripts += (ASSETS / "graphics.html").read_text()
                page = page.replace("</body>", scripts + "</body>")
                self.send_data(page.encode(), "text/html")
            else:
                super().do_GET()

        def do_POST(self):
            nonlocal latest
            graphics_request = self.path == "/__audit/graphics" and graphics_enabled
            if self.path != "/__audit/state" and not graphics_request:
                self.send_error(404)
                return
            try:
                size = int(self.headers.get("Content-Length", "0"))
                if not 0 < size < 1_000_000:
                    self.send_error(413)
                    return
                value = json.loads(self.rfile.read(size))
                if not isinstance(value, dict):
                    raise ValueError("expected state object")
            except (ValueError, UnicodeError):
                self.send_error(400)
                return
            if graphics_request:
                if set(value) != {"action"} or value["action"] not in ("lose", "restore"):
                    self.send_error(400)
                    return
                with lock:
                    graphics["id"] += 1
                    graphics["action"] = value["action"]
                    response = json.dumps(graphics).encode()
                self.send_data(response, "application/json")
                return
            with lock:
                latest = value
                (output / "latest-state.json").write_text(json.dumps(value, indent=2))
                if value.get("engineProtocol"):
                    (output / "engine-protocol.json").write_text(json.dumps(value, indent=2))
            self.send_response(204)
            self.end_headers()

        def log_message(self, *_args):
            pass

    return ThreadingHTTPServer(("127.0.0.1", port), Handler)
