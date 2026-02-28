package protovalid

import (
	"math/big"
	"reflect"
	"regexp"
	"unicode/utf8"
)

type matchRegex struct {
	pattern *regexp.Regexp
}

func (r *matchRegex) Valid(i interface{}) bool {
	switch v := i.(type) {
	case string:
		return r.pattern.MatchString(v)
	case []byte:
		return r.pattern.Match(v)
	default:
		return false
	}
}

type length struct {
	min, max int
}

func (r *length) Valid(i interface{}) bool {
	var l int
	switch v := i.(type) {
	case string:
		l = utf8.RuneCountInString(v)
	case []byte:
		l = len(v)
	case []int32:
		l = len(v)
	case []int64:
		l = len(v)
	case []uint32:
		l = len(v)
	case []uint64:
		l = len(v)
	case []float32:
		l = len(v)
	case []float64:
		l = len(v)
	case []string:
		l = len(v)
	case [][]byte:
		l = len(v)
	}

	return r.min <= l && l <= r.max
}

type between struct {
	umin, umax uint64
	smin, smax int64
	bmax, bmin *big.Int
	emin, emax Enum
}

func (r *between) Valid(i interface{}) bool {
	switch v := i.(type) {
	case int32:
		return int32(r.smin) <= v && v <= int32(r.smax)
	case uint32:
		return uint32(r.umin) <= v && v <= uint32(r.umax)
	case float32:
		return float32(r.umin) <= v && v <= float32(r.umax)
	case int64:
		return r.smin <= v && v <= r.smax
	case uint64:
		return r.umin <= v && v <= r.umax
	case float64:
		return float64(r.umin) <= v && v <= float64(r.umax)
	case []byte:
		vv := new(big.Int).SetBytes(v)
		return vv.Cmp(r.bmin) >= 0 && vv.Cmp(r.bmax) <= 0
	case string:
		vv, ok := new(big.Int).SetString(v, 10)
		return ok && vv.Cmp(r.bmin) >= 0 && vv.Cmp(r.bmax) <= 0
	case bool:
		vv := uint64(0)
		if v {
			vv = 1
		}
		return r.umin <= vv && vv <= r.umax
	case Enum:
		return r.emin <= v && v <= r.emax
	default:
		return false
	}
}

type equal struct {
	v interface{}
}

func (r *equal) Valid(i interface{}) bool {
	return reflect.DeepEqual(i, r.v)
}

type inString struct {
	v []string
}

func (r *inString) Valid(i interface{}) bool {
	s, ok := i.(string)
	if !ok {
		return false
	}
	for _, v := range r.v {
		if v == s {
			return true
		}
	}
	return false
}
