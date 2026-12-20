package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type config struct {
	isChild  bool
	rootfs   string
	hostname string
	cmdArgs  []string
}

func main() {
	cfg := parseFlags()

	if cfg.isChild {
		child(&cfg)
	} else {
		parent(&cfg)
	}

}

func parseFlags() config {
	var cfg config

	flag.BoolVar(&cfg.isChild, "child", false, "internal flg used to run inside new namespace")
	flag.StringVar(&cfg.rootfs, "rootfs", "./rootfs", "path to the container root filesystem")
	flag.StringVar(&cfg.hostname, "hostname", "mini-container", "hostname inside the container")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: sudo %s [flags] <command> [args...]\n\nFlags:\n", os.Args[0])
		flag.PrintDefaults()
	}

	flag.Parse()
	cfg.cmdArgs = flag.Args()

	if len(cfg.cmdArgs) < 1 {
		flag.Usage()
		os.Exit(1)
	}
	return cfg
}

func parent(cfg *config) {
	absRootfs, err := filepath.Abs(cfg.rootfs)
	must(err)

	reexecArgs := []string{
		"--child",
		"--rootfs=" + absRootfs,
		"--hostname=" + cfg.hostname,
		"--", // Stop flag parsing so container command flags (e.g., -la) pass through untouched
	}

	reexecArgs = append(reexecArgs, cfg.cmdArgs...)
	cmd := exec.Command("/proc/self/exe", reexecArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags:   syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}

	must(cmd.Run())
}

func child(cfg *config) {
	fmt.Printf("Running %v as PID %d\n", cfg.cmdArgs, os.Getpid())

	must(syscall.Sethostname([]byte(cfg.hostname)))
	must(syscall.Chroot(cfg.rootfs))
	must(os.Chdir("/"))

	must(syscall.Mount("proc", "proc", "proc", 0, ""))
	defer syscall.Unmount("proc", 0)

	cmd := exec.Command(cfg.cmdArgs[0], cfg.cmdArgs[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	must(cmd.Run())
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
