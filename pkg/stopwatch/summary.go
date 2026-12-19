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
	"fmt"
	"strings"
)

const (
	stopwatchSummaryFormat       = "Stopwatch: total time = %.9f s"
	stopwatchSummaryWithIDFormat = "Stopwatch %q: total time = %.9f s"
	taskTableSeparator           = "---------------------------------------------"
	taskTableHeading             = "s         %     Task name"
	percentageScale              = 100
)

// Summary returns the stopwatch identifier and cumulative elapsed time.
func (sw *Stopwatch) Summary() string {
	if sw.id == "" {
		return fmt.Sprintf(stopwatchSummaryFormat, sw.totalDuration.Seconds())
	}
	return fmt.Sprintf(stopwatchSummaryWithIDFormat, sw.id, sw.totalDuration.Seconds())
}

// PrettyPrint returns the summary followed by one row for each retained task.
// Percentages are zero when the cumulative duration is zero.
func (sw *Stopwatch) PrettyPrint() string {
	var output strings.Builder
	output.WriteString(sw.Summary())
	output.WriteByte('\n')
	output.WriteString(taskTableSeparator)
	output.WriteByte('\n')
	output.WriteString(taskTableHeading)
	output.WriteByte('\n')
	output.WriteString(taskTableSeparator)
	output.WriteByte('\n')

	for _, task := range sw.tasks {
		percentage := float64(0)
		if sw.totalDuration > 0 {
			percentage = float64(task.Duration) / float64(sw.totalDuration) * percentageScale
		}
		_, _ = fmt.Fprintf(
			&output,
			"%-9.9f %5.0f%%  %s\n",
			task.Duration.Seconds(),
			percentage,
			task.Name,
		)
	}
	return output.String()
}

// String implements fmt.Stringer with the stopwatch's formatted task table.
func (sw *Stopwatch) String() string {
	return sw.PrettyPrint()
}
