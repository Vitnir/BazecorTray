#!/bin/sh
# Applies the udev rule to connected keyboards and enables the user service
# for all users. The service starts at the next graphical login.
udevadm control --reload >/dev/null 2>&1 || :
udevadm trigger --subsystem-match=tty --action=change >/dev/null 2>&1 || :
systemctl --global enable bazecortray.service >/dev/null 2>&1 || :
exit 0
