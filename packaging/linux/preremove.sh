#!/bin/sh
# Disables the user service for all users before the files are removed.
# rpm passes 0 and dpkg passes "remove" or "purge" on removal; on upgrades the
# service stays enabled.
case "$1" in
  0 | remove | purge) systemctl --global disable bazecortray.service >/dev/null 2>&1 || : ;;
esac
exit 0
