// notes and floating point: goroutines compute with values that live in FP registers
// while the process group gets notes (/proc/n/notepg, each Go proc takes them in the
// runtime's handler); the interrupted FP state must come back with noted (the
// kernel's fpunotify/fpunoted), so two sums computed alike stay equal. It runs itself
// again in a note group of its own (RFNOTEG from the child's first proc on), so that the
// notes reach none but the child's procs (not the rc, not a pipe's other end).
// The child runs with GOMAXPROCS=1: with several procs computing while the notes
// arrive, Go's plan9 runtime fails on every arch (NOTES.md, 2026-11-28: a lost
// wakeup, pread of /dev/bintime -1, a silent end); FPNOTE_STRESS=1 (tests/stress.sh)
// keeps GOMAXPROCS as it is, to show that
package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var stop atomic.Bool

// two variables, so that the compiler cannot make a and b one value
var gx, gy = 1.0000001, 1.0000001

// sums keeps a and b in FP registers through the loop; any lost or
// foreign FP register after a note makes them differ
//
//go:noinline
func sums(seed float64) (n int, bad bool) {
	a, b := seed, seed
	x, y := gx, gy
	for !stop.Load() {
		for i := 0; i < 10000; i++ {
			a = a*x + 0.5
			b = b*y + 0.5
			if a > 1e12 {
				a, b = seed, seed
			}
		}
		if a != b || x != y {
			return n, true
		}
		n++
		// plan9 has no asynchronous preemption: let main post its notes
		// (the sums are in FP registers within the inner loop)
		runtime.Gosched()
	}
	return n, false
}

func main() {
	if os.Getenv("FPNOTE_CHILD") == "" {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), "FPNOTE_CHILD=1")
		if os.Getenv("FPNOTE_STRESS") == "" {
			cmd.Env = append(cmd.Env, "GOMAXPROCS=1")
		}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Rfork: syscall.RFNOTEG}
		if err := cmd.Run(); err != nil {
			fmt.Println("FAIL fpnote:", err)
		}
		return
	}
	c := make(chan os.Signal, 64)
	signal.Notify(c, os.Interrupt)
	go func() {
		for range c {
		}
	}()
	procs := runtime.GOMAXPROCS(0)
	var wg sync.WaitGroup
	var failed atomic.Bool
	for p := 0; p < procs; p++ {
		wg.Add(1)
		go func(p int) {
			defer wg.Done()
			if _, bad := sums(float64(p) + 0.25); bad {
				failed.Store(true)
			}
		}(p)
	}
	f, err := os.OpenFile(fmt.Sprintf("/proc/%d/notepg", os.Getpid()), os.O_WRONLY, 0)
	if err != nil {
		fmt.Println("FAIL fpnote", err)
		return
	}
	notes := 0
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); notes++ {
		f.Write([]byte("interrupt"))
		time.Sleep(2 * time.Millisecond)
	}
	f.Close()
	stop.Store(true)
	wg.Wait()
	if failed.Load() {
		fmt.Println("FAIL fpnote: FP registers changed across a note")
		return
	}
	fmt.Println("ok fpnote", notes, "notes,", procs, "procs")
}
