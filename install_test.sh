#!/bin/sh
# Checks install.sh's choice of release file, what it says without a build and how it installs
# WebKitGTK 6, by loading its functions without running it.
#
#   sh install_test.sh
set -eu

here=$(cd "$(dirname "$0")" && pwd)
failed=0

INSTALL_SH_LIB=1
# shellcheck source=install.sh
. "$here/install.sh"

check() {
	if [ "$2" = "$3" ]; then
		echo "ok: $1"
	else
		echo "FAIL: $1: got '$2', want '$3'"
		failed=1
	fi
}

release_files x86_64
check "amd64 fetches from the latest release" "$asset / $base" \
	"shade-linux-amd64 / https://github.com/$REPO/releases/latest/download"
for machine in aarch64 arm64; do
	told=$( (release_files $machine) 2>&1 && echo "and it went on" || true)
	case $told in
	*"and it went on"*) echo "FAIL: $machine goes on"; failed=1 ;;
	*"ainda não há Shade para Linux arm64"*) echo "ok: $machine stops, told there is no build" ;;
	*) echo "FAIL: $machine is told: $told"; failed=1 ;;
	esac
done
check "another machine has no files" "$( (release_files riscv64) 2>/dev/null && echo some || echo none)" none

# A machine whose package manager is apt, dnf or pacman, recorded in $calls.
calls=$(mktemp)
log=$(mktemp)
bin=$(mktemp -d)
trap 'rm -rf "$calls" "$log" "$bin"' EXIT
manager=
works=1
installed=6.0
command() { case " $manager " in *" $2 "*) ;; *) return 1 ;; esac; }
has_webkit() { [ "$works" = 1 ] && grep -q "$installed" "$calls"; }
for fake in apt-get dnf pacman; do
	printf '#!/bin/sh\necho "%s $*" >>"%s"\ncat\necho "erro do %s"\nexit 1\n' "$fake" "$calls" "$fake" >"$bin/$fake"
	chmod +x "$bin/$fake"
done
PATH=$bin:$PATH

installs() { # MANAGER WANT
	manager=$1
	: >"$calls"
	echo "the rest of the script" | install_webkit "$log" >/dev/null
	check "$1 installs WebKitGTK 6" "$(tail -n 1 "$calls")" "$2"
	check "$1 leaves the script's stdin alone" "$(grep -c 'rest of the script' "$log")" 0
}
installs apt-get "apt-get install -yq libwebkitgtk-6.0-4"
installs dnf "dnf install -yq webkitgtk6.0"
installs pacman "pacman -S --needed --noconfirm webkitgtk-6.0"

installed="^dnf"
installs "apt-get dnf" "dnf install -yq webkitgtk6.0"
installed=there

for package in $(sed -n '/webkitPackages = /,/^}/s/^\t{"[a-z]*", "\([^"]*\)".*/\1/p' "$here/internal/window/open.go"); do
	grep -q " $package\$" "$here/install.sh" && echo "ok: $package is the window's" && continue
	echo "FAIL: install.sh doesn't install $package, which the window names"
	failed=1
done

works=0
manager=pacman
told=$(install_webkit "$log" && echo "and it went on")
case $told in
*"não consegui instalar o WebKitGTK 6"*"erro do pacman"*"and it went on") echo "ok: a failed package install doesn't stop Shade's" ;;
*) echo "FAIL: a failed package install says: $told"; failed=1 ;;
esac

works=1
echo there >"$calls"
install_webkit "$log"
check "nothing is installed where WebKitGTK 6 is" "$(cat "$calls")" there

exit $failed
