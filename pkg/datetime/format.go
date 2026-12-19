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
	"strconv"
	"strings"
	"time"
)

const zeroPaddedNumberFormat = "%0*d"

func formatSegments(segments []patternSegment, value time.Time) string {
	var output strings.Builder
	for _, segment := range segments {
		if segment.symbol == literalSymbol {
			output.WriteString(segment.literal)
			continue
		}

		output.WriteString(formatToken(segment, value))
	}

	return output.String()
}

func formatToken(segment patternSegment, value time.Time) string {
	width := segment.width
	switch segment.symbol {
	case yearSymbol:
		year := value.Year()
		if year <= 0 {
			year = firstYearOfEra - year
		}
		if width == twoDigitWidth {
			return zeroPad(year%twoDigitYearModulus, twoDigitWidth)
		}
		text := zeroPad(year, width)
		if width == maxYearTokenWidth && year > maxUnprefixedYear {
			return string(positiveSign) + text
		}
		return text
	case monthSymbol, standaloneMonthSymbol:
		month := int(value.Month())
		switch width {
		case singleFieldWidth:
			return strconv.Itoa(month)
		case twoDigitWidth:
			return zeroPad(month, width)
		case shortNameWidth:
			return englishName(value.Month().String(), true)
		default:
			return value.Month().String()
		}
	case daySymbol:
		return formatNumber(value.Day(), width)
	case hour24Symbol:
		return formatNumber(value.Hour(), width)
	case hour12Symbol:
		hour := value.Hour() % hoursPerHalfDay
		if hour == 0 {
			hour = hoursPerHalfDay
		}
		return formatNumber(hour, width)
	case minuteSymbol:
		return formatNumber(value.Minute(), width)
	case secondSymbol:
		return formatNumber(value.Second(), width)
	case fractionSymbol:
		nanoseconds := zeroPad(value.Nanosecond(), maxFractionDigits)
		return nanoseconds[:width]
	case meridiemSymbol:
		if value.Hour() >= hoursPerHalfDay {
			return meridiemPMText
		}
		return meridiemAMText
	case weekdaySymbol:
		return englishName(value.Weekday().String(), width < fullNameWidth)
	case isoOffsetSymbol:
		return formatISOOffset(value, width)
	case rfc822OffsetSymbol:
		return formatRFC822Offset(value)
	default:
		return ""
	}
}

func formatNumber(value int, width int) string {
	if width == singleFieldWidth {
		return strconv.Itoa(value)
	}

	return zeroPad(value, width)
}

func zeroPad(value int, width int) string {
	return fmt.Sprintf(zeroPaddedNumberFormat, width, value)
}

func englishName(name string, abbreviated bool) string {
	if abbreviated {
		return name[:englishAbbreviationLength]
	}

	return name
}
