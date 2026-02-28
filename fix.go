package protovalid

import (
	"strings"
)

type toLower struct{}

func (f *toLower) Fix(s string) string {
	return strings.ToLower(s)
}

type toUpper struct{}

func (f *toUpper) Fix(s string) string {
	return strings.ToUpper(s)
}

type toTitle struct{}

func (f *toTitle) Fix(s string) string {
	return strings.ToTitle(s)
}

type title struct{}

func (f *title) Fix(s string) string {
	return strings.Title(s)
}

type spaceTrim struct {}

func (f *spaceTrim) Fix(s string) string {
	return strings.TrimSpace(s)
}

type customTrim struct {
	cut string
}

func (f *customTrim) Fix(s string) string {
	return strings.Trim(s, f.cut)
}

type replace struct {
	replacer *strings.Replacer
}

func (f *replace) Fix(s string) string {
	return f.replacer.Replace(s)
}
