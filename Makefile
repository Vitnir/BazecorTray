# BazecorTray – build, test and system-wide installation on Linux.
#
#   make                  build the binary
#   sudo make install     install system-wide and enable autostart for all users
#   sudo make uninstall   remove the installation
#
# The same Makefile is shipped in the Linux release archives. There, the
# binary is already built and `sudo make install` only installs it.

PREFIX  ?= /usr/local
BINDIR  ?= $(PREFIX)/bin
UNITDIR ?= $(PREFIX)/lib/systemd/user
APPDIR  ?= $(PREFIX)/share/applications
ICONDIR ?= $(PREFIX)/share/pixmaps
# udev reads rules only from /etc and /usr/lib, not from /usr/local.
UDEVDIR ?= /etc/udev/rules.d
DESTDIR ?=

BIN     := bazecortray
VERSION ?= $(shell git describe --tags --match 'v[0-9]*' 2>/dev/null | sed 's/^v//')
VERSION := $(or $(VERSION),dev)

# In the release archive these files sit next to the Makefile; in the source
# tree they are in packaging/linux/.
SRCDIR  := $(if $(wildcard packaging/linux),packaging/linux,.)
ICON    := $(firstword $(wildcard icon.png bazecortray.png))
GO_SRC  := $(wildcard *.go go.mod go.sum)

.PHONY: all test lint check install uninstall clean

all: $(BIN)

$(BIN): $(GO_SRC)
	go build -trimpath -ldflags "-s -w -X main.appVersion=$(VERSION)" -o $@ .

test:
	go test -race ./...

lint:
	@test -z "$$(gofmt -l .)" || { echo "Not formatted with gofmt:"; gofmt -l .; exit 1; }
	go vet ./...

check: $(BIN)
	./$(BIN) --check

install:
	@test -x $(BIN) || { echo "$(BIN) not found. Run 'make' first, then 'sudo make install'."; exit 1; }
	@test -n "$(DESTDIR)" || test "$$(id -u)" -eq 0 || { echo "Run 'sudo make install'."; exit 1; }
	install -Dm755 $(BIN) $(DESTDIR)$(BINDIR)/$(BIN)
	sed 's|@BINDIR@|$(BINDIR)|' $(SRCDIR)/bazecortray.service.in > $(BIN).service.tmp
	install -Dm644 $(BIN).service.tmp $(DESTDIR)$(UNITDIR)/bazecortray.service
	rm -f $(BIN).service.tmp
	install -Dm644 $(SRCDIR)/70-bazecortray.rules $(DESTDIR)$(UDEVDIR)/70-bazecortray.rules
	install -Dm644 $(SRCDIR)/bazecortray.desktop $(DESTDIR)$(APPDIR)/bazecortray.desktop
	install -Dm644 $(ICON) $(DESTDIR)$(ICONDIR)/bazecortray.png
ifeq ($(DESTDIR),)
	udevadm control --reload
	udevadm trigger --subsystem-match=tty --action=change
	systemctl --global enable bazecortray.service
	@echo
	@echo "Installed. BazecorTray starts at the next login of every user."
	@echo "To start it now in your session, run as your user (without sudo):"
	@echo "  systemctl --user daemon-reload && systemctl --user start bazecortray.service"
endif

uninstall:
	@test -n "$(DESTDIR)" || test "$$(id -u)" -eq 0 || { echo "Run 'sudo make uninstall'."; exit 1; }
ifeq ($(DESTDIR),)
	-systemctl --global disable bazecortray.service
endif
	rm -f $(DESTDIR)$(BINDIR)/$(BIN) \
	      $(DESTDIR)$(UNITDIR)/bazecortray.service \
	      $(DESTDIR)$(UDEVDIR)/70-bazecortray.rules \
	      $(DESTDIR)$(APPDIR)/bazecortray.desktop \
	      $(DESTDIR)$(ICONDIR)/bazecortray.png
ifeq ($(DESTDIR),)
	udevadm control --reload
	@echo
	@echo "Removed. Running instances keep running until logout, or stop them with:"
	@echo "  systemctl --user stop bazecortray.service"
endif

clean:
	rm -f $(BIN) coverage.out
