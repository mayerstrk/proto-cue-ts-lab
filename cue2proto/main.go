package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

type schemaIR struct {
	Package string
	Aliases map[string]alias
	Structs []structDecl
}

type alias struct {
	Kind         string
	StringValues []string
	IntValues    []int64
}

type structDecl struct {
	Name   string
	Fields []fieldDecl
}

type fieldDecl struct {
	Name     string
	Optional bool
	Type     fieldType
}

type fieldType struct {
	Kind  string
	Named string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 3 {
		return fmt.Errorf("usage: cue2proto <input.cue> <output.proto>")
	}
	inputPath := os.Args[1]
	outPath := os.Args[2]

	fmt.Printf("cue2proto: reading %s\n", inputPath)
	schema, err := loadSchema(inputPath)
	if err != nil {
		return err
	}
	proto := emitProto(schema)
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outPath, []byte(proto), 0o644); err != nil {
		return err
	}
	fmt.Printf("cue2proto: wrote %s\n", outPath)
	return nil
}

func loadSchema(inputPath string) (*schemaIR, error) {
	cfg := &load.Config{
		Dir: filepath.Dir(inputPath),
	}
	instances := load.Instances([]string{filepath.Base(inputPath)}, cfg)
	if len(instances) != 1 {
		return nil, fmt.Errorf("expected one CUE instance, got %d", len(instances))
	}
	if instances[0].Err != nil {
		return nil, instances[0].Err
	}

	ctx := cuecontext.New()
	value := ctx.BuildInstance(instances[0])
	if err := value.Err(); err != nil {
		return nil, err
	}

	schema := &schemaIR{
		Package: value.BuildInstance().PkgName,
		Aliases: map[string]alias{},
	}

	iter, err := value.Fields(cue.Definitions(false), cue.Hidden(false), cue.Optional(true))
	if err != nil {
		return nil, err
	}
	for iter.Next() {
		label := iter.Label()
		fieldVal := iter.Value()
		if strings.HasPrefix(label, "_") {
			continue
		}
		if fieldVal.IncompleteKind() == cue.StructKind {
			structDecl, err := readStruct(label, fieldVal)
			if err != nil {
				return nil, err
			}
			schema.Structs = append(schema.Structs, structDecl)
			continue
		}
		alias, err := readAlias(fieldVal)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", label, err)
		}
		schema.Aliases[label] = alias
	}

	sort.Slice(schema.Structs, func(i, j int) bool {
		return schema.Structs[i].Name < schema.Structs[j].Name
	})
	return schema, nil
}

func readAlias(v cue.Value) (alias, error) {
	op, args := v.Expr()
	if op != cue.OrOp || len(args) == 0 {
		return alias{}, fmt.Errorf("expected literal union")
	}

	stringValues := make([]string, 0, len(args))
	intValues := make([]int64, 0, len(args))
	stringUnion := true
	intUnion := true
	for _, arg := range args {
		switch arg.IncompleteKind() {
		case cue.StringKind:
			var s string
			if err := arg.Decode(&s); err != nil {
				return alias{}, err
			}
			stringValues = append(stringValues, s)
			intUnion = false
		case cue.IntKind:
			i, err := arg.Int64()
			if err != nil {
				return alias{}, err
			}
			intValues = append(intValues, i)
			stringUnion = false
		default:
			return alias{}, fmt.Errorf("unsupported union element kind: %v", arg.IncompleteKind())
		}
	}

	switch {
	case stringUnion:
		return alias{Kind: "string-enum", StringValues: stringValues}, nil
	case intUnion:
		return alias{Kind: "int-enum", IntValues: intValues}, nil
	default:
		return alias{}, fmt.Errorf("mixed literal unions are unsupported")
	}
}

func readStruct(name string, v cue.Value) (structDecl, error) {
	fields := []fieldDecl{}
	iter, err := v.Fields(cue.Optional(true))
	if err != nil {
		return structDecl{}, err
	}
	for iter.Next() {
		label := iter.Label()
		if strings.HasPrefix(label, "_") {
			continue
		}
		fields = append(fields, fieldDecl{
			Name:     label,
			Optional: iter.IsOptional(),
			Type:     readFieldType(iter.Value()),
		})
	}

	sort.Slice(fields, func(i, j int) bool {
		return fields[i].Name < fields[j].Name
	})

	return structDecl{Name: name, Fields: fields}, nil
}

func readFieldType(v cue.Value) fieldType {
	switch v.IncompleteKind() {
	case cue.StringKind:
		if ref := namedReference(v); ref != "" {
			return fieldType{Kind: "named", Named: ref}
		}
		return fieldType{Kind: "string"}
	case cue.IntKind:
		if ref := namedReference(v); ref != "" {
			return fieldType{Kind: "named", Named: ref}
		}
		return fieldType{Kind: "int32"}
	default:
		if ref := namedReference(v); ref != "" {
			return fieldType{Kind: "named", Named: ref}
		}
		return fieldType{Kind: "unknown"}
	}
}

func namedReference(v cue.Value) string {
	_, path := v.ReferencePath()
	selectors := path.Selectors()
	if len(selectors) != 1 {
		return ""
	}
	return selectors[0].String()
}

func emitProto(schema *schemaIR) string {
	var out bytes.Buffer
	needsValidate := false
	for _, decl := range schema.Structs {
		for _, field := range decl.Fields {
			if field.Type.Kind == "named" {
				if alias, ok := schema.Aliases[field.Type.Named]; ok && (alias.Kind == "string-enum" || alias.Kind == "int-enum") {
					needsValidate = true
				}
			}
		}
	}

	out.WriteString("syntax = \"proto3\";\n\n")
	out.WriteString(fmt.Sprintf("package %s;\n\n", schema.Package))
	if needsValidate {
		out.WriteString("import \"buf/validate/validate.proto\";\n\n")
	}

	for _, decl := range schema.Structs {
		out.WriteString(fmt.Sprintf("message %s {\n", decl.Name))
		for i, field := range decl.Fields {
			for _, line := range emitField(field, i+1, schema.Aliases) {
				out.WriteString("  ")
				out.WriteString(line)
				out.WriteString("\n")
			}
		}
		out.WriteString("}\n\n")
	}
	return out.String()
}

func emitField(field fieldDecl, number int, aliases map[string]alias) []string {
	prefix := ""
	if field.Optional {
		prefix = "optional "
	}

	switch field.Type.Kind {
	case "string":
		return []string{fmt.Sprintf("%sstring %s = %d;", prefix, field.Name, number)}
	case "int32":
		return []string{fmt.Sprintf("%sint32 %s = %d;", prefix, field.Name, number)}
	case "named":
		alias, ok := aliases[field.Type.Named]
		if !ok {
			return []string{fmt.Sprintf("// unsupported named type %s", field.Type.Named)}
		}
		switch alias.Kind {
		case "string-enum":
			return []string{
				fmt.Sprintf("%sstring %s = %d [", prefix, field.Name, number),
				fmt.Sprintf("  (buf.validate.field).string = { in: [%s] }", quoteStrings(alias.StringValues)),
				"];",
			}
		case "int-enum":
			return []string{
				fmt.Sprintf("%sint32 %s = %d [", prefix, field.Name, number),
				fmt.Sprintf("  (buf.validate.field).int32 = { in: [%s] }", joinInts(alias.IntValues)),
				"];",
			}
		}
	}
	return []string{fmt.Sprintf("// unsupported field %s", field.Name)}
}

func quoteStrings(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, fmt.Sprintf("%q", value))
	}
	return strings.Join(quoted, ", ")
}

func joinInts(values []int64) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprintf("%d", value))
	}
	return strings.Join(parts, ", ")
}
