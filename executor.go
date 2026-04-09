package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Executor struct {
	TrafficCtlPath    string
	TrafficServerPath string
	RunRoot           string
}

func (e *Executor) trafficCtl(args ...string) (string, error) {
	cmdArgs := args
	if e.RunRoot != "" {
		cmdArgs = append([]string{"--run-root=" + e.RunRoot}, args...)
	}
	return e.run(e.TrafficCtlPath, cmdArgs...)
}

func (e *Executor) trafficServer(args ...string) (string, error) {
	return e.run(e.TrafficServerPath, args...)
}

func (e *Executor) run(binary string, args ...string) (string, error) {
	cmd := exec.Command(binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := strings.TrimSpace(stdout.String())
	errOut := strings.TrimSpace(stderr.String())

	if err != nil {
		msg := fmt.Sprintf("command failed: %v", err)
		if errOut != "" {
			msg += "\nstderr: " + errOut
		}
		if out != "" {
			msg += "\nstdout: " + out
		}
		return "", fmt.Errorf("%s", msg)
	}

	if out == "" && errOut != "" {
		return errOut, nil
	}
	return out, nil
}
