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
	"strconv"
	"time"
)

type dateField uint8

const (
	yearField dateField = iota
	monthField
	dayField
	hour24Field
	hour12Field
	minuteField
	secondField
	nanosecondField
	meridiemField
	weekdayField
	offsetField
)

const (
	firstHour12     = 1
	firstDayOfMonth = 1
	meridiemPMValue = 1

	parseUnsupportedTokenFormat = "unsupported token %q"
	hour12RangeFormat           = "%w: 12-hour clock value is outside %d..%d"
	fieldOutOfRangeFormat       = "%w: date or time field is out of range"
	weekdayMismatchFormat       = "%w: weekday does not match calendar date"
	invalidEnglishMonthFormat   = "invalid English month name %q"
	invalidEnglishWeekdayFormat = "invalid English weekday name %q"
	invalidYearOfEraMessage     = "year of era must be positive"
)

func parseToken(segment patternSegment, value string) (int, dateField, error) {
	var field dateField
	var parsed int
	var err error

	switch segment.symbol {
	case yearSymbol:
		field = yearField
		parsed, err = strconv.Atoi(value)
		if err != nil {
			break
		}
		if segment.width == twoDigitWidth {
			parsed += twoDigitYearBase
		}
		if parsed < firstYearOfEra {
			return 0, 0, errors.New(invalidYearOfEraMessage)
		}
	case monthSymbol, standaloneMonthSymbol:
		field = monthField
		if segment.width <= twoDigitWidth {
			parsed, err = strconv.Atoi(value)
		} else {
			parsed, err = parseMonth(value, segment.width)
		}
	case daySymbol:
		field = dayField
		parsed, err = strconv.Atoi(value)
	case hour24Symbol:
		field = hour24Field
		parsed, err = strconv.Atoi(value)
	case hour12Symbol:
		field = hour12Field
		parsed, err = strconv.Atoi(value)
	case minuteSymbol:
		field = minuteField
		parsed, err = strconv.Atoi(value)
	case secondSymbol:
		field = secondField
		parsed, err = strconv.Atoi(value)
	case fractionSymbol:
		field = nanosecondField
		parsed, err = parseFraction(value)
	case meridiemSymbol:
		field = meridiemField
		if value == meridiemPMText {
			parsed = meridiemPMValue
		}
	case weekdaySymbol:
		field = weekdayField
		parsed, err = parseWeekday(value, segment.width)
	case isoOffsetSymbol, rfc822OffsetSymbol:
		field = offsetField
		parsed, err = parseOffset(value)
	default:
		return 0, 0, fmt.Errorf(parseUnsupportedTokenFormat, segment.symbol)
	}
	if err != nil {
		return 0, 0, err
	}

	return parsed, field, nil
}

func resolveParsedFields(fields map[dateField]int, defaultLocation *time.Location) (time.Time, error) {
	year := fieldOrDefault(fields, yearField, 0)
	month := time.Month(fieldOrDefault(fields, monthField, int(time.January)))
	day := fieldOrDefault(fields, dayField, firstDayOfMonth)
	hour := fieldOrDefault(fields, hour24Field, 0)
	minute := fieldOrDefault(fields, minuteField, 0)
	second := fieldOrDefault(fields, secondField, 0)
	nanosecond := fieldOrDefault(fields, nanosecondField, 0)

	if hour12, found := fields[hour12Field]; found {
		if hour12 < firstHour12 || hour12 > hoursPerHalfDay {
			return time.Time{}, fmt.Errorf(hour12RangeFormat, ErrParse, firstHour12, hoursPerHalfDay)
		}
		hour = hour12 % hoursPerHalfDay
		if fields[meridiemField] == meridiemPMValue {
			hour += hoursPerHalfDay
		}
	}

	location := defaultLocation
	if offset, found := fields[offsetField]; found {
		location = time.FixedZone(formatZoneName(offset), offset)
	}

	parsed := time.Date(year, month, day, hour, minute, second, nanosecond, location)
	// time.Date normalizes out-of-range fields and may shift a local time
	// across a DST gap. The supplied calendar and clock fields must survive.
	parsedYear, parsedMonth, parsedDay := parsed.Date()
	parsedHour, parsedMinute, parsedSecond := parsed.Clock()
	sameDate := parsedYear == year && parsedMonth == month && parsedDay == day
	sameClock := parsedHour == hour && parsedMinute == minute && parsedSecond == second
	if !sameDate || !sameClock || parsed.Nanosecond() != nanosecond {
		return time.Time{}, fmt.Errorf(fieldOutOfRangeFormat, ErrParse)
	}
	if weekday, found := fields[weekdayField]; found && int(parsed.Weekday()) != weekday {
		return time.Time{}, fmt.Errorf(weekdayMismatchFormat, ErrParse)
	}

	return parsed, nil
}

func fieldOrDefault(fields map[dateField]int, field dateField, defaultValue int) int {
	if value, exists := fields[field]; exists {
		return value
	}

	return defaultValue
}

func parseMonth(value string, width int) (int, error) {
	for month := time.January; month <= time.December; month++ {
		name := englishName(month.String(), width == shortNameWidth)
		if value == name {
			return int(month), nil
		}
	}

	return 0, fmt.Errorf(invalidEnglishMonthFormat, value)
}

func parseWeekday(value string, width int) (int, error) {
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		name := englishName(weekday.String(), width < fullNameWidth)
		if value == name {
			return int(weekday), nil
		}
	}

	return 0, fmt.Errorf(invalidEnglishWeekdayFormat, value)
}

func parseFraction(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	for digits := len(value); digits < maxFractionDigits; digits++ {
		parsed *= decimalBase
	}

	return parsed, nil
}
