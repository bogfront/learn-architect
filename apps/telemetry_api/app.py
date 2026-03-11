import json
import os
import time
import urllib.parse
import urllib.request
from collections import defaultdict
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class TelemetryService:
    def __init__(self, temperature_api_url: str):
        self.temperature_api_url = temperature_api_url.rstrip("/")
        self.history = defaultdict(list)

    def _fetch_json(self, url: str):
        with urllib.request.urlopen(url, timeout=5) as response:
            return json.loads(response.read().decode("utf-8"))

    def get_by_location(self, location: str):
        q = urllib.parse.urlencode({"location": location})
        url = f"{self.temperature_api_url}/temperature?{q}"
        data = self._fetch_json(url)
        sensor_id = data.get("sensor_id", "0")
        self._append_history(sensor_id, data)
        return data

    def get_by_sensor_id(self, sensor_id: str):
        url = f"{self.temperature_api_url}/temperature/{urllib.parse.quote(sensor_id)}"
        data = self._fetch_json(url)
        self._append_history(sensor_id, data)
        return data

    def _append_history(self, sensor_id: str, record: dict):
        self.history[sensor_id].append(record)
        # Keep only last 20 records per sensor for MVP.
        if len(self.history[sensor_id]) > 20:
            self.history[sensor_id] = self.history[sensor_id][-20:]

    def get_history(self, sensor_id: str):
        return self.history.get(sensor_id, [])


class RequestHandler(BaseHTTPRequestHandler):
    service = TelemetryService(os.getenv("TEMPERATURE_API_URL", "http://temperature-api:8081"))

    def do_GET(self):
        parsed = urllib.parse.urlparse(self.path)
        path = parsed.path
        query = urllib.parse.parse_qs(parsed.query)

        if path == "/health":
            self._write(200, {"status": "ok", "service": "telemetry-api"})
            return

        if path == "/telemetry":
            location = query.get("location", ["Unknown"])[0]
            try:
                data = self.service.get_by_location(location)
                self._write(200, data)
            except Exception as exc:
                self._write(502, {"error": f"failed to fetch telemetry: {exc}"})
            return

        if path.startswith("/telemetry/"):
            parts = path.strip("/").split("/")
            if len(parts) == 2:
                sensor_id = parts[1]
                try:
                    data = self.service.get_by_sensor_id(sensor_id)
                    self._write(200, data)
                except Exception as exc:
                    self._write(502, {"error": f"failed to fetch telemetry: {exc}"})
                return

            if len(parts) == 3 and parts[2] == "history":
                sensor_id = parts[1]
                history = self.service.get_history(sensor_id)
                self._write(200, {"sensor_id": sensor_id, "items": history})
                return

        self._write(404, {"error": "not found"})

    def log_message(self, fmt, *args):
        return

    def _write(self, status: int, payload: dict):
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


def main():
    port = int(os.getenv("PORT", "8090"))
    server = ThreadingHTTPServer(("0.0.0.0", port), RequestHandler)
    print(f"telemetry-api started on :{port}")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        server.server_close()


if __name__ == "__main__":
    main()
