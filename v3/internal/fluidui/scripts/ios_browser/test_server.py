"""Graphics stress is opt-in and cannot inject application input."""
import contextlib
import json
from pathlib import Path
import tempfile
import threading
import unittest
from urllib.error import HTTPError
from urllib.request import Request, urlopen

from server import create_server


class GraphicsEndpointTests(unittest.TestCase):
    @contextlib.contextmanager
    def server(self, enabled):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'index.html').write_text('<body></body>')
            server = create_server(root, root, graphics_enabled=enabled, port=0)
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                yield 'http://127.0.0.1:' + str(server.server_port)
            finally:
                server.shutdown()
                server.server_close()
                thread.join()

    def request(self, base, path, value=None):
        data = None if value is None else json.dumps(value).encode()
        with urlopen(Request(base + path, data=data, headers={'Content-Type': 'application/json'}), timeout=2) as response:
            return response.read()

    def test_normal_native_input_case_has_no_graphics_mutation_endpoint(self):
        with self.server(False) as base:
            self.assertNotIn(b'fluiduiGraphicsAudit =', self.request(base, '/'))
            for body in (None, {'action': 'lose'}):
                with self.assertRaises(HTTPError) as error:
                    self.request(base, '/__audit/graphics', body)
                self.assertEqual(error.exception.code, 404)
                error.exception.close()

    def test_graphics_case_only_accepts_explicit_loss_and_restore(self):
        with self.server(True) as base:
            self.assertIn(b'fluiduiGraphicsAudit =', self.request(base, '/'))
            for body in ({'action': 'input', 'text': 'injected'}, {'action': 'lose', 'script': 'anything'}):
                with self.assertRaises(HTTPError) as error:
                    self.request(base, '/__audit/graphics', body)
                self.assertEqual(error.exception.code, 400)
                error.exception.close()
            self.assertEqual(json.loads(self.request(base, '/__audit/graphics')), {'id': 0, 'action': None})
            for index, action in enumerate(('lose', 'restore'), start=1):
                self.assertEqual(json.loads(self.request(base, '/__audit/graphics', {'action': action})),
                                 {'id': index, 'action': action})
            self.assertEqual(json.loads(self.request(base, '/__audit/latest')), {})


if __name__ == '__main__':
    unittest.main()
