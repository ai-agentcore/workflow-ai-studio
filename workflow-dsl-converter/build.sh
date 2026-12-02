#!/bin/bash
# Build the standalone FC ZIP, including Linux Python and Node.js dependencies.
set -e
cd "$(dirname "$0")"
if [ -x .venv/bin/python ]; then
    exec .venv/bin/python scripts/package.py
fi
exec python3 scripts/package.py
