// system call arguments: calls with two adjacent int arguments (dup's old and new,
// create's mode and perm), checked by their effect. On riscv64 the kernel reads such
// ints packed, 4 bytes each (ARG in 9/riscv64/dat.h), on the other arches one 8-byte
// slot each; a mismatch between Go and the kernel fails here, not in some later call
package main

import (
	"fmt"
	"os"
	"syscall"
)

func fail(f string, a ...any) {
	fmt.Printf("FAIL sysargs: "+f+"\n", a...)
	os.Exit(1)
}

func main() {
	// dup(old, new): the copy must be at new, and read the same file
	fd, err := syscall.Open("/dev/sysname", syscall.O_RDONLY)
	if err != nil {
		fail("open: %v", err)
	}
	nfd, err := syscall.Dup(fd, 17)
	if err != nil || nfd != 17 {
		fail("dup(%d, 17) = %d, %v", fd, nfd, err)
	}
	a, b := make([]byte, 64), make([]byte, 64)
	na, _ := syscall.Pread(fd, a, 0)
	nb, _ := syscall.Pread(17, b, 0)
	if na <= 0 || na != nb || string(a[:na]) != string(b[:nb]) {
		fail("fd %d and 17 read %q and %q", fd, a[:na], b[:nb])
	}
	syscall.Close(17)
	syscall.Close(fd)

	// create(name, mode, perm): the file must have perm, and be open for mode
	name := fmt.Sprintf("/tmp/sysargs.%d", os.Getpid())
	cfd, err := syscall.Create(name, syscall.O_RDWR, 0640)
	if err != nil {
		fail("create: %v", err)
	}
	defer os.Remove(name)
	if _, err := syscall.Pwrite(cfd, []byte("x"), 0); err != nil {
		fail("create's mode: write: %v", err)
	}
	syscall.Close(cfd)
	st, err := os.Stat(name)
	if err != nil {
		fail("stat: %v", err)
	}
	if st.Mode().Perm() != 0640 {
		fail("create's perm: %v, want -rw-r-----", st.Mode().Perm())
	}
	fmt.Println("ok sysargs")
}
