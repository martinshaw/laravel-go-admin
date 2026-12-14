// Package inspect maps Laravel Go model structs onto admin form fields and table columns.
package inspect

import (
	"go/ast"
	"go/types"
	"reflect"
	"strings"
	"time"

	"go.laravel.com/str"
)

// Kind is a form/table widget chosen from a model field's Go type and name.
type Kind string

const (
	KindText     Kind = "text"
	KindTextarea Kind = "textarea"
	KindEmail    Kind = "email"
	KindPassword Kind = "password"
	KindURL      Kind = "url"
	KindInteger  Kind = "integer"
	KindNumeric  Kind = "numeric"
	KindToggle   Kind = "toggle"
	KindDate     Kind = "date"
)

// Field is one persistable model attribute.
type Field struct {
	GoName   string
	Column   string
	JSON     string
	Kind     Kind
	Required bool
	Label    string
}

var skipNames = map[string]bool{
	"ID":            true,
	"CreatedAt":     true,
	"UpdatedAt":     true,
	"DeletedAt":     true,
	"RememberToken": true,
}

var skipColumns = map[string]bool{
	"id":             true,
	"created_at":     true,
	"updated_at":     true,
	"deleted_at":     true,
	"remember_token": true,
	"password":       true,
}

// FieldsFromValue reads exported column fields from a model prototype.
func FieldsFromValue(model any) []Field {
	if model == nil {
		return nil
	}
	t := reflect.TypeOf(model)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}
	var out []Field
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if f, ok := fieldFromStruct(sf.Name, sf.Tag, sf.Type, sf.Anonymous); ok {
			out = append(out, f)
		} else if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			out = append(out, FieldsFromValue(reflect.Zero(sf.Type).Interface())...)
		}
	}
	return out
}

func fieldFromStruct(name string, tag reflect.StructTag, typ reflect.Type, anonymous bool) (Field, bool) {
	if anonymous {
		return Field{}, false
	}
	if name == "" || name[0] < 'A' || name[0] > 'Z' {
		return Field{}, false
	}
	if skipNames[name] {
		return Field{}, false
	}
	if tag.Get("model") != "" {
		return Field{}, false
	}
	dbTag := tag.Get("db")
	if dbTag == "-" {
		return Field{}, false
	}
	jsonTag := tag.Get("json")
	if jsonTag == "-" {
		return Field{}, false
	}
	column := columnName(name, dbTag)
	if skipColumns[column] {
		return Field{}, false
	}
	jsonName := jsonName(name, jsonTag, column)
	required := typ.Kind() != reflect.Pointer
	elem := typ
	if elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	kind := kindOf(name, column, elem)
	return Field{
		GoName:   name,
		Column:   column,
		JSON:     jsonName,
		Kind:     kind,
		Required: required && kind != KindToggle,
		Label:    str.Headline(column),
	}, true
}

func columnName(field, dbTag string) string {
	name := strings.Split(dbTag, ",")[0]
	if name != "" {
		return name
	}
	return str.Snake(field)
}

func jsonName(field, jsonTag, column string) string {
	name := strings.Split(jsonTag, ",")[0]
	if name != "" && name != "-" {
		return name
	}
	return column
}

func kindOf(goName, column string, t reflect.Type) Kind {
	key := strings.ToLower(column)
	if t == reflect.TypeOf(time.Time{}) {
		return KindDate
	}
	switch t.Kind() {
	case reflect.Bool:
		return KindToggle
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return KindInteger
	case reflect.Float32, reflect.Float64:
		return KindNumeric
	case reflect.String:
		return stringKind(goName, key)
	}
	if t.PkgPath() == "time" && t.Name() == "Time" {
		return KindDate
	}
	if t.Kind() == reflect.String {
		return stringKind(goName, key)
	}
	return KindText
}

func stringKind(goName, column string) Kind {
	n := strings.ToLower(goName + " " + column)
	switch {
	case strings.Contains(n, "password"):
		return KindPassword
	case strings.Contains(n, "email"):
		return KindEmail
	case strings.Contains(n, "website") || column == "url" || strings.HasSuffix(column, "_url"):
		return KindURL
	case column == "body" || column == "content" || column == "description" || column == "bio" || column == "notes":
		return KindTextarea
	default:
		return KindText
	}
}

// FieldsFromAST reads fields from a parsed model struct type.
func FieldsFromAST(spec *ast.TypeSpec) []Field {
	st, ok := spec.Type.(*ast.StructType)
	if !ok || st.Fields == nil {
		return nil
	}
	var out []Field
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			continue
		}
		for _, name := range f.Names {
			if !name.IsExported() {
				continue
			}
			tag := ""
			if f.Tag != nil {
				tag = strings.Trim(f.Tag.Value, "`")
			}
			typ := typeExpr(f.Type)
			if field, ok := fakeStructField(name.Name, tag, typ); ok {
				out = append(out, field)
			}
		}
	}
	return out
}

func fakeStructField(name, rawTag, typeStr string) (Field, bool) {
	st := reflect.StructTag(rawTag)
	typ := goType(typeStr)
	return fieldFromStruct(name, st, typ, false)
}

func typeExpr(expr ast.Expr) string {
	return types.ExprString(expr)
}

func goType(expr string) reflect.Type {
	expr = strings.TrimSpace(expr)
	ptr := strings.HasPrefix(expr, "*")
	if ptr {
		expr = strings.TrimPrefix(expr, "*")
	}
	var t reflect.Type
	switch expr {
	case "string":
		t = reflect.TypeOf("")
	case "bool":
		t = reflect.TypeOf(false)
	case "int":
		t = reflect.TypeOf(int(0))
	case "int64":
		t = reflect.TypeOf(int64(0))
	case "int32":
		t = reflect.TypeOf(int32(0))
	case "float64":
		t = reflect.TypeOf(float64(0))
	case "float32":
		t = reflect.TypeOf(float32(0))
	case "time.Time":
		t = reflect.TypeOf(time.Time{})
	default:
		if strings.Contains(expr, "Time") {
			t = reflect.TypeOf(time.Time{})
		} else {
			t = reflect.TypeOf("")
		}
	}
	if ptr {
		return reflect.PointerTo(t)
	}
	return t
}

// TableName returns the model's table, matching Laravel Go conventions.
func TableName(model any) string {
	if model == nil {
		return ""
	}
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v = reflect.New(v.Type().Elem())
		}
		if m, ok := v.Interface().(interface{ TableName() string }); ok {
			return m.TableName()
		}
		v = v.Elem()
	}
	if v.IsValid() && v.Kind() == reflect.Struct {
		if m, ok := v.Interface().(interface{ TableName() string }); ok {
			return m.TableName()
		}
		ptr := reflect.New(v.Type())
		ptr.Elem().Set(v)
		if m, ok := ptr.Interface().(interface{ TableName() string }); ok {
			return m.TableName()
		}
	}
	t := reflect.TypeOf(model)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return str.Plural(str.Snake(t.Name()))
}
