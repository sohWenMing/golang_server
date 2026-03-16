#!/bin/bash

set -euo pipefail

read -p "Enter version tagging number: " VERSION

echo "Version entered: ${VERSION}"

registry_res=$(
    curl -s https://hub.docker.com/v2/repositories/nindgabeet/finance_server/tags/?page_size=100
)

if echo "${registry_res}" | grep -q "object not found"; then
    echo "no golang server repository found: proceeding ..."
else
    if echo "${registry_res}" | jq -r '.results[].name' | grep -xq "${VERSION}"; then
        echo "version is already used, please pick another"
    else
        echo "ok, we can proceed with this version"
    fi

fi

# isfound=$(
#     curl -s https://hub.docker.com/v2/repositories/nindgabeet/finance_server/tags/?page_size=100 \  |
#         jq -r '.results[].name' 2>/dev/null | grep -xc "${VERSION}" || true
# )
#
# if [[ isfound -eq 0 ]]; then
#     echo "version not used, creating version"
# else
#     echo "version was already used, please select another version for tagging"
# fi
#
#
# if [[ ${numfound} -eq 0 ]]; then
#     echo "version was found, exiting"
# fi

# echo "numfound: ${numfound}"

# first thing we want to do, is to take in argument from the user, for the tagging version
# we would always want to build two images, one latest, one with version
# then after that we would want to push both to the registry
