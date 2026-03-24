#!/usr/bin/env python3
"""Minimal upstream: log headers Envoy forwards and headers we return."""

from http.server import BaseHTTPRequestHandler, HTTPServer


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def _log_incoming(self) -> None:
        print(
            f"Upstream: {self.command} {self.path} {self.request_version}",
            flush=True,
        )
        for name in sorted(self.headers.keys()):
            print(f"  <- {name}: {self.headers[name]}", flush=True)

    def _log_response(self, status: int, headers: list[tuple[str, str]]) -> None:
        print(f"Upstream response: {status}", flush=True)
        for name, value in headers:
            print(f"  -> {name}: {value}", flush=True)

    def do_GET(self) -> None:
        self._log_incoming()

        body = b"ok from upstream\n"
        response_headers: list[tuple[str, str]] = [
            ("Content-Type", "text/plain"),
            ("Content-Length", str(len(body))),
            ("X-Demo-Collide", "from-upstream"),
        ]

        self.send_response(200)
        for name, value in response_headers:
            self.send_header(name, value)
        self._log_response(200, response_headers)
        self.end_headers()
        self.wfile.write(body)


if __name__ == "__main__":
    HTTPServer(("0.0.0.0", 8081), Handler).serve_forever()
