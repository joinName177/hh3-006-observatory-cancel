#!/usr/bin/env sh
set -eu
platform=${1:?platform required}
docker build --platform "$platform" -f benzhi.Dockerfile -t hh3-006-observatory-cancel:"${platform#linux/}" .
