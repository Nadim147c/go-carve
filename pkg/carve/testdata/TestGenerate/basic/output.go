package foo

import (
	"encoding"
	"fmt"
)

// Foo is a type of foo.
type Foo uint

const _zzFooString = "foobarbuz"

type _zzFooStruct struct{ Foo, Bar, Buz Foo }

// Values returns an array of all possible value of Foo.
func (_zzFooStruct) Values() [3]Foo {
	return [3]Foo{0, 1, 2}
}

// Foos contains all possible values of Foo.
var Foos = _zzFooStruct{0, 1, 2}

var _zzFooValueNameMap = map[Foo]string{
	0: _zzFooString[0:3],
	1: _zzFooString[3:6],
	2: _zzFooString[6:9],
}

var _zzFooNameValueMap = map[string]Foo{
	_zzFooString[0:3]: 0,
	_zzFooString[3:6]: 1,
	_zzFooString[6:9]: 2,
}

// Valid checks if the enum value is Foo.
func (e Foo) Valid() bool { return e < 3 }

// String returns the string representation of the enum value.
func (e Foo) String() string {
	return _zzFooValueNameMap[e]
}

// MarshalText implements encoding.TextMarshaler.
func (e Foo) MarshalText() ([]byte, error) {
	return []byte(_zzFooValueNameMap[e]), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (e *Foo) UnmarshalText(text []byte) error {
	str := string(text)
	val, ok := _zzFooNameValueMap[str]
	if !ok {
		return fmt.Errorf("invalid Foo: %s", str)
	}
	*e = val
	return nil
}

// IsOneOf checks if the enum value is one of the given Foos.
func (e Foo) IsOneOf(s ...Foo) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}

type _zzFooConstraints interface {
	IsOneOf(s ...Foo) bool
	encoding.TextMarshaler
	encoding.TextUnmarshaler
	fmt.Stringer
}

var _ _zzFooConstraints = (*Foo)(nil)

// Bar is a type of bar.
type Bar uint

const _zzBarString = "barbuzbaz"

type _zzBarStruct struct{ Bar, Buz, Baz Bar }

// Values returns an array of all possible value of Bar.
func (_zzBarStruct) Values() [3]Bar {
	return [3]Bar{0, 1, 2}
}

// Bars contains all possible values of Bar.
var Bars = _zzBarStruct{0, 1, 2}

var _zzBarValueNameMap = map[Bar]string{
	0: _zzBarString[0:3],
	1: _zzBarString[3:6],
	2: _zzBarString[6:9],
}

var _zzBarNameValueMap = map[string]Bar{
	_zzBarString[0:3]: 0,
	_zzBarString[3:6]: 1,
	_zzBarString[6:9]: 2,
}

// Valid checks if the enum value is Bar.
func (e Bar) Valid() bool { return e < 3 }

// String returns the string representation of the enum value.
func (e Bar) String() string {
	return _zzBarValueNameMap[e]
}

// MarshalText implements encoding.TextMarshaler.
func (e Bar) MarshalText() ([]byte, error) {
	return []byte(_zzBarValueNameMap[e]), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (e *Bar) UnmarshalText(text []byte) error {
	str := string(text)
	val, ok := _zzBarNameValueMap[str]
	if !ok {
		return fmt.Errorf("invalid Bar: %s", str)
	}
	*e = val
	return nil
}

// IsOneOf checks if the enum value is one of the given Bars.
func (e Bar) IsOneOf(s ...Bar) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}

type _zzBarConstraints interface {
	IsOneOf(s ...Bar) bool
	encoding.TextMarshaler
	encoding.TextUnmarshaler
	fmt.Stringer
}

var _ _zzBarConstraints = (*Bar)(nil)
