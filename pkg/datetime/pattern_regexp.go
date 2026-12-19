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
	"regexp"
	"strings"
	"time"
)

const (
	regexpStart       = '^'
	regexpEnd         = '$'
	regexpGroupStart  = '('
	regexpGroupEnd    = ')'
	regexpAlternation = "|"

	offsetSignPattern       = "[" + string(positiveSign) + string(negativeOffset) + "]"
	signedHoursPattern      = offsetSignPattern + twoASCIIDigitsPattern
	optionalMinutePattern   = "(?:" + twoASCIIDigitsPattern + ")?"
	rfc822OffsetPattern     = signedHoursPattern + twoASCIIDigitsPattern
	isoHourOffsetPattern    = utcDesignator + regexpAlternation + signedHoursPattern + optionalMinutePattern
	isoCompactOffsetPattern = utcDesignator + regexpAlternation + rfc822OffsetPattern
	isoColonOffsetPattern   = utcDesignator + regexpAlternation +
		signedHoursPattern + offsetSeparator + twoASCIIDigitsPattern

	asciiDigitsPattern        = "[" + string(firstASCIIDigit) + "-" + string(lastASCIIDigit) + "]"
	twoASCIIDigitsPattern     = asciiDigitsPattern + asciiDigitsPattern
	exactDigitsPatternFormat  = asciiDigitsPattern + "{%d}"
	digitRangePatternFormat   = asciiDigitsPattern + "{%d,%d}"
	expandedYearPatternFormat = "(?:" + exactDigitsPatternFormat + regexpAlternation +
		"\\" + string(positiveSign) + digitRangePatternFormat + ")"
	compileParserErrorFormat = "%w: cannot compile parser: %v"
)

var (
	shortMonthPattern, fullMonthPattern     = monthNamePatterns()
	shortWeekdayPattern, fullWeekdayPattern = weekdayNamePatterns()
)

func compileParser(segments []patternSegment) (*regexp.Regexp, []patternSegment, error) {
	var expression strings.Builder
	expression.WriteByte(regexpStart)

	tokens := make([]patternSegment, 0, len(segments))
	for _, segment := range segments {
		if segment.symbol == literalSymbol {
			expression.WriteString(regexp.QuoteMeta(segment.literal))
			continue
		}

		expression.WriteByte(regexpGroupStart)
		expression.WriteString(tokenPattern(segment))
		expression.WriteByte(regexpGroupEnd)
		tokens = append(tokens, segment)
	}
	expression.WriteByte(regexpEnd)

	parser, err := regexp.Compile(expression.String())
	if err != nil {
		return nil, nil, fmt.Errorf(compileParserErrorFormat, ErrInvalidPattern, err)
	}

	return parser, tokens, nil
}

// Pattern validation runs before this step, so only supported symbols and widths arrive here.
func tokenPattern(segment patternSegment) string {
	width := segment.width
	switch segment.symbol {
	case yearSymbol:
		switch width {
		case twoDigitWidth:
			return twoASCIIDigitsPattern
		case maxYearTokenWidth:
			return fmt.Sprintf(expandedYearPatternFormat, width, width+1, maxYearDigits)
		}
		return fmt.Sprintf(digitRangePatternFormat, width, maxYearDigits)
	case monthSymbol, standaloneMonthSymbol:
		switch width {
		case singleFieldWidth, twoDigitWidth:
			return numericPattern(width)
		case shortNameWidth:
			return shortMonthPattern
		default:
			return fullMonthPattern
		}
	case daySymbol, hour24Symbol, hour12Symbol, minuteSymbol, secondSymbol:
		return numericPattern(width)
	case fractionSymbol:
		return fmt.Sprintf(exactDigitsPatternFormat, width)
	case meridiemSymbol:
		return meridiemAMText + regexpAlternation + meridiemPMText
	case weekdaySymbol:
		if width == fullNameWidth {
			return fullWeekdayPattern
		}
		return shortWeekdayPattern
	case isoOffsetSymbol:
		return isoOffsetPattern(width)
	case rfc822OffsetSymbol:
		return rfc822OffsetPattern
	default:
		return ""
	}
}

func monthNamePatterns() (string, string) {
	var shortNames, fullNames []string
	for month := time.January; month <= time.December; month++ {
		name := month.String()
		shortNames = append(shortNames, englishName(name, true))
		fullNames = append(fullNames, name)
	}

	return strings.Join(shortNames, regexpAlternation), strings.Join(fullNames, regexpAlternation)
}

func weekdayNamePatterns() (string, string) {
	var shortNames, fullNames []string
	for day := time.Sunday; day <= time.Saturday; day++ {
		name := day.String()
		shortNames = append(shortNames, englishName(name, true))
		fullNames = append(fullNames, name)
	}

	return strings.Join(shortNames, regexpAlternation), strings.Join(fullNames, regexpAlternation)
}

func numericPattern(width int) string {
	if width == singleFieldWidth {
		return fmt.Sprintf(digitRangePatternFormat, singleFieldWidth, twoDigitWidth)
	}
	return twoASCIIDigitsPattern
}

func isoOffsetPattern(width int) string {
	switch width {
	case isoHourWidth:
		return isoHourOffsetPattern
	case isoCompactWidth:
		return isoCompactOffsetPattern
	default:
		return isoColonOffsetPattern
	}
}
