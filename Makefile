# BazecorTray – build, test and system-wide installation on Linux.
#
#   make                  build the binary
#   sudo make install     install system-wide and enable autostart for all users
#   sudo make uninstall   remove the installation
#
# The same Makefile is shipped in the Linux release archives. There, the
# binary is already built and `sudo make install` only installs it.

PREFIX   ?= /usr/local
BINDIR   ?= $(PREFIX)/bin
UNITDIR  ?= $(PREFIX)/lib/systemd/user
APPDIR   ?= $(PREFIX)/share/applications
ICONDIR  ?= $(PREFIX)/share/icons/hicolor
METADIR  ?= $(PREFIX)/share/metainfo
MANDIR   ?= $(PREFIX)/share/man/man1
# udev reads rules only from /etc and /usr/lib, not from /usr/local.
UDEVDIR  ?= /etc/udev/rules.d
DESTDIR  ?=

APPID    := de.faier.bazecortray
BIN      := bazecortray
ICONSIZES := 48 128 256 512

# The release archive carries its version in the file VERSION; in the source
# tree it is derived from the latest tag.
VERSION  ?= $(shell cat VERSION 2>/dev/null || git describe --tags --match 'v[0-9]*' 2>/dev/null | sed 's/^v//')
VERSION  := $(or $(VERSION),dev)
DATE     := $(shell date -u +%Y-%m-%d)

# In the release archive these files sit next to the Makefile; in the source
# tree they are in packaging/.
SRCDIR   := $(if $(wildcard packaging/linux),packaging/linux,.)
ASSETDIR := $(if $(wildcard packaging/assets),packaging/assets,.)
GO_SRC   := $(wildcard *.go go.mod go.sum internal/*/*.go)

# Linux binaries need no C libraries; build them without cgo and as
# position-independent executable for full ASLR.
ifeq ($(shell uname -s),Linux)
export CGO_ENABLED ?= 0
BUILDMODE := -buildmode=pie
endif

.PHONY: all test lint check install uninstall clean

all: $(BIN)

$(BIN): $(GO_SRC)
	go build $(BUILDMODE) -trimpath -ldflags "-s -w -X main.appVersion=$(VERSION)" -o $@ .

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
	sed -e 's|@VERSION@|$(VERSION)|' -e 's|@DATE@|$(DATE)|' $(SRCDIR)/$(APPID).metainfo.xml.in > $(BIN).metainfo.tmp
	install -Dm644 $(BIN).metainfo.tmp $(DESTDIR)$(METADIR)/$(APPID).metainfo.xml
	rm -f $(BIN).service.tmp $(BIN).metainfo.tmp
	install -Dm644 $(SRCDIR)/70-bazecortray.rules $(DESTDIR)$(UDEVDIR)/70-bazecortray.rules
	install -Dm644 $(SRCDIR)/bazecortray.1 $(DESTDIR)$(MANDIR)/bazecortray.1
	install -Dm644 $(SRCDIR)/$(APPID).desktop $(DESTDIR)$(APPDIR)/$(APPID).desktop
	$(foreach s,$(ICONSIZES),install -Dm644 $(ASSETDIR)/icon-$(s).png $(DESTDIR)$(ICONDIR)/$(s)x$(s)/apps/bazecortray.png;)
ifeq ($(DESTDIR),)
	-gtk-update-icon-cache -q -t $(ICONDIR)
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
	      $(DESTDIR)$(APPDIR)/$(APPID).desktop \
	      $(DESTDIR)$(METADIR)/$(APPID).metainfo.xml \
	      $(DESTDIR)$(MANDIR)/bazecortray.1 \
	      $(foreach s,$(ICONSIZES),$(DESTDIR)$(ICONDIR)/$(s)x$(s)/apps/bazecortray.png)
ifeq ($(DESTDIR),)
	-gtk-update-icon-cache -q -t $(ICONDIR)
	udevadm control --reload
	@echo
	@echo "Removed. Running instances keep running until logout, or stop them with:"
	@echo "  systemctl --user stop bazecortray.service"
endif

clean:
	rm -f $(BIN) coverage.out
