#!/usr/bin/env python3
"""CI-only fake endpoints for the naukri247 ops tests. Loopback only; never used in production.

Roles:
  api   GET /api/health; 403 unless exactly one X-Naukri247-Gateway header equals --key.
  site  GET / (the public website).
  sink  POST /<topic> records ntfy pushes; GET /<anything> records Healthchecks pings.
The behaviour is read from --mode-file on every request: ok | bad (502) | dbdown (503, false) |
badbody | drop (close without a response) | down (sink answers 500). Every request is appended to --log
as one JSON line (the gateway key value itself is never logged).
"""
import argparse
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

parser = argparse.ArgumentParser()
parser.add_argument("--role", choices=["api", "site", "sink"], required=True)
parser.add_argument("--port", type=int, required=True)
parser.add_argument("--mode-file", required=True)
parser.add_argument("--log", required=True)
parser.add_argument("--key", default="")
parser.add_argument("--sha", default="0123456789abcdef0123456789abcdef01234567")
args = parser.parse_args()


def mode():
    try:
        with open(args.mode_file) as f:
            return f.read().strip() or "ok"
    except FileNotFoundError:
        return "ok"


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def log_message(self, *unused):
        pass

    def record(self, **fields):
        fields.update(role=args.role, method=self.command, path=self.path,
                      gateway=self.headers.get("X-Naukri247-Gateway") is not None)
        with open(args.log, "a") as f:
            f.write(json.dumps(fields) + "\n")

    def reply(self, code, body=b"", ctype="application/json"):
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def drop(self):
        self.close_connection = True

    def do_GET(self):
        m = mode()
        if args.role == "api":
            keys = self.headers.get_all("X-Naukri247-Gateway") or []
            self.record(key_ok=keys == [args.key], mode=m)
            if keys != [args.key]:
                return self.reply(403)
            if self.path != "/api/health":
                return self.reply(404)
            if m == "drop":
                return self.drop()
            if m == "bad":
                return self.reply(502, b"bad gateway", "text/plain")
            if m == "dbdown":
                return self.reply(503, json.dumps({"sha": args.sha, "databaseReachable": False}).encode())
            if m == "badbody":
                return self.reply(200, json.dumps({"sha": args.sha, "databaseReachable": True, "x": 1}).encode())
            return self.reply(200, json.dumps({"sha": args.sha, "databaseReachable": True}).encode())
        if args.role == "site":
            self.record(mode=m)
            if m == "drop":
                return self.drop()
            if m != "ok":
                return self.reply(500, b"error", "text/plain")
            return self.reply(200, b"<!doctype html><title>naukri247</title>", "text/html")
        self.record(accepted=m == "ok")
        return self.reply(200 if m == "ok" else 500, b"OK", "text/plain")

    do_HEAD = do_GET

    def do_POST(self):
        length = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(length).decode("utf-8", "replace")
        m = mode()
        self.record(accepted=m == "ok", title=self.headers.get("Title", ""),
                    priority=self.headers.get("Priority", ""), body=body)
        return self.reply(200 if m == "ok" else 500, b"{}")


ThreadingHTTPServer(("127.0.0.1", args.port), Handler).serve_forever()
