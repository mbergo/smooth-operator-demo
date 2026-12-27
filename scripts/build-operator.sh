#!/bin/sh
# Builds the operator image from its public source at the pinned commit and leaves it
# where k3s imports images on start (./images). Run on the host before `docker compose up`.
set -eu
REF="${SMOOTH_REF:-5f405369cbecee70b9231a3d89e9e9d60f3fd9df}"
cd "$(dirname "$0")/.."
rm -rf .build/smooth-operator && mkdir -p .build
git clone -q https://github.com/mbergo/smooth-operator.git .build/smooth-operator
git -C .build/smooth-operator checkout -q "$REF"
docker build -q -t smooth-operator:demo .build/smooth-operator
docker save smooth-operator:demo -o images/smooth-operator.tar
echo "image saved: images/smooth-operator.tar ($(git -C .build/smooth-operator rev-parse --short HEAD))"
