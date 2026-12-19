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
	"math"
	"time"
)

// TimeUnit identifies a fixed unit used to convert numeric values and durations.
// Days is always 24 hours and does not represent a local calendar day.
type TimeUnit uint8

const (
	Nanoseconds TimeUnit = iota
	Microseconds
	Milliseconds
	Seconds
	Minutes
	Hours
	Days
)

const (
	hoursPerDay            = 24
	dayDuration            = hoursPerDay * time.Hour
	unknownTimeUnitName    = "unknown"
	timeUnitGoStringFormat = "TimeUnit(%s)"
)

type timeUnitDefinition struct {
	name   string
	factor time.Duration
}

var timeUnitDefinitions = [...]timeUnitDefinition{
	Nanoseconds: {
		name:   "nanoseconds",
		factor: time.Nanosecond,
	},
	Microseconds: {
		name:   "microseconds",
		factor: time.Microsecond,
	},
	Milliseconds: {
		name:   "milliseconds",
		factor: time.Millisecond,
	},
	Seconds: {
		name:   "seconds",
		factor: time.Second,
	},
	Minutes: {
		name:   "minutes",
		factor: time.Minute,
	},
	Hours: {
		name:   "hours",
		factor: time.Hour,
	},
	Days: {
		name:   "days",
		factor: dayDuration,
	},
}

// Valid reports whether the unit is one of the declared TimeUnit values.
func (unit TimeUnit) Valid() bool {
	return int(unit) < len(timeUnitDefinitions)
}

// String returns the lower-case plural unit name, or "unknown" for an invalid value.
func (unit TimeUnit) String() string {
	if !unit.Valid() {
		return unknownTimeUnitName
	}

	return timeUnitDefinitions[unit].name
}

// GoString returns a descriptive representation for formatted debugging output.
func (unit TimeUnit) GoString() string {
	return fmt.Sprintf(timeUnitGoStringFormat, unit.String())
}

// Duration converts value in this unit to time.Duration.
// Values outside time.Duration's range saturate at its minimum or maximum.
// An invalid unit returns zero.
func (unit TimeUnit) Duration(value int64) time.Duration {
	factor := unit.factor()
	if factor == 0 {
		return 0
	}

	return time.Duration(saturatingMultiply(value, factor))
}

// Convert converts duration to this unit, truncating fractional units toward zero.
// An invalid unit returns zero.
func (unit TimeUnit) Convert(duration time.Duration) int64 {
	factor := unit.factor()
	if factor == 0 {
		return 0
	}

	return int64(duration) / factor
}

// ConvertValue converts value from source to the receiver unit.
// Fractional units are truncated toward zero and overflow saturates at int64 limits.
// An invalid source or target unit returns zero.
func (unit TimeUnit) ConvertValue(value int64, source TimeUnit) int64 {
	targetFactor := unit.factor()
	sourceFactor := source.factor()
	if targetFactor == 0 || sourceFactor == 0 {
		return 0
	}

	if sourceFactor > targetFactor {
		return saturatingMultiply(value, sourceFactor/targetFactor)
	}

	return value / (targetFactor / sourceFactor)
}

// Sleep pauses the current goroutine for value units.
// Negative values return immediately, following time.Sleep behavior.
func (unit TimeUnit) Sleep(value int64) {
	time.Sleep(unit.Duration(value))
}

func (unit TimeUnit) factor() int64 {
	if !unit.Valid() {
		return 0
	}

	return int64(timeUnitDefinitions[unit].factor)
}

func saturatingMultiply(value int64, factor int64) int64 {
	if value > 0 && value > math.MaxInt64/factor {
		return math.MaxInt64
	}
	if value < 0 && value < math.MinInt64/factor {
		return math.MinInt64
	}

	return value * factor
}
