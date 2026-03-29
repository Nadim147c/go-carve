package foo

import (
	"encoding"
	"fmt"
)

// Foo is a type of foo.
type Foo uint

// _zzFooNamesRaw is the raw names of the enum values
const _zzFooNamesRaw = "foobarbuz"

type _zzFooInternalStruct struct{ Foo, Bar, Buz Foo }

func (_zzFooInternalStruct) Values() [3]Foo {
	return [3]Foo{0, 1, 2}
}

var Foos = _zzFooInternalStruct{0, 1, 2}

var _zzFooValueNameMap = map[Foo]string{
	0: _zzFooNamesRaw[0:3],
	1: _zzFooNamesRaw[3:6],
	2: _zzFooNamesRaw[6:9],
}

var _zzFooNameValueMap = map[string]Foo{
	_zzFooNamesRaw[0:3]: 0,
	_zzFooNamesRaw[3:6]: 1,
	_zzFooNamesRaw[6:9]: 2,
}

// Valid checks if the enum value is valid Foo.
func (e Foo) Valid() bool {
	return e >= 0 && e < 3
}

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

// _zzBarNamesRaw is the raw names of the enum values
const _zzBarNamesRaw = "barbuzbaz"

type _zzBarInternalStruct struct{ Bar, Buz, Baz Bar }

func (_zzBarInternalStruct) Values() [3]Bar {
	return [3]Bar{0, 1, 2}
}

var Bars = _zzBarInternalStruct{0, 1, 2}

var _zzBarValueNameMap = map[Bar]string{
	0: _zzBarNamesRaw[0:3],
	1: _zzBarNamesRaw[3:6],
	2: _zzBarNamesRaw[6:9],
}

var _zzBarNameValueMap = map[string]Bar{
	_zzBarNamesRaw[0:3]: 0,
	_zzBarNamesRaw[3:6]: 1,
	_zzBarNamesRaw[6:9]: 2,
}

// Valid checks if the enum value is valid Bar.
func (e Bar) Valid() bool {
	return e >= 0 && e < 3
}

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
