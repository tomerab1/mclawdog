package runner

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"com.tomerab1.mclawdog/internal/models"
)

type ExecRunner struct{}

func NewExecRunner() *ExecRunner {
	return &ExecRunner{}
}

func (r *ExecRunner) Run(command string, dir string) (int, <-chan Line, <-chan Result, error) {
	args := strings.Fields(command)
	if len(args) == 0 {
		return 0, nil, nil, fmt.Errorf("empty command")
	}

	cmd := exec.Command(args[0], args[1:]...)
	if dir != "" {
		cmd.Dir = dir
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 0, nil, nil, fmt.Errorf("stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return 0, nil, nil, fmt.Errorf("stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return 0, nil, nil, fmt.Errorf("start command: %w", err)
	}

	lines := make(chan Line)
	resultCh := make(chan Result, 1)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			lines <- Line{Text: scanner.Text(), Level: models.LogLevelStdout}
		}
	}()

	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			lines <- Line{Text: scanner.Text(), Level: models.LogLevelStderr}
		}
	}()

	go func() {
		wg.Wait()
		close(lines)

		err := cmd.Wait()
		exitCode := 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			}
		}

		resultCh <- Result{
			PID:      cmd.Process.Pid,
			ExitCode: exitCode,
			Err:      err,
		}
		close(resultCh)
	}()

	return cmd.Process.Pid, lines, resultCh, nil
}
