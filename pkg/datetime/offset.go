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

import (
	"fmt"
	"strings"
	"time"
)

const (
	isoHourWidth    = 1
	isoCompactWidth = 2
	isoColonWidth   = 3

	utcDesignator   = "Z"
	utcZoneName     = "UTC"
	negativeOffset  = '-'
	offsetSeparator = ":"

	secondsPerMinute  = int(time.Minute / time.Second)
	secondsPerHour    = int(time.Hour / time.Second)
	minutesPerHour    = int(time.Hour / time.Minute)
	maxOffsetHours    = 18
	offsetHourStart   = 1 // Skip the sign.
	offsetMinuteStart = offsetHourStart + twoDigitWidth

	offsetOutOfRangeFormat = "UTC offset %q is outside the supported range"
)

func formatISOOffset(value time.Time, width int) string {
	_, offset := value.Zone()
	if offset/secondsPerMinute == 0 {
		return utcDesignator
	}

	return formatOffset(offset, width)
}

func formatRFC822Offset(value time.Time) string {
	_, offset := value.Zone()
	return formatOffset(offset, isoCompactWidth)
}

func formatOffset(offset int, width int) string {
	// These patterns omit offset seconds. Truncate before choosing the sign
	// so a negative offset smaller than a minute formats as positive zero.
	offsetMinutes := offset / secondsPerMinute
	sign := positiveSign
	if offsetMinutes < 0 {
		sign = negativeOffset
		offsetMinutes = -offsetMinutes
	}

	hours := offsetMinutes / minutesPerHour
	minutes := offsetMinutes % minutesPerHour
	prefix := string(sign) + zeroPad(hours, twoDigitWidth)
	if width == isoHourWidth && minutes == 0 {
		return prefix
	}
	if width == isoColonWidth {
		prefix += offsetSeparator
	}
	return prefix + zeroPad(minutes, twoDigitWidth)
}

func parseOffset(value string) (int, error) {
	if value == utcDesignator {
		return 0, nil
	}

	// The compiled grammar guarantees a sign and two hour digits. Minutes are
	// optional for X, required for XX and Z, and colon-separated for XXX.
	hours := readOffsetDigits(value[offsetHourStart:])
	minutesField := value[offsetMinuteStart:]
	minutesField, _ = strings.CutPrefix(minutesField, offsetSeparator)
	minutes := 0
	if minutesField != "" {
		minutes = readOffsetDigits(minutesField)
	}

	if minutes >= minutesPerHour || hours > maxOffsetHours {
		return 0, fmt.Errorf(offsetOutOfRangeFormat, value)
	}
	// The maximum absolute offset is exactly 18:00.
	if hours == maxOffsetHours && minutes != 0 {
		return 0, fmt.Errorf(offsetOutOfRangeFormat, value)
	}

	offset := hours*secondsPerHour + minutes*secondsPerMinute
	if value[0] == negativeOffset {
		return -offset, nil
	}

	return offset, nil
}

func readOffsetDigits(value string) int {
	return int(value[0]-firstASCIIDigit)*decimalBase + int(value[1]-firstASCIIDigit)
}

func formatZoneName(offset int) string {
	if offset == 0 {
		return utcZoneName
	}

	return utcZoneName + formatOffset(offset, isoColonWidth)
}
