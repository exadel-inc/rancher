#!/usr/bin/env bash
# Writes the images of the k3s and RKE2 releases that a KDM data.json offers to a Rancher version, so that they can be
# loaded into a private registry before the KDM is refreshed or Rancher is upgraded.
# Usage: scripts/kdm-images.sh RANCHER_VERSION DATA_JSON_PATH_OR_URL [OUTPUT_FILE]
set -e

if [ $# -lt 2 ]; then
    echo "Usage: $0 RANCHER_VERSION DATA_JSON_PATH_OR_URL [OUTPUT_FILE]" >&2
    exit 1
fi

VERSION=$1
SOURCE=$2
OUTPUT=$(realpath -m "${3:-kdm-images.txt}")

if [ -f "${SOURCE}" ]; then
    DATA_JSON=$(realpath "${SOURCE}")
else
    DATA_JSON=$(mktemp)
    trap 'rm -f "${DATA_JSON}"' EXIT
    curl -sfL "${SOURCE}" -o "${DATA_JSON}"
fi

cd $(dirname $0)/..

go run ./pkg/image/kdmimages "${DATA_JSON}" "${VERSION}" > "${OUTPUT}"
echo "Wrote $(wc -l < "${OUTPUT}") images to ${OUTPUT}"
