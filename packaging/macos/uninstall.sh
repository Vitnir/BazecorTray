#!/bin/sh
# Removes BazecorTray. Run with:
#   sudo /Applications/BazecorTray.app/Contents/Resources/uninstall.sh
set -eu
if [ "$(id -u)" -ne 0 ]; then
  echo "Run with sudo." >&2
  exit 1
fi
agent=/Library/LaunchAgents/de.faier.bazecortray.plist
uid=$(stat -f %u /dev/console)
if [ "$uid" -ne 0 ]; then
  launchctl bootout "gui/$uid" "$agent" >/dev/null 2>&1 || :
fi
rm -f "$agent"
rm -rf /Applications/BazecorTray.app
pkgutil --forget de.faier.bazecortray >/dev/null 2>&1 || :
echo "BazecorTray removed. User settings in ~/.config/bazecortray are kept."
