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
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestStopwatchRecordsTasksAndAccumulatesDuration(t *testing.T) {
	watch := New("startup")
	if err := watch.Start("load configuration"); err != nil {
		t.Fatal(err)
	}
	if !watch.Running() {
		t.Fatal("stopwatch is not running after Start")
	}
	if got := watch.CurrentTask(); got != "load configuration" {
		t.Fatalf("CurrentTask() = %q", got)
	}
	if err := watch.Stop(); err != nil {
		t.Fatal(err)
	}

	if watch.Running() {
		t.Fatal("stopwatch is running after Stop")
	}
	if got := watch.CurrentTask(); got != "" {
		t.Fatalf("CurrentTask() after Stop = %q", got)
	}

	tasks := watch.Tasks()
	if len(tasks) != 1 {
		t.Fatalf("len(Tasks()) = %d, want 1", len(tasks))
	}
	if tasks[0].Name != "load configuration" {
		t.Fatalf("task name = %q", tasks[0].Name)
	}
	if tasks[0].Duration < 0 {
		t.Fatalf("task duration = %s, want non-negative", tasks[0].Duration)
	}
	if got := watch.Total(); got != tasks[0].Duration {
		t.Fatalf("Total() = %s, want task duration %s", got, tasks[0].Duration)
	}
	if got := watch.TotalMilliseconds(); got != watch.Total().Milliseconds() {
		t.Fatalf("TotalMilliseconds() = %d, want %d", got, watch.Total().Milliseconds())
	}
	if got := watch.TotalSeconds(); got != watch.Total().Seconds() {
		t.Fatalf("TotalSeconds() = %f, want %f", got, watch.Total().Seconds())
	}
}

func TestStopwatchRejectsInvalidTransitions(t *testing.T) {
	var watch Stopwatch
	if err := watch.Stop(); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("Stop() while idle = %v, want ErrNotRunning", err)
	}
	if err := watch.Start("first"); err != nil {
		t.Fatal(err)
	}
	if err := watch.Start("second"); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("Start() while running = %v, want ErrAlreadyRunning", err)
	}
	if got := watch.CurrentTask(); got != "first" {
		t.Fatalf("CurrentTask() after rejected Start = %q, want first task", got)
	}
	if err := watch.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestStopwatchZeroValueRecordsTasks(t *testing.T) {
	var watch Stopwatch
	if err := watch.Start("zero value"); err != nil {
		t.Fatal(err)
	}
	if err := watch.Stop(); err != nil {
		t.Fatal(err)
	}
	if got := watch.TaskCount(); got != 1 {
		t.Fatalf("TaskCount() = %d, want 1", got)
	}
}

func TestStopwatchCanDisableTaskRetention(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const (
			retained = "retained before disabling"
			resumed  = "retained after re-enabling"
		)
		var watch Stopwatch
		record := func(name string, duration time.Duration) {
			t.Helper()
			if err := watch.Start(name); err != nil {
				t.Fatal(err)
			}
			time.Sleep(duration)
			if err := watch.Stop(); err != nil {
				t.Fatal(err)
			}
		}
		record(retained, time.Millisecond)

		watch.SetKeepTaskList(false)
		record("unretained", 2*time.Millisecond)
		if got, want := watch.TaskCount(), 1; got != want {
			t.Fatalf("TaskCount() after disabling retention = %d, want %d", got, want)
		}
		if task, ok := watch.LastTask(); !ok || task.Name != retained {
			t.Fatalf("LastTask() after disabling retention = (%+v, %t), want %q", task, ok, retained)
		}

		watch.SetKeepTaskList(true)
		record(resumed, 4*time.Millisecond)
		if got, want := watch.TaskCount(), 2; got != want {
			t.Fatalf("TaskCount() after re-enabling retention = %d, want %d", got, want)
		}
		if got := watch.Tasks()[1].Name; got != resumed {
			t.Fatalf("last retained task = %q, want %q", got, resumed)
		}
		if got, want := watch.Total(), 7*time.Millisecond; got != want {
			t.Fatalf("Total() = %s, want %s including the unretained task", got, want)
		}
	})
}

func TestStopwatchTasksReturnsCopy(t *testing.T) {
	watch := New("")
	if err := watch.Start("original"); err != nil {
		t.Fatal(err)
	}
	if err := watch.Stop(); err != nil {
		t.Fatal(err)
	}

	tasks := watch.Tasks()
	tasks[0].Name = "changed"
	if got := watch.Tasks()[0].Name; got != "original" {
		t.Fatalf("stored task name = %q, want original", got)
	}
}

func TestStopwatchLastTaskReportsAbsence(t *testing.T) {
	var watch Stopwatch
	if _, ok := watch.LastTask(); ok {
		t.Fatal("LastTask() reported a task before any task completed")
	}
}

func TestStopwatchSummaryAndPrettyPrint(t *testing.T) {
	watch := New("startup")
	if err := watch.Start("load configuration"); err != nil {
		t.Fatal(err)
	}
	if err := watch.Stop(); err != nil {
		t.Fatal(err)
	}

	if got := watch.ID(); got != "startup" {
		t.Fatalf("ID() = %q", got)
	}
	if got := watch.TaskCount(); got != 1 {
		t.Fatalf("TaskCount() = %d, want 1", got)
	}
	if task, ok := watch.LastTask(); !ok || task.Name != "load configuration" {
		t.Fatalf("LastTask() = (%+v, %t)", task, ok)
	}
	if task, ok := watch.LastTask(); !ok || task.Duration < 0 {
		t.Fatalf("LastTask() duration = (%s, %t)", task.Duration, ok)
	}
	if !strings.Contains(watch.Summary(), `Stopwatch "startup"`) {
		t.Fatalf("Summary() = %q", watch.Summary())
	}
	if !strings.Contains(watch.PrettyPrint(), "load configuration") {
		t.Fatalf("PrettyPrint() = %q", watch.PrettyPrint())
	}
	if watch.String() != watch.PrettyPrint() {
		t.Fatal("String() does not match PrettyPrint()")
	}
}

func TestStopwatchSummaryWithoutID(t *testing.T) {
	var watch Stopwatch
	if got, want := watch.Summary(), "Stopwatch: total time = 0.000000000 s"; got != want {
		t.Fatalf("Summary() = %q, want %q", got, want)
	}
}
