#!/usr/bin/env sh

SCRIPT=$(readlink -f "$0")
SCRIPTPATH=$(dirname "$SCRIPT")
NAME=softeamapps/storysdk-backend
REGISTRY_HOST=registry.gitlab.com

if [ -z "$CI_COMMIT_SHORT_SHA" ]; then
  CI_COMMIT_SHORT_SHA=$(git log -n 1 --pretty=format:'%h')
fi

FULLVERSION=`cat $SCRIPTPATH/VERSION`-${CI_COMMIT_SHORT_SHA}

if [ -z "$VERSION" ]; then
  VERSION=${FULLVERSION}
fi

DOCKER_IMAGE=${REGISTRY_HOST}/${NAME}:${VERSION}

if [ "$ONLY_VERSION" ]; then
  echo ${VERSION} && exit 0
fi

echo ${DOCKER_IMAGE} && exit 0
