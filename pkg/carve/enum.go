package carve

import (
	"encoding"
	"fmt"
)

// EnumType is the type to alias for enum.
type EnumType uint

// _privateEnumTypeNamesRaw is the raw names of the enum values
const _privateEnumTypeNamesRaw = "uintuint8uint16uint32uint64intint8int16int32int64string"

type _privateEnumTypeInternalStruct struct{ Uint, Uint8, Uint16, Uint32, Uint64, Int, Int8, Int16, Int32, Int64, String EnumType }

func (_privateEnumTypeInternalStruct) Values() [11]EnumType {
	return [11]EnumType{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
}

var EnumTypes = _privateEnumTypeInternalStruct{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

var _privateEnumTypeValueNameMap = map[EnumType]string{
	0:  _privateEnumTypeNamesRaw[0:4],
	1:  _privateEnumTypeNamesRaw[4:9],
	2:  _privateEnumTypeNamesRaw[9:15],
	3:  _privateEnumTypeNamesRaw[15:21],
	4:  _privateEnumTypeNamesRaw[21:27],
	5:  _privateEnumTypeNamesRaw[27:30],
	6:  _privateEnumTypeNamesRaw[30:34],
	7:  _privateEnumTypeNamesRaw[34:39],
	8:  _privateEnumTypeNamesRaw[39:44],
	9:  _privateEnumTypeNamesRaw[44:49],
	10: _privateEnumTypeNamesRaw[49:55],
}

var _privateEnumTypeNameValueMap = map[string]EnumType{
	_privateEnumTypeNamesRaw[0:4]:   0,
	_privateEnumTypeNamesRaw[4:9]:   1,
	_privateEnumTypeNamesRaw[9:15]:  2,
	_privateEnumTypeNamesRaw[15:21]: 3,
	_privateEnumTypeNamesRaw[21:27]: 4,
	_privateEnumTypeNamesRaw[27:30]: 5,
	_privateEnumTypeNamesRaw[30:34]: 6,
	_privateEnumTypeNamesRaw[34:39]: 7,
	_privateEnumTypeNamesRaw[39:44]: 8,
	_privateEnumTypeNamesRaw[44:49]: 9,
	_privateEnumTypeNamesRaw[49:55]: 10,
}

// Valid checks if the enum value is valid EnumType.
func (e EnumType) Valid() bool {
	return e >= 0 && e < 11
}

// String returns the string representation of the enum value.
func (e EnumType) String() string {
	return _privateEnumTypeValueNameMap[e]
}

// MarshalText implements encoding.TextMarshaler.
func (e EnumType) MarshalText() ([]byte, error) {
	return []byte(_privateEnumTypeValueNameMap[e]), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (e *EnumType) UnmarshalText(text []byte) error {
	str := string(text)
	val, ok := _privateEnumTypeNameValueMap[str]
	if !ok {
		return fmt.Errorf("invalid EnumType: %s", str)
	}
	*e = val
	return nil
}

// IsOneOf checks if the enum value is one of the given EnumTypes.
func (e EnumType) IsOneOf(s ...EnumType) bool {
	for _, v := range s {
		if v == e {
			return true
		}
	}
	return false
}

type _privateEnumTypeConstraints interface {
	IsOneOf(s ...EnumType) bool
	encoding.TextMarshaler
	encoding.TextUnmarshaler
	fmt.Stringer
}

var _ _privateEnumTypeConstraints = (*EnumType)(nil)
