package tools

import (
	"fmt"
)

type Executor interface {
	Execute() string
	Name() string
}

type Runner struct {
	tools map[string]Executor
}

func NewRunner(executors ...Executor) *Runner {
	runner := new(Runner)
	runner.tools = make(map[string]Executor, len(executors))
	for _, e := range executors {
		runner.tools[e.Name()] = e
	}

	return runner
}

func (r Runner) RunTool(name string) (string, error) {
	if e, ok := r.tools[name]; ok {
		return e.Execute(), nil
	}

	return "", fmt.Errorf("missing tool with name %s", name)
}
