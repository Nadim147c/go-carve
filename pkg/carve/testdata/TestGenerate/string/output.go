package string_test

import (
	"encoding"
	"fmt"
)

// My string enum is a type of string enum.
type MyStringEnum string

// _strMyStringEnumNamesRaw is the raw names of the enum values
const _strMyStringEnumNamesRaw = "foobarbuz"

type _strMyStringEnumInternalStruct struct{ Foo, Bar, Buz MyStringEnum }

func (_strMyStringEnumInternalStruct) Values() [3]MyStringEnum {
	return [3]MyStringEnum{foo, bar, buz}
}

var MyStringEnums = _strMyStringEnumInternalStruct{foo, bar, buz}

var _strMyStringEnumValueMap = map[MyStringEnum]struct{}{
	_strMyStringEnumNamesRaw[0:3]: {},
	_strMyStringEnumNamesRaw[3:6]: {},
	_strMyStringEnumNamesRaw[6:9]: {},
}

// Valid checks if the enum value is valid MyStringEnum.
func (e MyStringEnum) Valid() bool {
	_, ok := _strMyStringEnumValueMap[e]
	return ok
}

// String returns the string representation of the enum value.
func (e MyStringEnum) String() string {
	return string(e)
}

// MarshalText implements encoding.TextMarshaler.
func (e MyStringEnum) MarshalText() ([]byte, error) {
	return []byte(e), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (e *MyStringEnum) UnmarshalText(text []byte) error {
	str := string(text)
	if _, ok := _strMyStringEnumValueMap[str]; !ok {
		return fmt.Errorf("invalid MyStringEnum: %s", str)
	}
	*e = MyStringEnum(str)
	return nil
}

// IsOneOf checks if the enum value is one of the given MyStringEnums.
func (e MyStringEnum) IsOneOf(s ...MyStringEnum) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}

type _strMyStringEnumConstraints interface {
	IsOneOf(s ...MyStringEnum) bool
	encoding.TextMarshaler
	encoding.TextUnmarshaler
	fmt.Stringer
}

var _ _strMyStringEnumConstraints = (*MyStringEnum)(nil)
