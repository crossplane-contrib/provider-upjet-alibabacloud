#!/usr/bin/env bash
# Wait for the mount target to finalize while its file system still exists.
# uptest issues non-blocking deletes, so manifest order alone cannot ensure this.
set -euo pipefail

KUBECTL="${KUBECTL:-kubectl}"
MOUNT_TARGET="mounttarget.nas.alibabacloud.crossplane.io/nas-mounttarget"
TIMEOUT="${UPTEST_NAS_MOUNTTARGET_DELETE_TIMEOUT:-5m}"

EXISTING=$("${KUBECTL}" get "${MOUNT_TARGET}" --ignore-not-found -o name)
if [ -z "${EXISTING}" ]; then
  exit 0
fi

"${KUBECTL}" delete "${MOUNT_TARGET}" --wait=false --ignore-not-found
"${KUBECTL}" wait "${MOUNT_TARGET}" --for=delete --timeout="${TIMEOUT}"
