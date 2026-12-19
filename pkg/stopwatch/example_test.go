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

package stopwatch_test

import (
	"fmt"

	"github.com/longxi-go/kit.go/pkg/stopwatch"
)

func ExampleNew() {
	watch := stopwatch.New("startup")
	if err := watch.Start("load configuration"); err != nil {
		panic(err)
	}
	if err := watch.Stop(); err != nil {
		panic(err)
	}

	task, found := watch.LastTask()
	fmt.Println(task.Name, found, watch.TaskCount())
	// Output:
	// load configuration true 1
}

func ExampleStopwatch_SetKeepTaskList() {
	var watch stopwatch.Stopwatch
	watch.SetKeepTaskList(false)
	if err := watch.Start("refresh cache"); err != nil {
		panic(err)
	}
	if err := watch.Stop(); err != nil {
		panic(err)
	}

	_, found := watch.LastTask()
	fmt.Println(watch.TaskCount(), found)
	// Output:
	// 0 false
}

func ExampleStopwatch_LastTask() {
	var watch stopwatch.Stopwatch
	for _, name := range []string{"load configuration", "start server"} {
		if err := watch.Start(name); err != nil {
			panic(err)
		}
		if err := watch.Stop(); err != nil {
			panic(err)
		}
	}

	task, found := watch.LastTask()
	fmt.Println(task.Name, found, watch.TaskCount())
	// Output:
	// start server true 2
}
