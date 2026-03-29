package string_test

import (
	"encoding"
	"fmt"
)

// My string enum is a type of string enum.
type MyStringEnum string

const _strMyStringEnumString = "foobarbuz"

type _strMyStringEnumStruct struct{ Foo, Bar, Buz MyStringEnum }

// Values returns an array of all possible value of MyStringEnum.
func (_strMyStringEnumStruct) Values() [3]MyStringEnum {
	return [3]MyStringEnum{_strMyStringEnumString[0:3], _strMyStringEnumString[3:6], _strMyStringEnumString[6:9]}
}

// MyStringEnums contains all possible values of MyStringEnum.
var MyStringEnums = _strMyStringEnumStruct{_strMyStringEnumString[0:3], _strMyStringEnumString[3:6], _strMyStringEnumString[6:9]}

var _strMyStringEnumValueNameMap = map[MyStringEnum]struct{}{
	_strMyStringEnumString[0:3]: {},
	_strMyStringEnumString[3:6]: {},
	_strMyStringEnumString[6:9]: {},
}

// Valid checks if the enum value is MyStringEnum.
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
	if _, ok := _strMyStringEnumNameValueMap[str]; !ok {
		return fmt.Errorf("invalid MyStringEnum: %s", str)
	}
	*e = str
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
