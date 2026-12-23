package utils

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/tui"
)

type ViewSelector struct {
	owner *session.SessionModule

	Filter      string
	filterName  string
	Expression  *regexp.Regexp
	excludeName string
	exclude     *regexp.Regexp

	SortField  string
	Sort       string
	SortSymbol string
	sortFields map[string]bool
	sortName   string
	sortParser string
	sortParse  *regexp.Regexp

	Limit     int
	limitName string
}

func ViewSelectorFor(m *session.SessionModule, prefix string, sortFields []string, defExpression string) *ViewSelector {
	parser := "(" + strings.Join(sortFields, "|") + ") (desc|asc)"
	s := &ViewSelector{
		owner:       m,
		filterName:  prefix + ".filter",
		excludeName: prefix + ".exclude",
		sortName:    prefix + ".sort",
		sortParser:  parser,
		sortParse:   regexp.MustCompile(parser),
		limitName:   prefix + ".limit",
	}

	m.AddParam(session.NewStringParameter(s.filterName, "", "", "Defines a regular expression filter for "+prefix))
	m.AddParam(session.NewStringParameter(s.excludeName, "", "", "Hide rows in "+prefix+" if any field matches this regular expression, even when the filter matches."))
	m.AddParam(session.NewStringParameter(
		s.sortName,
		defExpression,
		s.sortParser,
		"Defines sorting field ("+strings.Join(sortFields, ", ")+") and direction (asc or desc) for "+prefix))

	m.AddParam(session.NewIntParameter(s.limitName, "0", "Defines limit for "+prefix))

	s.parseSorting()

	return s
}

func (s *ViewSelector) parseFilter() (err error) {
	if err, s.Filter = s.owner.StringParam(s.filterName); err != nil {
		return
	}

	if s.Expression, err = compileFilter(s.Expression, s.Filter); err != nil {
		return err
	}
	err, exclude := s.owner.StringParam(s.excludeName)
	if err != nil {
		return err
	}
	s.exclude, err = compileFilter(s.exclude, exclude)
	return err
}

func compileFilter(current *regexp.Regexp, pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	if current != nil && current.String() == pattern {
		return current, nil
	}
	return regexp.Compile(pattern)
}

// Matches selects a display row. An exclusion on any field takes precedence.
func (s *ViewSelector) Matches(fields ...string) bool {
	if s.Expression == nil && s.exclude == nil {
		return true
	}
	matched := s.Expression == nil
	for _, field := range fields {
		if s.exclude != nil && s.exclude.MatchString(field) {
			return false
		}
		if !matched && s.Expression.MatchString(field) {
			matched = true
		}
	}
	return matched
}

func (s *ViewSelector) parseSorting() (err error) {
	expr := ""
	if err, expr = s.owner.StringParam(s.sortName); err != nil {
		return
	}

	tokens := s.sortParse.FindAllStringSubmatch(expr, -1)
	if tokens == nil {
		return fmt.Errorf("expression '%s' doesn't parse", expr)
	}

	s.SortField = tokens[0][1]
	s.Sort = tokens[0][2]
	s.SortSymbol = tui.Blue("▾")
	if s.Sort == "asc" {
		s.SortSymbol = tui.Blue("▴")
	}

	return
}

func (s *ViewSelector) Update() (err error) {
	if err = s.parseFilter(); err != nil {
		return
	} else if err = s.parseSorting(); err != nil {
		return
	} else if err, s.Limit = s.owner.IntParam(s.limitName); err != nil {
		return
	}
	return
}
