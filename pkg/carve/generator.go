package carve

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"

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
		for i, e := range EnumTypes.Values() {
			fmt.Println(e, i)
		}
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

	uniqueMap := make(map[string]struct{})
	for _, imp := range g.imports {
		uniqueMap[imp] = struct{}{}
	}

	uniqueImports := make([]string, 0, len(uniqueMap))
	for imp := range uniqueMap {
		uniqueImports = append(uniqueImports, imp)
	}
	sort.Strings(uniqueImports)

	if len(uniqueImports) == 1 {
		fmt.Fprintf(g.buf, "import %q\n\n", uniqueImports[0])
	} else {
		fmt.Fprint(g.buf, "import (\n")
		for _, imp := range uniqueImports {
			fmt.Fprintf(g.buf, "\t%q\n", imp)
		}
		fmt.Fprint(g.buf, ")\n\n")
	}
}

func (g *generator) writeEnum(buf *bytes.Buffer, enum Enum) {
	eg := &enumGenerator{
		Enum:         enum,
		Prefix:       g.config.PrivateVarPrefix,
		buf:          buf,
		PascalName:   toPascalCase(enum.Name),
		PascalValues: toPascalCases(enum.Values),
	}

	eg.VarNames.ValueMapName = eg.Prefix + eg.PascalName + "ValueNameMap"
	eg.VarNames.NameMapValue = eg.Prefix + eg.PascalName + "NameValueMap"
	eg.VarNames.ValueMap = eg.Prefix + eg.PascalName + "ValueMap"
	eg.VarNames.ConstraintsName = eg.Prefix + eg.PascalName + "Constraints"
	eg.VarNames.RawNames = eg.Prefix + eg.PascalName + "NamesRaw"
	eg.VarNames.StructName = eg.Prefix + eg.PascalName + "InternalStruct"

	if eg.isIntType() {
		eg.Values = generateEnumValues(len(enum.Values))
	} else {
		eg.Values = enum.Values
	}

	if eg.Enum.Comment == "" {
		eg.Enum.Comment = fmt.Sprintf("%s is an enum of %s", eg.PascalName, strings.Join(eg.PascalValues, ", "))
	}

	eg.executeTemplate(`
		// {{.Enum.Comment}}
		type {{.PascalName}} {{.Enum.Type}}

		// {{.VarNames.RawNames}} is the raw names of the enum values
		const {{.VarNames.RawNames}} = "{{join .Enum.Values ""}}"
	`)

	eg.ValueReferences = getEnumNameReferences(eg.VarNames.RawNames, enum.Values)
	eg.generateValuesStruct()
	eg.generateValuesMap()

	if !eg.Enum.OmitValidMethod {
		eg.writeValid()
	}
	if !eg.Enum.OmitStringMethod {
		eg.writeString()
	}
	if !eg.Enum.OmitTextMarshalMethod {
		eg.writeTextMarshal()
	}
	if !eg.Enum.OmitTextUnmarshalMethod {
		eg.writeTextUnmarshal()
	}
	if !eg.Enum.OmitIsOneOfMethod {
		eg.writeIsOneOf()
	}

	if len(eg.Interfaces) > 0 {
		eg.generateConstraints()
	}

	if len(eg.Imports) > 0 {
		g.imports = append(g.imports, eg.Imports...)
	}
}

type enumGenerator struct {
	// Enum is the Enum we are generating.
	Enum Enum
	// Prefix is the Prefix of private variables.
	Prefix string
	// buf is the buffer we are writing to.
	buf *bytes.Buffer
	// PascalName is the pascal case name of the enum.
	PascalName string
	// PascalValues is the pascal case values of the enum.
	PascalValues []string
	// ValueReferences is the value references of to the string constant value.
	ValueReferences []string
	// Values is the values of the enum in go type. This is different from
	// Enum.Values which is always the name of the enum values.
	Values []string
	// Imports is the list of imports to add to the generated code.
	Imports []string
	// Interfaces is the list of interfaces to add to the generated code.
	Interfaces []string
	// VarNames is the names of the variables to use in the generated code.
	VarNames struct {
		// RawNames is the variable that holds the raw names of the enum values.
		RawNames string
		// ValueMapName is the variable that holds the map[value]name.
		ValueMapName string
		// NameMapValue is the variable that holds the map[name]value.
		NameMapValue string
		// ValueMap is the variable that holds the map[value]struct{}.
		ValueMap string
		// ConstraintsName is the variable that holds the constraints interface of the enum values.
		ConstraintsName string
		// StructName is the variable that holds the struct of the enum values.
		StructName string
	}
}

func (e *enumGenerator) isIntType() bool {
	return e.Enum.Type != EnumTypes.String
}

var templateFuncs = template.FuncMap{
	"join": strings.Join,
}

func (e *enumGenerator) executeTemplate(tmpl string) {
	parsed := template.Must(template.New("Enum").Funcs(templateFuncs).Parse(tmpl))
	err := parsed.Execute(e.buf, e)
	if err != nil {
		panic(err)
	}
}

func (e *enumGenerator) generateConstraints() {
	ifaceSet := make(map[string]struct{})
	e.Interfaces = slices.DeleteFunc(e.Interfaces, func(m string) bool {
		if _, ok := ifaceSet[m]; ok {
			return true
		}
		ifaceSet[m] = struct{}{}
		return false
	})
	slices.Sort(e.Interfaces)

	e.executeTemplate(`
		type {{.VarNames.ConstraintsName}} interface{
			{{range .Interfaces -}}
			{{.}}
			{{end}}
		}
		var _ {{.VarNames.ConstraintsName}} = (*{{.PascalName}})(nil)
	`)
}

func (e *enumGenerator) writeTextMarshal() {
	if e.isIntType() {
		e.executeTemplate(`
			// MarshalText implements encoding.TextMarshaler.
			func (e {{.PascalName}}) MarshalText() ([]byte, error) {
				return []byte({{.VarNames.ValueMapName}}[e]), nil
			}
		`)
	} else {
		e.executeTemplate(`
			// MarshalText implements encoding.TextMarshaler.
			func (e {{.PascalName}}) MarshalText() ([]byte, error) {
				return []byte(e), nil
			}
		`)
	}
	e.Imports = append(e.Imports, "encoding")
	e.Interfaces = append(e.Interfaces, "encoding.TextMarshaler")
}

func (e *enumGenerator) writeTextUnmarshal() {
	if e.isIntType() {
		e.executeTemplate(`
			// UnmarshalText implements encoding.TextUnmarshaler.
			func (e *{{.PascalName}}) UnmarshalText(text []byte) error {
				str := string(text)
				val, ok := {{.VarNames.NameMapValue}}[str]
				if !ok {
					return fmt.Errorf("invalid {{.PascalName}}: %s", str)
				}
				*e = val
				return nil
			}
		`)
	} else {
		e.executeTemplate(`
			// UnmarshalText implements encoding.TextUnmarshaler.
			func (e *{{.PascalName}}) UnmarshalText(text []byte) error {
				str := string(text)
				if _, ok := {{.VarNames.ValueMap}}[str]; !ok {
					return fmt.Errorf("invalid {{.PascalName}}: %s", str)
				}
				*e = {{.PascalName}}(str)
				return nil
			}
		`)
	}

	e.Imports = append(e.Imports, "fmt", "encoding")
	e.Interfaces = append(e.Interfaces, "encoding.TextUnmarshaler")
}

func (e *enumGenerator) writeValid() {
	if e.isIntType() {
		e.executeTemplate(`
			// Valid checks if the enum value is valid {{.PascalName}}.
			func (e {{.PascalName}}) Valid() bool {
				return e >= 0 && e < {{.Enum.Values | len}}
			}
		`)
	} else {
		e.executeTemplate(`
			// Valid checks if the enum value is valid {{.PascalName}}.
			func (e {{.PascalName}}) Valid() bool { 
				_, ok := {{.VarNames.ValueMap}}[e]
				return ok
			}
		`)
	}

	e.Imports = append(e.Imports, "fmt")
	e.Interfaces = append(e.Interfaces, "fmt.Stringer")
}

func (e *enumGenerator) writeString() {
	if e.isIntType() {
		e.executeTemplate(`
			// String returns the string representation of the enum value.
			func (e {{.PascalName}}) String() string {
				return {{.VarNames.ValueMapName}}[e]
			}
		`)
	} else {
		e.executeTemplate(`
			// String returns the string representation of the enum value.
			func (e {{.PascalName}}) String() string {
				return string(e)
			}
		`)
	}

	e.Imports = append(e.Imports, "fmt")
	e.Interfaces = append(e.Interfaces, "fmt.Stringer")
}

func (e *enumGenerator) writeIsOneOf() {
	e.executeTemplate(`
		// IsOneOf checks if the enum value is one of the given {{.PascalName}}s.
		func (e {{.PascalName}}) IsOneOf(s ...{{.PascalName}}) bool {
			for _, v := range s {
				if v == e {
					return true
				}
			}
			return false
		}
	`)
	e.Interfaces = append(e.Interfaces, fmt.Sprintf("IsOneOf(s ...%s) bool", e.PascalName))
}

func (e *enumGenerator) generateValuesStruct() {
	e.executeTemplate(`
		type {{.VarNames.StructName}} struct { {{join .PascalValues ", "}} {{.PascalName}} }
		func ({{.VarNames.StructName}}) Values() [{{.Values | len}}]{{.PascalName}} {
			return [{{.Values | len}}]{{.PascalName}}{ {{join .Values ", "}} }
		}
		var {{.PascalName}}s = {{.VarNames.StructName}}{ {{join .Values ", "}} }
	`)
}

func (e *enumGenerator) generateValuesMap() {
	if e.isIntType() {
		valToNameSB := new(strings.Builder)
		nameToValSB := new(strings.Builder)
		for i, ref := range e.ValueReferences {
			fmt.Fprintf(valToNameSB, "\t%d: %s,\n", i, ref)
			fmt.Fprintf(nameToValSB, "\t%s: %d,\n", ref, i)
		}
		e.executeTemplate(`
		var {{.VarNames.ValueMapName}} = map[{{.PascalName}}]string{
			{{range $i, $ref := .ValueReferences -}}
			{{$i}}: {{$ref}},
			{{end}}
		}
		var {{.VarNames.NameMapValue}} = map[string]{{.PascalName}}{
			{{range $i, $ref := .ValueReferences -}}
			{{$ref}}: {{$i}},
			{{end}}
		}
		`)
		return
	} else {
		e.executeTemplate(`
		var {{.VarNames.ValueMap}} = map[{{.PascalName}}]struct{}{
			{{range .ValueReferences -}}
			{{.}}: struct{}{},
			{{end}}
		}
		`)
	}
}

func generateEnumValues(n int) []string {
	s := make([]string, n)
	for i := range n {
		s[i] = strconv.Itoa(i)
	}
	return s
}

func getEnumNameReferences(varName string, values []string) []string {
	refs := make([]string, len(values))
	var offset int
	for i, val := range values {
		end := offset + len(val)
		refs[i] = fmt.Sprintf("%s[%d:%d]", varName, offset, end)
		offset = end
	}
	return refs
}
