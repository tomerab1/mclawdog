package runner

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"sync"

	"com.tomerab1.mclawdog/internal/models"

	"github.com/creack/pty"
)

type PTYRunner struct{}

func NewPTYRunner() *PTYRunner {
	return &PTYRunner{}
}

func (r *PTYRunner) Run(command string, dir string) (int, io.WriteCloser, <-chan Line, <-chan Result, error) {
	cmd, err := shellCmd(command, dir)
	if err != nil {
		return 0, nil, nil, nil, err
	}

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 24, Cols: 120})
	if err != nil {
		return 0, nil, nil, nil, fmt.Errorf("start pty: %w", err)
	}

	lines := make(chan Line)
	resultCh := make(chan Result, 1)

	var readDone sync.WaitGroup
	readDone.Add(1)

	go r.readOutput(ptmx, lines, &readDone)
	go r.awaitExit(cmd, ptmx, lines, resultCh, &readDone)

	return cmd.Process.Pid, ptmx, lines, resultCh, nil
}

func (r *PTYRunner) readOutput(ptmx io.Reader, lines chan<- Line, done *sync.WaitGroup) {
	defer done.Done()
	scanner := bufio.NewScanner(ptmx)
	for scanner.Scan() {
		lines <- Line{Text: scanner.Text(), Level: models.LogLevelStdout}
	}
}

func (r *PTYRunner) awaitExit(cmd *exec.Cmd, ptmx io.Closer, lines chan<- Line, resultCh chan<- Result, readDone *sync.WaitGroup) {
	err := cmd.Wait()
	ptmx.Close()

	// Wait for readOutput to finish draining before closing the channel.
	readDone.Wait()
	close(lines)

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
}
