// os/exec's Start returns at the child's exec, not at its exit: the child's status pipe is
// close-on-exec also where its descriptor is below the child's stdin (syscall's forkExec
// moved it with dup, which clears that on 9front: Start hung with a child that waits for us).
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

func main() {
	if len(os.Args) > 1 {
		io.Copy(io.Discard, os.Stdin) // until the parent closes its end
		return
	}
	// a pipe above some descriptors that are free again when Start makes its own
	var hold []*os.File
	for i := 0; i < 8; i++ {
		f, err := os.Open("/dev/null")
		if err != nil {
			fmt.Println("FAIL startpipe:", err)
			os.Exit(1)
		}
		hold = append(hold, f)
	}
	r, w, err := os.Pipe()
	if err != nil {
		fmt.Println("FAIL startpipe:", err)
		os.Exit(1)
	}
	for _, f := range hold {
		f.Close()
	}
	c := exec.Command(os.Args[0], "child")
	c.Stdin = r
	started := make(chan error, 1)
	go func() { started <- c.Start() }()
	select {
	case err = <-started:
	case <-time.After(10 * time.Second):
		err = fmt.Errorf("Start waits for the child's exit")
	}
	w.Close()
	if err != nil {
		fmt.Println("FAIL startpipe:", err)
		os.Exit(1)
	}
	if err := c.Wait(); err != nil {
		fmt.Println("FAIL startpipe: Wait:", err)
		os.Exit(1)
	}
	fmt.Println("ok startpipe")
}
