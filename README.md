# 9front-go

Go for 9front (Plan 9): `plan9/amd64`, `plan9/386` (Go's own ports) and `plan9/arm64`
(new here: Go has no Plan 9 port for arm64), cross-compiled on Linux, for the gcc-built
9front tree (`TREE` of 9space's `dist/paths.env`, branch `main`; the tests take another
with `PLAN9=`). Programs are a.out, as from 6l/8l/7l, and
run on 9front as well. Standard Go only: no cgo (`CGO_ENABLED=0`, as Go has it for
plan9); a program talks to the system through files and 9P, not C libraries.

Log of the port: `NOTES.md`.

## Layout

- `go/`: the Go sources: the release archive go1.27.5.src.tar.gz (`fetch.sh`: `sources.txt`,
  `sha256.txt`, Google's key in `keys/`) as a repository of its own (ignored here), the
  release tagged `go1.27.5`; the port is on its branch `plan9` (`git -C go log go1.27.5..plan9`).
- `patches/go/`: that branch as patches (`scripts/patches.sh` writes them after a commit in
  `go/`); this repository holds the port through them.
- `scripts/build.sh`: the host toolchain (`go/src/make.bash`, bootstrapped with the host's
  Go), then std and cmd for `GOOS=plan9 GOARCH=$objtype`.
- `scripts/install.sh`: the tree for an installed system, `out/$objtype/$objtype/go`
  (`/$objtype/go`), and `out/$objtype/go-plan9-$objtype.tgz`.
- `tests/`: `guest.sh` runs programs in the 9front guest (from toolchain/rust),
  `run.sh` the programs of `tests/prog` (cross-built), `toolchain.sh` the installed
  toolchain in the guest (go run, go build, gofmt, go vet, go test).

## Build

    ./fetch.sh                               # go1.27.5's release archive (signature, sha256) -> go/, patches on branch plan9
    objtype=amd64 scripts/build.sh           # 386, arm64: HOST=0 skips the host toolchain
    objtype=amd64 scripts/install.sh

## Use

Cross-compiling:

    export GOCACHE=$PWD/build/gocache    # the cache scripts/build.sh empties
    GOOS=plan9 GOARCH=arm64 go/bin/go build -o hello hello.go

On 9front (`cd /; tar xzf go-plan9-amd64.tgz`, or the install CD with `GO_OUT`):

    bind -b /amd64/go/bin /bin
    go run hello.go

`go` finds its tree as `/$objtype/go` (linked with `runtime.defaultGOROOT`); no `$GOROOT`
needed. On the live CD `$home` is read-only: `GOCACHE=/tmp/go-build` for the build cache. The first build compiles std in the guest (about two minutes on amd64 under KVM).

## Tests

    objtype=amd64 tests/run.sh          # 14 programs: goroutines, timers, files/exec, TCP, notes, panic, rc environment and exit status
    objtype=arm64 tests/toolchain.sh    # the toolchain in the guest
    tests/nix.sh                        # TREE_NIX (application cores): tests/prog on a TC and through execac on the AC

On the install CD: `dist/bin/mkcd -dev go PROFILE` (or `GO_OUT=$GO_DIR/out/amd64` for
the tree's `sys/src/build/host/guest/mkiso.sh`); the tree's `sys/src/build/host/tests/run.sh go` checks Go on that CD.
