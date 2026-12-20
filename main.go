package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

type config struct {
	isChild  bool
	rootfs   string
	hostname string
	cmdArgs  []string
	memoryMB int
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
	flag.IntVar(&cfg.memoryMB, "memory", 0, "maximum memory limit in MB")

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

	// Create the cgroup BEFORE the child exists, so the child can be born inside it.
	// (Moving it in after Start races: anything it forks before the move stays outside.)
	cgroupPath, cleanup, err := setupCgroup("carracks-"+strconv.Itoa(os.Getpid()), cfg.memoryMB)
	must(err)
	defer cleanup()

	cgDir, err := os.Open(cgroupPath)
	must(err)
	defer cgDir.Close()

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
		// clone3(CLONE_INTO_CGROUP): the child starts life inside the cgroup (Linux 5.7+)
		UseCgroupFD: true,
		CgroupFD:    int(cgDir.Fd()),
	}

	// Start the child process (non-blocking)
	must(cmd.Start())

	// Wait for the child process to exit (blocking)
	must(cmd.Wait())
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

func setupCgroup(containerName string, memLimitMB int) (string, func(), error) {
	cgroupPath := filepath.Join("/sys/fs/cgroup", containerName)

	// 1. Create a cgroup directory for this container
	if err := os.MkdirAll(cgroupPath, 0755); err != nil {
		return "", nil, err
	}

	// 2. Cap maximum memory (in bytes) and disable swap so OOM triggers cleanly
	if memLimitMB > 0 {
		memBytes := strconv.Itoa(memLimitMB * 1024 * 1024)
		if err := os.WriteFile(filepath.Join(cgroupPath, "memory.max"), []byte(memBytes), 0644); err != nil {
			return "", nil, err
		}
		_ = os.WriteFile(filepath.Join(cgroupPath, "memory.swap.max"), []byte("0"), 0644)
	}

	// 3. Cap max processes (prevents fork bombs like `:(){ :|:& };:`)
	if err := os.WriteFile(filepath.Join(cgroupPath, "pids.max"), []byte("64"), 0644); err != nil {
		return "", nil, err
	}

	cleanup := func() {
		_ = os.Remove(cgroupPath)
	}
	return cgroupPath, cleanup, nil
}
