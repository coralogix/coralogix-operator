// Package operator starts and stops one operator process of a dry run.
package operator

import (
	"debug/buildinfo"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// DummyAPIKey is the API key that the operator sends to the fake. It is not a credential.
const DummyAPIKey = "upgrade-dryrun-not-a-key"

// longInterval keeps the operator from writing an object again inside one phase.
const longInterval = "86400"

// stopTimeout is how long the operator has to stop after SIGTERM.
const stopTimeout = 10 * time.Second

// CheckPlatform returns an error when the operator binary cannot trust the fake on this platform.
// On macOS, Go reads SSL_CERT_FILE only from Go 1.27; an older binary uses the system verifier and
// rejects the certificate of the fake. Linux always reads SSL_CERT_FILE.
func CheckPlatform(binary string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		return fmt.Errorf("read the Go version of %s: %w", binary, err)
	}
	if !atLeastGo127(info.GoVersion) {
		return fmt.Errorf("the operator %s was built with %s; on macOS it must be built with go1.27 or newer "+
			"to trust the fake API (set GOTOOLCHAIN=go1.27.0+auto, or run the tool on Linux)", binary, info.GoVersion)
	}
	return nil
}

// atLeastGo127 compares a version such as "go1.26.10" with go1.27.
func atLeastGo127(version string) bool {
	rest, ok := strings.CutPrefix(version, "go1.")
	if !ok {
		return false
	}
	minor, _, _ := strings.Cut(rest, ".")
	minor, _, _ = strings.Cut(minor, "rc")
	n, err := strconv.Atoi(minor)
	return err == nil && n >= 27
}

// Config is what one operator process gets. The process gets no other environment of the user:
// never the user's kubeconfig, and never a real API key.
type Config struct {
	Binary     string
	Kubeconfig string   // the kubeconfig of the private API server
	Domain     string   // CORALOGIX_DOMAIN of the fake
	CAFile     string   // the certificate of the fake
	Kinds      []string // kinds that get a long reconcile interval
	LogFile    string
}

// Process is a running operator.
type Process struct {
	cmd     *exec.Cmd
	log     *os.File
	done    chan struct{}
	waitErr error
}

// Start starts the operator.
func Start(cfg Config) (*Process, error) {
	if err := waitForPort(pprofAddress, portWait); err != nil {
		return nil, err
	}
	// The log can hold API text, so only the owner reads it.
	log, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("make the operator log: %w", err)
	}
	cmd := exec.Command(cfg.Binary,
		"--leader-elect=false",
		"--metrics-bind-address=0",
		"--health-probe-bind-address=0",
		"--prometheus-rule-controller=false",
	)
	cmd.Env = environment(cfg)
	cmd.Dir = filepath.Dir(cfg.LogFile)
	cmd.Stdout = log
	cmd.Stderr = log
	// The operator gets its own process group, so Stop also stops what it starts. On Linux it also
	// dies with the tool, so a killed tool leaves no operator that holds the profiler port.
	cmd.SysProcAttr = sysProcAttr()
	if err := cmd.Start(); err != nil {
		_ = log.Close()
		return nil, fmt.Errorf("start the operator: %w", err)
	}
	p := &Process{cmd: cmd, log: log, done: make(chan struct{})}
	go func() {
		p.waitErr = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// pprofAddress is the address of the profiler of every operator version. No flag changes it, so
// only one operator, and so one dry run, can run on a host at a time.
const pprofAddress = "0.0.0.0:8888"

// portWait is how long Start waits for the port, so that the operator of the last phase can stop.
const portWait = 30 * time.Second

// waitForPort waits until the address is free.
func waitForPort(address string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		l, err := net.Listen("tcp", address)
		if err == nil {
			return l.Close()
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the operator needs %s (its profiler, which no flag changes), and the port is in use: "+
				"run one dry run at a time", address)
		}
		time.Sleep(time.Second)
	}
}

// environment is the whole environment of the operator process.
func environment(cfg Config) []string {
	env := []string{
		"KUBECONFIG=" + cfg.Kubeconfig,
		"CORALOGIX_DOMAIN=" + cfg.Domain,
		"CORALOGIX_API_KEY=" + DummyAPIKey,
		"SSL_CERT_FILE=" + cfg.CAFile,
		// On macOS, Go trusts SSL_CERT_FILE instead of the system verifier only from Go 1.27, or
		// with this setting when the go.mod of the operator names an older Go version. Linux
		// always reads SSL_CERT_FILE. An operator built with Go older than 1.27 cannot trust
		// the fake on macOS: run the tool on Linux, or build with Go 1.27 or newer.
		"GODEBUG=x509sslcertoverrideplatform=1",
		"HOME=" + filepath.Dir(cfg.LogFile),
	}
	for _, name := range []string{"PATH", "TMPDIR"} {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	for _, kind := range cfg.Kinds {
		env = append(env, strings.ToUpper(kind)+"_RECONCILE_INTERVAL_SECONDS="+longInterval)
	}
	return env
}

// Exited tells whether the process stopped by itself, such as on a start error.
func (p *Process) Exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// Stop stops the operator: SIGTERM, then SIGKILL after stopTimeout.
func (p *Process) Stop() error {
	defer func() { _ = p.log.Close() }()
	if p.Exited() {
		return p.exitError()
	}
	if err := syscall.Kill(-p.cmd.Process.Pid, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("stop the operator: %w", err)
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(stopTimeout):
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
		<-p.done
		return errors.New("the operator did not stop in time and was killed")
	}
}

// ExitReason says why a process that stopped by itself stopped, such as "exit status 2".
func (p *Process) ExitReason() string {
	if !p.Exited() {
		return ""
	}
	if p.waitErr != nil {
		return p.waitErr.Error()
	}
	return "exit status 0"
}

func (p *Process) exitError() error {
	if p.waitErr != nil {
		return fmt.Errorf("the operator stopped early: %w", p.waitErr)
	}
	return errors.New("the operator stopped early")
}
