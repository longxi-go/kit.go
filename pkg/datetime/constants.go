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

package datetime

const (
	// DatePattern formats a date with a four-digit year and two-digit month/day.
	DatePattern = "yyyy-MM-dd"
	// DateCompactPattern formats a date without separators.
	DateCompactPattern = "yyyyMMdd"
	// DateSlashPattern formats a date with slash separators.
	DateSlashPattern = "yyyy/MM/dd"
	// TimePattern formats a 24-hour time with second precision.
	TimePattern = "HH:mm:ss"
	// TimeCompactPattern formats a 24-hour time without separators.
	TimeCompactPattern = "HHmmss"
	// TimeMillisPattern formats a 24-hour time with millisecond precision.
	TimeMillisPattern = "HH:mm:ss.SSS"
	// DateTimePattern formats a date and time with second precision.
	DateTimePattern = "yyyy-MM-dd HH:mm:ss"
	// DateTimeMillisPattern formats a date and time with millisecond precision.
	DateTimeMillisPattern = "yyyy-MM-dd HH:mm:ss.SSS"
	// DateTimeISO8601Pattern formats a date-time with an ISO-8601 UTC offset.
	DateTimeISO8601Pattern = "yyyy-MM-dd'T'HH:mm:ssXXX"
	// DateTimeCNPattern formats a date and time with Chinese literal labels.
	DateTimeCNPattern = "yyyy年MM月dd日 HH时mm分ss秒"
)

var predefinedFormatters = struct {
	date           *DateTimeFormatter
	dateCompact    *DateTimeFormatter
	dateSlash      *DateTimeFormatter
	time           *DateTimeFormatter
	timeCompact    *DateTimeFormatter
	timeMillis     *DateTimeFormatter
	dateTime       *DateTimeFormatter
	dateTimeMillis *DateTimeFormatter
	iso8601        *DateTimeFormatter
	dateTimeCN     *DateTimeFormatter
}{
	date:           mustNew(DatePattern),
	dateCompact:    mustNew(DateCompactPattern),
	dateSlash:      mustNew(DateSlashPattern),
	time:           mustNew(TimePattern),
	timeCompact:    mustNew(TimeCompactPattern),
	timeMillis:     mustNew(TimeMillisPattern),
	dateTime:       mustNew(DateTimePattern),
	dateTimeMillis: mustNew(DateTimeMillisPattern),
	iso8601:        mustNew(DateTimeISO8601Pattern),
	dateTimeCN:     mustNew(DateTimeCNPattern),
}

// Date returns the immutable predefined date formatter.
func Date() *DateTimeFormatter {
	return predefinedFormatters.date
}

// DateCompact returns the immutable predefined compact-date formatter.
func DateCompact() *DateTimeFormatter {
	return predefinedFormatters.dateCompact
}

// DateSlash returns the immutable predefined slash-separated date formatter.
func DateSlash() *DateTimeFormatter {
	return predefinedFormatters.dateSlash
}

// Time returns the immutable predefined time formatter.
func Time() *DateTimeFormatter {
	return predefinedFormatters.time
}

// TimeCompact returns the immutable predefined compact-time formatter.
func TimeCompact() *DateTimeFormatter {
	return predefinedFormatters.timeCompact
}

// TimeMillis returns the immutable predefined millisecond time formatter.
func TimeMillis() *DateTimeFormatter {
	return predefinedFormatters.timeMillis
}

// DateTime returns the immutable predefined date-time formatter.
func DateTime() *DateTimeFormatter {
	return predefinedFormatters.dateTime
}

// DateTimeMillis returns the immutable predefined millisecond date-time formatter.
func DateTimeMillis() *DateTimeFormatter {
	return predefinedFormatters.dateTimeMillis
}

// ISO8601 returns the immutable predefined ISO-8601 date-time formatter.
func ISO8601() *DateTimeFormatter {
	return predefinedFormatters.iso8601
}

// DateTimeCN returns the immutable predefined Chinese date-time formatter.
func DateTimeCN() *DateTimeFormatter {
	return predefinedFormatters.dateTimeCN
}

func mustNew(pattern string) *DateTimeFormatter {
	formatter, err := New(pattern)
	if err != nil {
		panic(err)
	}

	return formatter
}
