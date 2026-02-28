package protovalid

import (
	"strings"
)

func ToLower() FixerString {
	return &toLower{}
}

func ToUpper() FixerString {
	return &toUpper{}
}

func ToTitle() FixerString {
	return &toTitle{}
}

func Title() FixerString {
	return &title{}
}

func Trim(cutset ...string) FixerString {
	if len(cutset) == 0 {
		return &spaceTrim{}
	}
	return &customTrim{cut: cutset[0]}
}

func Replace(oldnew ...string) FixerString {
	return &replace{replacer: strings.NewReplacer(oldnew...)}
}