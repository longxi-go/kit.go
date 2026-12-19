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
	"errors"
	"fmt"
	"math"
	"time"
)

const (
	unsupportedUnixUnitFormat = "%w: %s"
	unixInputRangeFormat      = "%w: %d %s"
	unixResultRangeFormat     = "%w: cannot represent time in %s"
)

var (
	// ErrUnsupportedUnixUnit identifies a unit outside the supported Unix timestamp scales.
	ErrUnsupportedUnixUnit = errors.New("datetime: unsupported Unix timestamp unit")
	// ErrUnixOutOfRange identifies a timestamp outside the destination type's range.
	ErrUnixOutOfRange = errors.New("datetime: Unix timestamp out of range")

	unixEpoch = time.Unix(0, 0).UTC()
)

// In returns value represented in location. A nil location leaves value unchanged.
func In(value time.Time, location *time.Location) time.Time {
	if location == nil {
		return value
	}

	return value.In(location)
}

// FromUnix converts a Unix timestamp in a fixed unit to a local time.Time.
// ErrUnixOutOfRange indicates that the timestamp has no representable instant
// with a consistent UTC calendar on this platform.
func FromUnix(value int64, unit TimeUnit) (time.Time, error) {
	switch unit {
	case Seconds:
		result := time.Unix(value, 0)
		if !validUnixSeconds(result, value) {
			return time.Time{}, fmt.Errorf(unixInputRangeFormat, ErrUnixOutOfRange, value, unit)
		}
		return result, nil
	case Milliseconds:
		return time.UnixMilli(value), nil
	case Microseconds:
		return time.UnixMicro(value), nil
	case Nanoseconds:
		return time.Unix(0, value), nil
	default:
		return time.Time{}, fmt.Errorf(unsupportedUnixUnitFormat, ErrUnsupportedUnixUnit, unit)
	}
}

// Unix converts value to a Unix timestamp in a fixed unit. Subunit precision
// rounds down, including before the Unix epoch. Unix returns ErrUnixOutOfRange
// if the result cannot fit in an int64 or the second count cannot be converted
// back to a time.Time with a consistent UTC calendar.
func Unix(value time.Time, unit TimeUnit) (int64, error) {
	if unit == Seconds {
		seconds := value.Unix()
		if !validUnixSeconds(value, seconds) {
			return 0, fmt.Errorf(unixResultRangeFormat, ErrUnixOutOfRange, unit)
		}
		return seconds, nil
	}

	// Compare instants before calling the standard-library conversions, whose
	// results are undefined outside int64. The last bucket includes subunit time.
	switch unit {
	case Milliseconds:
		if fitsUnixRange(value, time.UnixMilli(math.MinInt64), time.UnixMilli(math.MaxInt64), time.Millisecond) {
			return value.UnixMilli(), nil
		}
	case Microseconds:
		if fitsUnixRange(value, time.UnixMicro(math.MinInt64), time.UnixMicro(math.MaxInt64), time.Microsecond) {
			return value.UnixMicro(), nil
		}
	case Nanoseconds:
		if fitsUnixRange(value, time.Unix(0, math.MinInt64), time.Unix(0, math.MaxInt64), time.Nanosecond) {
			return value.UnixNano(), nil
		}
	default:
		return 0, fmt.Errorf(unsupportedUnixUnitFormat, ErrUnsupportedUnixUnit, unit)
	}

	return 0, fmt.Errorf(unixResultRangeFormat, ErrUnixOutOfRange, unit)
}

func fitsUnixRange(value, minimum, lastBucket time.Time, unit time.Duration) bool {
	return !value.Before(minimum) && value.Before(lastBucket.Add(unit))
}

func validUnixSeconds(value time.Time, seconds int64) bool {
	beforeEpoch := seconds < 0
	if value.Before(unixEpoch) != beforeEpoch {
		return false
	}

	// At the representational extremes the stored seconds or calendar view can
	// wrap. Both must agree with the timestamp's position relative to the epoch.
	utc := value.UTC()
	year, month, day := utc.Date()
	if (year < unixEpoch.Year()) != beforeEpoch {
		return false
	}
	hour, minute, second := utc.Clock()
	reconstructed := time.Date(year, month, day, hour, minute, second, utc.Nanosecond(), time.UTC)
	return reconstructed.Equal(value)
}
