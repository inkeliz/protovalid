package protovalid

type Enum int32

type Validator interface {
	Valid(v interface{}) bool
}

type FixerString interface {
	Fix(v string) string
}

type Message interface {
	Validate() error
	Fix()
}

