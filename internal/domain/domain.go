// package domain consists of commonly used types across the project.
package domain

import "sync/atomic"

type Action struct {
	FileName  string
	SrcPath   string
	ToDelete  bool
	DestPaths []string
}

type RunRes struct {
	Successful atomic.Uint64
	Error      atomic.Uint64
}

func (r *RunRes) IncrementSuccessful() {
	r.Successful.Add(1)
}

func (r *RunRes) IncrementError() {
	r.Error.Add(1)
}
