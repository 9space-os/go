#!/bin/bash
# Go for 9front, built on Linux: the host toolchain from go/ (src/make.bash, bootstrapped
# with the host's Go), then cmd and std for GOOS=plan9 GOARCH=$objtype with it
# (go/bin/plan9_$A, go/pkg/tool/plan9_$A). scripts/install.sh makes the tree for 9front.
# usage: [objtype=386|amd64|arm64|riscv64] scripts/build.sh   (HOST=0: skip make.bash if go/bin/go
#        is there, and keep build/gocache)
set -e
TOP=$(cd "$(dirname "$0")/.." && pwd)
A=${objtype:-amd64}
case $A in 386|amd64|arm64|riscv64) ;; *) echo "build.sh: objtype=$A: no port" >&2; exit 1 ;; esac
export GOROOT_BOOTSTRAP=${GOROOT_BOOTSTRAP:-$(go env GOROOT)}
cd "$TOP/go/src"
# the host toolchain: unless HOST=0 and it is there
made=0
if [ "${HOST:-1}" = 1 ] || [ ! -x "$TOP/go/bin/go" ]; then
	env -u GOROOT -u GOOS -u GOARCH ./make.bash
	made=1
fi
G=$TOP/go/bin/go
# a cache of its own, emptied whenever make.bash ran: for a release VERSION (go1.27.4)
# cmd/go knows the compiler by its version only, so objects of the old compiler and
# assembler would be taken (references to symbols the port renamed)
export GOCACHE=$TOP/build/gocache
[ $made = 0 ] || rm -rf "$GOCACHE"
GOOS=plan9 GOARCH=$A CGO_ENABLED=0 GOFLAGS= "$G" install std cmd
echo "build.sh: $TOP/go/bin/plan9_$A, $TOP/go/pkg/tool/plan9_$A"
