package runner

import (
	"io"

	"com.tomerab1.mclawdog/internal/models"
)

type Line struct {
	Text  string
	Level models.LogLevel
}

type Result struct {
	PID      int
	ExitCode int
	Err      error
}

type Runner interface {
	Run(command string, dir string) (pid int, stdin io.WriteCloser, lines <-chan Line, result <-chan Result, err error)
}
