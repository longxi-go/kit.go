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
	"regexp"
	"time"
)

const (
	emptyPatternFormat      = "%w: pattern is empty"
	patternMismatchFormat   = "%w: value does not match pattern %q"
	tokenParseErrorFormat   = "%w: %w"
	conflictingValuesFormat = "%w: conflicting values for field %d"
)

var (
	// ErrInvalidPattern identifies an empty, unsupported, or ambiguous pattern.
	ErrInvalidPattern = errors.New("datetime: invalid pattern")
	// ErrParse identifies input that cannot be parsed by a formatter.
	ErrParse = errors.New("datetime: parse error")
	// ErrInvalidLocation identifies a nil location passed to ParseInLocation.
	ErrInvalidLocation = errors.New("datetime: invalid location")
	// ErrNilFormatter identifies parsing with a nil or uninitialized formatter.
	ErrNilFormatter = errors.New("datetime: nil formatter")
)

// DateTimeFormatter formats and parses time values using the documented Java-style
// pattern subset. A formatter created by New is immutable and can be shared
// between goroutines. Parsing with a nil receiver or the zero value returns
// ErrNilFormatter.
type DateTimeFormatter struct {
	pattern  string
	segments []patternSegment
	tokens   []patternSegment
	parser   *regexp.Regexp
}

// New compiles a supported Java-style pattern into an immutable formatter.
func New(pattern string) (*DateTimeFormatter, error) {
	if pattern == "" {
		return nil, fmt.Errorf(emptyPatternFormat, ErrInvalidPattern)
	}

	segments, err := parsePattern(pattern)
	if err != nil {
		return nil, err
	}

	parser, tokens, err := compileParser(segments)
	if err != nil {
		return nil, err
	}

	return &DateTimeFormatter{
		pattern:  pattern,
		segments: segments,
		tokens:   tokens,
		parser:   parser,
	}, nil
}

// Pattern returns the source pattern used to construct the formatter.
func (formatter *DateTimeFormatter) Pattern() string {
	if formatter == nil {
		return ""
	}

	return formatter.pattern
}

// Format returns value formatted with the compiled pattern.
func (formatter *DateTimeFormatter) Format(value time.Time) string {
	if formatter == nil {
		return ""
	}

	return formatSegments(formatter.segments, value)
}

// Parse parses value. If the pattern has no zone offset, the result uses UTC.
// Date fields not present in the pattern default to year 0, January 1. Time fields
// default to midnight. Invalid calendar values are rejected.
func (formatter *DateTimeFormatter) Parse(value string) (time.Time, error) {
	return formatter.parse(value, time.UTC)
}

// ParseInLocation parses value using location when the pattern has no zone offset.
// An offset present in the input determines the parsed time's fixed location.
func (formatter *DateTimeFormatter) ParseInLocation(
	value string,
	location *time.Location,
) (time.Time, error) {
	if location == nil {
		return time.Time{}, ErrInvalidLocation
	}

	return formatter.parse(value, location)
}

func (formatter *DateTimeFormatter) parse(
	value string,
	defaultLocation *time.Location,
) (time.Time, error) {
	if formatter == nil || formatter.parser == nil {
		return time.Time{}, ErrNilFormatter
	}

	matches := formatter.parser.FindStringSubmatch(value)
	if matches == nil {
		return time.Time{}, fmt.Errorf(patternMismatchFormat, ErrParse, formatter.pattern)
	}

	// FindStringSubmatch puts the complete match before the token captures.
	captures := matches[1:]
	fields := make(map[dateField]int, len(formatter.tokens))
	for index, token := range formatter.tokens {
		parsed, field, err := parseToken(token, captures[index])
		if err != nil {
			return time.Time{}, fmt.Errorf(tokenParseErrorFormat, ErrParse, err)
		}
		if previous, exists := fields[field]; exists && previous != parsed {
			return time.Time{}, fmt.Errorf(conflictingValuesFormat, ErrParse, field)
		}
		fields[field] = parsed
	}

	return resolveParsedFields(fields, defaultLocation)
}
