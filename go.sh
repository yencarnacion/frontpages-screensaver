#!/bin/bash

set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "Usage: $0 <frontpages-api-base-url>" >&2
  exit 1
fi

API_BASE_URL="$1"

go run . "$API_BASE_URL"


