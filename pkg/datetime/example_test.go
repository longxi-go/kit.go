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

package datetime_test

import (
	"fmt"
	"time"

	"github.com/longxi-go/kit.go/pkg/datetime"
)

func ExampleTimeUnit() {
	duration := datetime.Seconds.Duration(2)
	seconds := datetime.Seconds.Convert(1500 * time.Millisecond)
	minutes := datetime.Seconds.ConvertValue(2, datetime.Minutes)

	fmt.Println(duration, seconds, minutes)
	// Output: 2s 1 120
}

func ExampleDateTimeFormatter() {
	formatter, err := datetime.New("yyyy-MM-dd HH:mm:ss XXX")
	if err != nil {
		fmt.Println(err)
		return
	}

	location := time.FixedZone("UTC+08", 8*60*60)
	value := time.Date(2026, time.December, 19, 15, 7, 5, 0, location)
	fmt.Println(formatter.Format(value))

	parsed, err := formatter.Parse("2026-12-19 15:07:05 +08:00")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(parsed.Format("15:04:05"))
	// Output:
	// 2026-12-19 15:07:05 +08:00
	// 15:07:05
}

func ExampleDateTime() {
	value := time.Date(2026, time.December, 19, 15, 7, 5, 0, time.UTC)
	fmt.Println(datetime.DateTime().Format(value))
	// Output: 2026-12-19 15:07:05
}
