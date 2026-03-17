#!/bin/bash

set -euo pipefail

read -p "Enter version tagging number: " VERSION

echo "Version entered: ${VERSION}"

build_and_push() {
    docker build -f ../cmd/app/Dockerfile -t nindgabeet/golang_server:"${VERSION}" -t nindgabeet/golang_server:latest ../
    docker push nindgabeet/golang_server:"${VERSION}"
    docker push nindgabeet/golang_server:latest
}

registry_res=$(
    curl -s https://hub.docker.com/v2/repositories/nindgabeet/golang_server/tags/?page_size=100
)

if echo "${registry_res}" | grep -q "object not found"; then
    echo "no golang server repository found: proceeding ..."
    build_and_push

else
    if echo "${registry_res}" | jq -r '.results[].name' | grep -xq "${VERSION}"; then
        echo "version is already used, please pick another"
    else
        echo "proceeding with version: ${VERSION}"
        build_and_push
    fi

fi
