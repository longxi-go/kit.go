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
)

type patternSymbol byte

const (
	literalSymbol patternSymbol = 0

	yearSymbol            patternSymbol = 'y'
	monthSymbol           patternSymbol = 'M'
	standaloneMonthSymbol patternSymbol = 'L'
	daySymbol             patternSymbol = 'd'
	hour24Symbol          patternSymbol = 'H'
	hour12Symbol          patternSymbol = 'h'
	minuteSymbol          patternSymbol = 'm'
	secondSymbol          patternSymbol = 's'
	fractionSymbol        patternSymbol = 'S'
	meridiemSymbol        patternSymbol = 'a'
	weekdaySymbol         patternSymbol = 'E'
	isoOffsetSymbol       patternSymbol = 'X'
	rfc822OffsetSymbol    patternSymbol = 'Z'
)

const (
	patternQuote        = '\''
	firstASCIIUppercase = 'A'
	lastASCIIUppercase  = 'Z'
	firstASCIILowercase = 'a'
	lastASCIILowercase  = 'z'
	firstASCIIDigit     = '0'
	lastASCIIDigit      = '9'
	positiveSign        = '+'

	singleFieldWidth          = 1
	twoDigitWidth             = 2
	shortNameWidth            = 3
	fullNameWidth             = 4
	englishAbbreviationLength = 3
	maxYearTokenWidth         = 4
	maxUnprefixedYear         = 9999
	firstYearOfEra            = 1
	maxFractionDigits         = 9
	maxYearDigits             = 9
	twoDigitYearBase          = 2000
	twoDigitYearModulus       = 100
	hoursPerHalfDay           = 12
	decimalBase               = 10
	meridiemAMText            = "AM"
	meridiemPMText            = "PM"
)

const (
	unterminatedLiteralFormat    = "%w: unterminated quoted literal at byte %d"
	unsupportedTokenFormat       = "%w: unsupported token %q"
	ambiguousNumericFieldsFormat = "%w: multiple variable-width fields in one numeric run are ambiguous"
	conflictingHourFieldsFormat  = "%w: 12-hour and 24-hour fields cannot be combined"
	missingHour12FieldFormat     = "%w: AM/PM requires a 12-hour field"
)

type patternSegment struct {
	literal string
	symbol  patternSymbol
	width   int
}

func parsePattern(pattern string) ([]patternSegment, error) {
	var segments []patternSegment
	var literalText strings.Builder
	for index := 0; index < len(pattern); {
		current := pattern[index]
		if current == patternQuote {
			literal, next, err := readQuotedLiteral(pattern, index)
			if err != nil {
				return nil, err
			}
			literalText.WriteString(literal)
			index = next
			continue
		}

		if !isPatternLetter(current) {
			// Pattern letters and quotes are ASCII. Copy the other bytes
			// verbatim so UTF-8 literals retain their original encoding.
			literalText.WriteByte(current)
			index++
			continue
		}

		segments = flushLiteral(segments, &literalText)
		end := index + 1
		for end < len(pattern) && pattern[end] == current {
			end++
		}

		segment := patternSegment{
			symbol: patternSymbol(current),
			width:  end - index,
		}
		if err := validatePatternToken(segment); err != nil {
			return nil, err
		}
		segments = append(segments, segment)
		index = end
	}
	segments = flushLiteral(segments, &literalText)

	if err := validatePatternFields(segments); err != nil {
		return nil, err
	}

	return segments, nil
}

func readQuotedLiteral(pattern string, start int) (string, int, error) {
	if start+1 < len(pattern) && pattern[start+1] == patternQuote {
		return string(patternQuote), start + 2, nil
	}

	var literal strings.Builder
	for index := start + 1; index < len(pattern); index++ {
		if pattern[index] != patternQuote {
			literal.WriteByte(pattern[index])
			continue
		}

		if index+1 < len(pattern) && pattern[index+1] == patternQuote {
			literal.WriteByte(patternQuote)
			index++
			continue
		}

		return literal.String(), index + 1, nil
	}

	return "", 0, fmt.Errorf(unterminatedLiteralFormat, ErrInvalidPattern, start)
}

func flushLiteral(segments []patternSegment, literal *strings.Builder) []patternSegment {
	if literal.Len() == 0 {
		return segments
	}

	segments = append(segments, patternSegment{
		literal: literal.String(),
	})
	literal.Reset()
	return segments
}

func validatePatternToken(segment patternSegment) error {
	width := segment.width
	valid := false
	switch segment.symbol {
	case yearSymbol:
		valid = width >= singleFieldWidth && width <= maxYearTokenWidth
	case monthSymbol, standaloneMonthSymbol, weekdaySymbol:
		valid = width >= singleFieldWidth && width <= fullNameWidth
	case daySymbol, hour24Symbol, hour12Symbol, minuteSymbol, secondSymbol:
		valid = width == singleFieldWidth || width == twoDigitWidth
	case fractionSymbol:
		valid = width >= singleFieldWidth && width <= maxFractionDigits
	case meridiemSymbol, rfc822OffsetSymbol:
		valid = width == singleFieldWidth
	case isoOffsetSymbol:
		valid = width >= isoHourWidth && width <= isoColonWidth
	}
	if !valid {
		return fmt.Errorf(unsupportedTokenFormat, ErrInvalidPattern, strings.Repeat(string(segment.symbol), width))
	}

	return nil
}

func validatePatternFields(segments []patternSegment) error {
	var has24Hour bool
	var has12Hour bool
	var hasAmPm bool
	var variableNumberInRun bool

	for _, segment := range segments {
		if segment.symbol == literalSymbol {
			// A literal with a non-digit separates numeric fields. A literal
			// consisting of digits alone cannot identify a unique split.
			for _, value := range segment.literal {
				if value < firstASCIIDigit || value > lastASCIIDigit {
					variableNumberInRun = false
					break
				}
			}
			continue
		}

		switch segment.symbol {
		case hour24Symbol:
			has24Hour = true
		case hour12Symbol:
			has12Hour = true
		case meridiemSymbol:
			hasAmPm = true
		}

		switch segment.symbol {
		case isoOffsetSymbol, rfc822OffsetSymbol:
			// A sign or Z separates the offset from preceding digits. X can
			// end with two or four digits, so a following variable field
			// can still make that run ambiguous.
			variableNumberInRun = segment.symbol == isoOffsetSymbol && segment.width == isoHourWidth
		default:
			if !isNumericField(segment) {
				variableNumberInRun = false
				continue
			}
			if !isVariableNumber(segment) {
				continue
			}
			if variableNumberInRun {
				return fmt.Errorf(ambiguousNumericFieldsFormat, ErrInvalidPattern)
			}
			variableNumberInRun = true
		}
	}

	if has12Hour && has24Hour {
		return fmt.Errorf(conflictingHourFieldsFormat, ErrInvalidPattern)
	}
	if hasAmPm && !has12Hour {
		return fmt.Errorf(missingHour12FieldFormat, ErrInvalidPattern)
	}

	return nil
}

func isNumericField(segment patternSegment) bool {
	switch segment.symbol {
	case monthSymbol, standaloneMonthSymbol:
		return segment.width <= twoDigitWidth
	case yearSymbol, daySymbol, hour24Symbol, hour12Symbol, minuteSymbol, secondSymbol, fractionSymbol:
		return true
	default:
		return false
	}
}

func isVariableNumber(segment patternSegment) bool {
	switch segment.symbol {
	case yearSymbol:
		return segment.width != twoDigitWidth
	case monthSymbol, standaloneMonthSymbol, daySymbol, hour24Symbol, hour12Symbol, minuteSymbol, secondSymbol:
		return segment.width == singleFieldWidth
	default:
		return false
	}
}

func isPatternLetter(value byte) bool {
	uppercase := value >= firstASCIIUppercase && value <= lastASCIIUppercase
	lowercase := value >= firstASCIILowercase && value <= lastASCIILowercase
	return uppercase || lowercase
}
