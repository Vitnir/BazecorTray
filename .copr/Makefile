# Called by Fedora COPR (package source "SCM", build method "make srpm"):
#   make -f .copr/Makefile srpm outdir=<dir> spec=<spec>
# Builds the source RPM for the latest GitHub release. COPR runs this target
# as root in a Fedora build environment with network access.

REPO    := https://github.com/Vitnir/BazecorTray
outdir  ?= $(CURDIR)
SPEC_IN := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))../packaging/rpm/bazecortray.spec.in

.PHONY: srpm
srpm:
	# COPR runs this target as root; locally the tools must already be installed.
	if [ "$$(id -u)" -eq 0 ]; then dnf -y install curl rpm-build rpmdevtools; fi
	# The redirect target of /releases/latest names the latest release tag.
	version=$$(curl -fsSI $(REPO)/releases/latest | sed -n 's|^location: .*/tag/v\([0-9][0-9.]*\)\r*$$|\1|Ip'); \
	test -n "$$version" || { echo "cannot determine the latest release" >&2; exit 1; }; \
	sed -e "s|@VERSION@|$$version|g" -e "s|@DATE@|$$(LC_ALL=C date -u '+%a %b %d %Y')|g" \
	  $(SPEC_IN) > $(outdir)/bazecortray.spec
	spectool -g -C $(outdir) $(outdir)/bazecortray.spec
	rpmbuild -bs --define "_sourcedir $(outdir)" --define "_srcrpmdir $(outdir)" $(outdir)/bazecortray.spec
