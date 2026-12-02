#!/usr/bin/env python3
"""Validate the FC HTTP adapter with a synthetic conversion request."""

import argparse
import json
from pathlib import Path
import urllib.request


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-url", default="http://127.0.0.1:9000")
    parser.add_argument("--event", type=Path,
                        default=Path(__file__).resolve().parent.parent / "tests/fc-invoke.json")
    args = parser.parse_args()
    event = json.loads(args.event.read_text())

    def call(path, body=None):
        payload = json.dumps(body).encode() if body is not None else None
        # application/octet-stream is also used by SDK event invocations.
        request = urllib.request.Request(args.base_url.rstrip("/") + path, data=payload,
                                         headers={"Content-Type": "application/octet-stream"})
        with urllib.request.urlopen(request, timeout=40) as response:
            assert response.status == 200, response.status
            return json.load(response)

    assert call("/health")["status"] == "healthy"
    assert call("/initialize", {})["status"] == "ok"
    for path in ("/invoke",):
        result = call(path, event)
        assert result["success"], result.get("errorMsg")
        data = result["data"]
        assert data["flowName"] == "fc-converter-smoke", data["flowName"]
        assert data["conversionError"] is None, data["conversionError"]
        assert "States:" in data["flowDefinition"]
        assert "DraggableFlowSpec:" in data["flowDefinition"]
        print(f"POST {path}: complete conversion PASS")
    event["function"] = "plan"
    result = call("/invoke", event)
    assert result["success"] and result["data"]["summary"]["totalNodes"] == 2
    error = call("/invoke", {"function": "unknown"})
    assert not error["success"] and "Unknown function" in error["errorMsg"]
    print("Health, initialize, plan and error response: PASS")


if __name__ == "__main__":
    main()
