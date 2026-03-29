package carve

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/gofumpt/format"
)

type Config struct {
	Package          string `yaml:"package"`
	Output           string `yaml:"output"`
	PrivateVarPrefix string `yaml:"private_var_prefix"`
	Enums            []Enum `yaml:"enums"`
}

type Enum struct {
	Name    string   `yaml:"name"`
	Comment string   `yaml:"comment"`
	Type    EnumType `yaml:"type"`
	Values  []string `yaml:"values"`

	OmitStringMethod        bool `yaml:"omit_string_method"`
	OmitTextMarshalMethod   bool `yaml:"omit_text_marshal_method"`
	OmitTextUnmarshalMethod bool `yaml:"omit_text_unmarshal_method"`
	OmitValidMethod         bool `yaml:"omit_valid_method"`
	OmitIsOneOfMethod       bool `yaml:"omit_is_one_of_method"`
}

type generator struct {
	// config is the config of the generator
	config Config
	// buf is the buffer to write the generated code to
	buf *bytes.Buffer
	// imports is the list of imports to add to the generated code
	imports []string
}

func Generate(cfg Config) ([]byte, error) {
	g := &generator{config: cfg, buf: &bytes.Buffer{}}
	return g.generate()
}

func (g *generator) generate() ([]byte, error) {
	g.writePackage()

	enumBuf := bytes.NewBuffer(nil)
	for _, enum := range g.config.Enums {
		g.writeEnum(enumBuf, enum)
	}

	g.writeImports()

	g.buf.Write(enumBuf.Bytes())

	b, err := format.Source(g.buf.Bytes(), format.Options{})
	if err != nil {
		fmt.Println(g.buf.String())
		return nil, err
	}
	return b, nil
}

func (g *generator) writePackage() {
	fmt.Fprintf(g.buf, "package %s\n\n", g.config.Package)
}

func (g *generator) writeImports() {
	if len(g.imports) == 0 {
		return
	}
	imports := make(map[string]struct{})
	for _, imp := range g.imports {
		imports[imp] = struct{}{}
	}
	uniqueImports := make([]string, 0, len(imports))
	for imp := range imports {
		uniqueImports = append(uniqueImports, imp)
	}

	if len(uniqueImports) == 1 {
		fmt.Fprintf(g.buf, "import %q\n\n", uniqueImports[0])
	} else {
		fmt.Fprint(g.buf, "import (\n")
		for _, imp := range uniqueImports {
			fmt.Fprintf(g.buf, "	%q\n", imp)
		}
		fmt.Fprint(g.buf, ")\n")
	}
}

func (g *generator) writeEnum(buf *bytes.Buffer, enum Enum) {
	var eg enumGenerator
	eg.enum = enum
	eg.prefix = g.config.PrivateVarPrefix
	eg.buf = buf
	eg.pascalName = toPascalCase(enum.Name)
	eg.pascalValues = toPascalCases(enum.Values)
	eg.valueNameMapName = g.config.PrivateVarPrefix + eg.pascalName + "ValueNameMap"
	eg.nameValueMapName = g.config.PrivateVarPrefix + eg.pascalName + "NameValueMap"
	eg.valueMapName = g.config.PrivateVarPrefix + eg.pascalName + "ValueMap"

	comment := enum.Comment
	if comment == "" {
		comment = fmt.Sprintf("%s is an enum of %s", eg.pascalName, strings.Join(eg.pascalValues, ", "))
	}

	fmt.Fprintf(buf, "// %s\ntype %s %s\n\n", comment, eg.pascalName, eg.enum.Type.String())

	stringsConsntantNames := g.config.PrivateVarPrefix + eg.pascalName + "String"
	fmt.Fprintf(buf, "const %s = %q\n\n", stringsConsntantNames, strings.Join(enum.Values, ""))

	eg.valueReferences = getEnumNameReferences(stringsConsntantNames, enum.Values)
	eg.generateValuesStruct()
	eg.generateValuesMap()

	var methodRelations []methodRelation
	if !eg.enum.OmitValidMethod {
		methodRelations = append(methodRelations, eg.writeValid())
	}
	if !eg.enum.OmitStringMethod {
		methodRelations = append(methodRelations, eg.writeString())
	}
	if !eg.enum.OmitTextMarshalMethod {
		methodRelations = append(methodRelations, eg.writeTextMarshal())
	}
	if !eg.enum.OmitTextUnmarshalMethod {
		methodRelations = append(methodRelations, eg.writeTextUnmarshal())
	}
	if !eg.enum.OmitIsOneOfMethod {
		methodRelations = append(methodRelations, eg.writeIsOneOf())
	}
	if len(methodRelations) > 0 {
		eg.generateConstraints(methodRelations)
	}

	for _, m := range methodRelations {
		for _, imp := range m.imports {
			g.imports = append(g.imports, imp)
		}
	}
}

type enumGenerator struct {
	// enum is the enum we are generating
	enum Enum
	// prefix is the prefix of private variables
	prefix string
	// buf is the buffer we are writing to
	buf *bytes.Buffer
	// enumNamesVariable is the name of the string constant
	// it contains string values of the enumj
	enumNamesVariable string
	// pascalName is the pascal case name of the enum
	pascalName string
	// pascalValues is the pascal case values of the enum
	pascalValues []string
	// valueReferences is the value references of to the
	// string constant value (enumNamesVariable)
	valueReferences []string
	// valueNameMapName is the name of the map which contains enum value=name map
	valueNameMapName string
	// nameValueMapName is the name of the map which contains enum name=value map
	nameValueMapName string
	// nameValueMapName is the name of the map which contains enum name=value map
	valueMapName string
}

type methodRelation struct {
	imports []string
	iface   string
}

func (e enumGenerator) isIntType() bool {
	return e.enum.Type != EnumTypes.String
}

func (e *enumGenerator) generateConstraints(methods []methodRelation) {
	constraintsName := e.prefix + e.pascalName + "Constraints"

	interfaces := make(map[string]struct{})
	for _, m := range methods {
		interfaces[m.iface] = struct{}{}
	}
	uniqueInterfaces := make([]string, 0, len(interfaces))
	for imp := range interfaces {
		uniqueInterfaces = append(uniqueInterfaces, imp)
	}
	slices.Sort(uniqueInterfaces)

	// TODO: add import for interface that is not in available by default
	fmt.Fprintf(e.buf, "type %s interface{\n%s\n}\n", constraintsName, strings.Join(uniqueInterfaces, "\n"))
	fmt.Fprintf(e.buf, "var _ %s = (*%s)(nil)\n", constraintsName, e.pascalName)
}

func (e *enumGenerator) writeTextMarshal() methodRelation {
	fmt.Fprint(e.buf, "// MarshalText implements encoding.TextMarshaler.\n")
	if e.isIntType() {
		fmt.Fprintf(e.buf, `func (e %s) MarshalText() ([]byte, error) {
		 	return []byte(%s[e]), nil
		}
		`, e.pascalName, e.valueNameMapName)
	} else {
		fmt.Fprintf(e.buf, `func (e %s) MarshalText() ([]byte, error) {
			return []byte(e), nil
		} 
		`, e.pascalName)
	}
	return methodRelation{
		imports: []string{"encoding"},
		iface:   "encoding.TextMarshaler",
	}
}

func (e *enumGenerator) writeTextUnmarshal() methodRelation {
	fmt.Fprint(e.buf, "// UnmarshalText implements encoding.TextUnmarshaler.\n")
	if e.isIntType() {
		fmt.Fprintf(e.buf, `func (e *%s) UnmarshalText(text []byte) error {
		str := string(text)
		val, ok := %s[str]
		if !ok {
			return fmt.Errorf("invalid %s: %%s", str)
		}
		*e = val
		return nil
		}
		`, e.pascalName, e.nameValueMapName, e.pascalName)
	} else {
		fmt.Fprintf(e.buf, `func (e *%s) UnmarshalText(text []byte) error {
			str := string(text)
			if _, ok := %s[str]; !ok {
			return fmt.Errorf("invalid %s: %%s", str)
			}
			*e = str
			return nil
			}
			`, e.pascalName, e.nameValueMapName, e.pascalName)
	}
	return methodRelation{
		imports: []string{"fmt", "encoding"},
		iface:   "encoding.TextUnmarshaler",
	}
}

func (e *enumGenerator) writeValid() methodRelation {
	fmt.Fprintf(e.buf, "// Valid checks if the enum value is %s.\n", e.pascalName)
	if e.isIntType() {
		var negativeCheck string
		isSigned := e.enum.Type.IsOneOf(
			EnumTypes.Int,
			EnumTypes.Int8,
			EnumTypes.Int16,
			EnumTypes.Int32,
			EnumTypes.Int64,
		)
		if isSigned {
			negativeCheck = "e >= 0 && "
		}
		fmt.Fprintf(e.buf, `func (e %s) Valid() bool { return %s e < %d }
		`, e.pascalName, negativeCheck, len(e.enum.Values))
	} else {
		fmt.Fprintf(e.buf, `func (e %s) Valid() bool { 
		_, ok := %s[e]
		return ok
		}
		`, e.pascalName, e.valueMapName)
	}
	return methodRelation{
		imports: []string{"fmt"},
		iface:   "fmt.Stringer",
	}
}

func (e *enumGenerator) writeString() methodRelation {
	fmt.Fprintf(e.buf, "// String returns the string representation of the enum value. \n")
	if e.isIntType() {
		fmt.Fprintf(e.buf, `func (e %s) String() string {
		 return %s[e]
		}
		`, e.pascalName, e.valueNameMapName)
	} else {
		fmt.Fprintf(e.buf, `func (e %s) String() string { 
		return string(e)
		}
		`,
			e.pascalName)
	}
	return methodRelation{
		imports: []string{"fmt"},
		iface:   "fmt.Stringer",
	}
}

func (e *enumGenerator) writeIsOneOf() methodRelation {
	fmt.Fprintf(e.buf, "// IsOneOf checks if the enum value is one of the given %ss.\n", e.pascalName)
	fmt.Fprintf(e.buf, `func (e %s) IsOneOf(s ...%s) bool {
		 for _, v := range s {
			if v == e {
			 return true
			}
		 }
		 return false
		}
		`, e.pascalName, e.pascalName)
	return methodRelation{
		imports: nil,
		iface:   fmt.Sprintf("IsOneOf(s ...%s) bool", e.pascalName),
	}
}

func (e *enumGenerator) generateValuesStruct() {
	names := strings.Join(e.pascalValues, ", ")

	count := len(e.enum.Values)
	var values string
	if e.isIntType() {
		values = strings.Join(generateIntStringSlice(count), ",")
	} else {
		values = strings.Join(e.valueReferences, ",")
	}

	structName := e.prefix + e.pascalName + "Struct"

	fmt.Fprintf(e.buf, "type %s struct { %s %s }\n", structName, names, e.pascalName)
	fmt.Fprintf(e.buf, "// Values returns an array of all possible value of %s.\n", e.pascalName)
	fmt.Fprintf(e.buf, "func (%s) Values() [%d]%s {\n return [%d]%s{%s} \n}\n", structName, count, e.pascalName, count, e.pascalName, values)
	fmt.Fprintf(e.buf, "// %ss contains all possible values of %s.\n", e.pascalName, e.pascalName)
	fmt.Fprintf(e.buf, "var %ss = %s{ %s }\n\n", e.pascalName, structName, values)
}

func (e *enumGenerator) generateValuesMap() {
	if e.isIntType() {
		valueName := new(strings.Builder)
		nameValue := new(strings.Builder)
		for i, ref := range e.valueReferences {
			fmt.Fprintf(valueName, "%d: %s,\n", i, ref)
			fmt.Fprintf(nameValue, "%s: %d,\n", ref, i)
		}
		fmt.Fprintf(e.buf, "var %s = map[%s]string{\n %s }\n ",
			e.valueNameMapName, e.pascalName, valueName.String())
		fmt.Fprintf(e.buf, "var %s = map[string]%s{\n %s }\n ",
			e.nameValueMapName, e.pascalName, nameValue.String())
	} else {
		sb := new(strings.Builder)
		for _, ref := range e.valueReferences {
			fmt.Fprintf(sb, "%s: struct{}{},\n", ref)
		}
		fmt.Fprintf(e.buf, "var %s = map[%s]struct{}{\n %s }\n ",
			e.valueNameMapName, e.pascalName, sb.String())
	}
}

func generateIntStringSlice(max int) []string {
	s := make([]string, max)
	for i := range max {
		s[i] = strconv.Itoa(i)
	}
	return s
}

func getEnumNameReferences(varName string, values []string) []string {
	valuesRef := make([]string, len(values))
	var lastIdx int
	for i, value := range values {
		end := lastIdx + len(value)
		valuesRef[i] = fmt.Sprintf("%s[%d:%d]", varName, lastIdx, end)
		lastIdx = end
	}
	return valuesRef
}
