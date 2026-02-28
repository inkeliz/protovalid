package protovalid

import (
	"math/big"
	"regexp"
)

func MatchRegex(pattern string) Validator {
	return &matchRegex{pattern: regexp.MustCompile(pattern)}
}

var (
	_email = MatchRegex("^(((([a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+(\\.([a-zA-Z]|\\d|[!#\\$%&'\\*\\+\\-\\/=\\?\\^_`{\\|}~]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])+)*)|((\\x22)((((\\x20|\\x09)*(\\x0d\\x0a))?(\\x20|\\x09)+)?(([\\x01-\\x08\\x0b\\x0c\\x0e-\\x1f\\x7f]|\\x21|[\\x23-\\x5b]|[\\x5d-\\x7e]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(\\([\\x01-\\x09\\x0b\\x0c\\x0d-\\x7f]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}]))))*(((\\x20|\\x09)*(\\x0d\\x0a))?(\\x20|\\x09)+)?(\\x22)))@((([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])([a-zA-Z]|\\d|-|\\.|_|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*([a-zA-Z]|\\d|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.)+(([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])|(([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])([a-zA-Z]|\\d|-|_|~|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])*([a-zA-Z]|[\\x{00A0}-\\x{D7FF}\\x{F900}-\\x{FDCF}\\x{FDF0}-\\x{FFEF}])))\\.?$")
)

func Email() Validator {
	return _email
}

var (
	_hex = MatchRegex("^[0-9a-fA-F]+$")
)

func Base16() Validator {
	return _hex
}

var (
	_base32    = MatchRegex("^[ABCDEFGHIJKLMNOPQRSTUVWXYZ234567=]+$")
	_base32Hex = MatchRegex("^[0123456789ABCDEFGHIJKLMNOPQRSTUV=]+$")
)

func Base32() Validator {
	return _base32
}

func Base32Hex() Validator {
	return _base32Hex
}

var (
	_base64    = MatchRegex("^[ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789\\+\\/=]+$")
	_base64Url = MatchRegex("^[ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789\\-\\_]+$")
)

func Base64() Validator {
	return _base64
}

func Base64URL() Validator {
	return _base64Url
}

func Length(min int, max ...int) Validator {
	if len(max) > 0 {
		return &length{min: min, max: max[0]}
	}
	return &length{min: min, max: min}
}

func Between(min, max interface{}) Validator {
	var (
		bMin, bMax *big.Int
	)

	switch min := min.(type) {
	case string:
		bMin, _ = new(big.Int).SetString(min, 10)
	case int:
		bMin = new(big.Int).SetInt64(int64(min))
	case int64:
		bMin = new(big.Int).SetInt64(min)
	default:
		panic("invalid value")
	}
	switch max := max.(type) {
	case string:
		bMax, _ = new(big.Int).SetString(max, 10)
	case int:
		bMax = new(big.Int).SetInt64(int64(max))
	case int64:
		bMin = new(big.Int).SetInt64(max)
	default:
		panic("invalid value")
	}

	if bMax == nil || bMin == nil {
		panic("invalid value")
	}

	return &between{
		bmin: bMin,
		bmax: bMax,
		umin: bMin.Uint64(),
		umax: bMax.Uint64(),
		smin: bMin.Int64(),
		smax: bMax.Int64(),
		emin: Enum(bMin.Int64()),
		emax: Enum(bMax.Int64()),
	}
}

func Equal(v interface{}) Validator {
	return &equal{v: v}
}

func StringOptions(v []string) Validator {
	return &inString{v: v}
}
