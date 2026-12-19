// Copyright © 2026-present the longxi-go/kit.go authors. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package stopwatch

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

var (
	// ErrAlreadyRunning is returned when Start is called before the current task stops.
	ErrAlreadyRunning = errors.New("stopwatch is already running")
	// ErrNotRunning is returned when Stop is called without an active task.
	ErrNotRunning = errors.New("stopwatch is not running")
)

// Task records the name and elapsed time of one completed stopwatch task.
type Task struct {
	Name     string
	Duration time.Duration
}

// Stopwatch measures sequential tasks and their cumulative elapsed time.
//
// The zero value is ready to use and retains completed tasks. Stopwatch is not
// safe for concurrent use. A caller that shares it between goroutines must
// provide synchronization.
type Stopwatch struct {
	id            string
	discardTasks  bool
	running       bool
	currentTask   string
	startedAt     time.Time
	tasks         []Task
	totalDuration time.Duration
}

// New creates a stopwatch identified by id. An empty id omits the identifier
// from Summary.
func New(id string) *Stopwatch {
	return &Stopwatch{
		id: id,
	}
}

// Start begins measuring a task. It returns ErrAlreadyRunning while another
// task is active and leaves that task unchanged.
func (sw *Stopwatch) Start(name string) error {
	if sw.running {
		return fmt.Errorf("%w: %q", ErrAlreadyRunning, sw.currentTask)
	}
	sw.currentTask = name
	sw.startedAt = time.Now()
	sw.running = true
	return nil
}

// Stop completes the active task and adds its duration to Total. It returns
// ErrNotRunning when no task is active.
func (sw *Stopwatch) Stop() error {
	if !sw.running {
		return ErrNotRunning
	}

	duration := time.Since(sw.startedAt)
	sw.totalDuration += duration
	if !sw.discardTasks {
		sw.tasks = append(sw.tasks, Task{
			Name:     sw.currentTask,
			Duration: duration,
		})
	}
	sw.running = false
	sw.currentTask = ""
	return nil
}

// Running reports whether a task is currently being measured.
func (sw *Stopwatch) Running() bool {
	return sw.running
}

// CurrentTask returns the active task name, or an empty string when idle.
func (sw *Stopwatch) CurrentTask() string {
	return sw.currentTask
}

// ID returns the identifier supplied to New.
func (sw *Stopwatch) ID() string {
	return sw.id
}

// SetKeepTaskList controls whether subsequently completed tasks are retained.
// Total continues to include their durations when retention is disabled.
func (sw *Stopwatch) SetKeepTaskList(keep bool) {
	sw.discardTasks = !keep
}

// TaskCount returns the number of retained completed tasks.
func (sw *Stopwatch) TaskCount() int {
	return len(sw.tasks)
}

// Tasks returns a copy of the retained completed tasks.
func (sw *Stopwatch) Tasks() []Task {
	return slices.Clone(sw.tasks)
}

// LastTask returns the most recently retained task. The second result reports
// whether the task list contains an entry.
func (sw *Stopwatch) LastTask() (Task, bool) {
	if len(sw.tasks) == 0 {
		return Task{}, false
	}
	return sw.tasks[len(sw.tasks)-1], true
}

// Total returns the sum of all completed task durations, including tasks that
// were not retained in the task list.
func (sw *Stopwatch) Total() time.Duration {
	return sw.totalDuration
}

// TotalMilliseconds returns Total truncated to whole milliseconds.
func (sw *Stopwatch) TotalMilliseconds() int64 {
	return sw.totalDuration.Milliseconds()
}

// TotalSeconds returns Total expressed as fractional seconds.
func (sw *Stopwatch) TotalSeconds() float64 {
	return sw.totalDuration.Seconds()
}
