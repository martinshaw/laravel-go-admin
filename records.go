package admin

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

func (b boundResource) list(r *web.Request) (map[string]any, error) {
	page := 1
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			page = n
		}
	}
	per := 30
	if v := r.URL.Query().Get("per"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			if n > 100 {
				n = 100
			}
			per = n
		}
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	sort := r.URL.Query().Get("sort")
	dir := r.URL.Query().Get("dir")
	if dir != "desc" {
		dir = "asc"
	}

	q := db.Table(b.tableName())
	if search != "" {
		cols := b.table().SearchableNames()
		if len(cols) > 0 {
			term := "%" + search + "%"
			q = q.WhereGroup(func(q *db.Query) *db.Query {
				for i, col := range cols {
					if i == 0 {
						q = q.WhereLike(col, term, false)
					} else {
						q = q.OrWhereLike(col, term, false)
					}
				}
				return q
			})
		}
	}
	sortable := map[string]bool{}
	for _, c := range b.table().Columns {
		if c.Sortable {
			sortable[c.Name] = true
		}
	}
	if sort != "" && sortable[sort] {
		if dir == "desc" {
			q = q.OrderByDesc(sort)
		} else {
			q = q.OrderBy(sort)
		}
	} else {
		q = q.OrderByDesc("id")
	}

	total, err := q.Count(r)
	if err != nil {
		return nil, err
	}
	offset := (page - 1) * per
	slice := newSlice(b.raw.Model())
	if err := q.Offset(offset).Limit(per).GetInto(r, slice); err != nil {
		return nil, err
	}
	last := int(total) / per
	if int(total)%per != 0 {
		last++
	}
	if last < 1 {
		last = 1
	}
	return map[string]any{
		"data":         reflect.ValueOf(slice).Elem().Interface(),
		"total":        total,
		"current_page": page,
		"last_page":    last,
		"per_page":     per,
	}, nil
}

func (b boundResource) find(r *web.Request, id string) (any, error) {
	ptr := newPointer(b.raw.Model())
	err := db.Table(b.tableName()).Where("id", "=", id).FirstInto(r, ptr)
	if err != nil {
		return nil, err
	}
	return ptr, nil
}

func (b boundResource) create(r *web.Request, values map[string]any) (any, error) {
	ptr := newPointer(b.raw.Model())
	if err := fillStruct(ptr, values, b.form().Names()); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	setTimeField(ptr, "CreatedAt", now)
	setTimeField(ptr, "UpdatedAt", now)
	if err := b.beforeCreate(r, ptr); err != nil {
		return nil, err
	}
	if err := b.beforeSave(r, ptr); err != nil {
		return nil, err
	}
	vals, err := structValues(ptr, true)
	if err != nil {
		return nil, err
	}
	id, err := db.Table(b.tableName()).InsertGetID(r, vals)
	if err != nil {
		return nil, err
	}
	rec, err := b.find(r, strconv.FormatInt(id, 10))
	if err != nil {
		return nil, err
	}
	if err := b.afterCreate(r, rec); err != nil {
		return nil, err
	}
	if err := b.afterSave(r, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (b boundResource) update(r *web.Request, id string, values map[string]any) (any, error) {
	existing, err := b.find(r, id)
	if err != nil {
		return nil, err
	}
	if err := fillStruct(existing, values, b.form().Names()); err != nil {
		return nil, err
	}
	setTimeField(existing, "UpdatedAt", time.Now().UTC())
	if err := b.beforeSave(r, existing); err != nil {
		return nil, err
	}
	vals, err := structValues(existing, false)
	if err != nil {
		return nil, err
	}
	if _, err := db.Table(b.tableName()).Where("id", "=", id).Update(r, vals); err != nil {
		return nil, err
	}
	rec, err := b.find(r, id)
	if err != nil {
		return nil, err
	}
	if err := b.afterSave(r, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (b boundResource) delete(r *web.Request, id string) error {
	rec, err := b.find(r, id)
	if err != nil {
		return err
	}
	if err := b.beforeDelete(r, rec); err != nil {
		return err
	}
	if _, err := db.Table(b.tableName()).Where("id", "=", id).Delete(r); err != nil {
		return err
	}
	return b.afterDelete(r, rec)
}

func newPointer(model any) any {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Pointer {
		return reflect.New(t.Elem()).Interface()
	}
	return reflect.New(t).Interface()
}

func newSlice(model any) any {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return reflect.New(reflect.SliceOf(t)).Interface()
}

func fillStruct(dest any, values map[string]any, allowed []string) error {
	v := reflect.ValueOf(dest)
	if v.Kind() != reflect.Pointer {
		return fmt.Errorf("admin: fill needs a pointer")
	}
	v = v.Elem()
	allow := map[string]bool{}
	for _, n := range allowed {
		allow[n] = true
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		col := columnOf(sf)
		if !allow[col] {
			continue
		}
		raw, ok := values[col]
		if !ok {
			if j := jsonOf(sf); j != col {
				raw, ok = values[j]
			}
		}
		if !ok {
			continue
		}
		if err := setField(v.Field(i), raw); err != nil {
			return fmt.Errorf("admin: field %s: %w", col, err)
		}
	}
	return nil
}

func columnOf(sf reflect.StructField) string {
	dbTag := sf.Tag.Get("db")
	name := strings.Split(dbTag, ",")[0]
	if name != "" && name != "-" {
		return name
	}
	jsonTag := sf.Tag.Get("json")
	j := strings.Split(jsonTag, ",")[0]
	if j != "" && j != "-" {
		return j
	}
	return snakeField(sf.Name)
}

func jsonOf(sf reflect.StructField) string {
	j := strings.Split(sf.Tag.Get("json"), ",")[0]
	if j != "" && j != "-" {
		return j
	}
	return columnOf(sf)
}

func snakeField(name string) string {
	var b strings.Builder
	for i, r := range name {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte('_')
		}
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r + 32)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func setField(f reflect.Value, raw any) error {
	if !f.CanSet() {
		return nil
	}
	if raw == nil {
		if f.Kind() == reflect.Pointer {
			f.Set(reflect.Zero(f.Type()))
		}
		return nil
	}
	if f.Kind() == reflect.Pointer {
		if f.IsNil() {
			f.Set(reflect.New(f.Type().Elem()))
		}
		return setField(f.Elem(), raw)
	}
	switch f.Kind() {
	case reflect.String:
		f.SetString(fmt.Sprint(raw))
	case reflect.Bool:
		f.SetBool(asBool(raw))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := asInt(raw)
		if err != nil {
			return err
		}
		f.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := asInt(raw)
		if err != nil {
			return err
		}
		f.SetUint(uint64(n))
	case reflect.Float32, reflect.Float64:
		n, err := asFloat(raw)
		if err != nil {
			return err
		}
		f.SetFloat(n)
	case reflect.Struct:
		if f.Type() == reflect.TypeOf(time.Time{}) {
			t, err := asTime(raw)
			if err != nil {
				return err
			}
			f.Set(reflect.ValueOf(t))
		}
	}
	return nil
}

func asBool(raw any) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case string:
		return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "on")
	case float64:
		return v != 0
	default:
		return false
	}
}

func asInt(raw any) (int64, error) {
	switch v := raw.(type) {
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case float64:
		return int64(v), nil
	case string:
		if v == "" {
			return 0, nil
		}
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("not an integer")
	}
}

func asFloat(raw any) (float64, error) {
	switch v := raw.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		if v == "" {
			return 0, nil
		}
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("not a number")
	}
}

func asTime(raw any) (time.Time, error) {
	switch v := raw.(type) {
	case time.Time:
		return v, nil
	case string:
		if v == "" {
			return time.Time{}, nil
		}
		if t, err := time.Parse("2006-01-02", v); err == nil {
			return t, nil
		}
		return time.Parse(time.RFC3339, v)
	default:
		return time.Time{}, fmt.Errorf("not a date")
	}
}

func setTimeField(ptr any, name string, t time.Time) {
	v := reflect.ValueOf(ptr).Elem()
	f := v.FieldByName(name)
	if !f.IsValid() || !f.CanSet() {
		return
	}
	if f.Kind() == reflect.Pointer {
		n := t
		f.Set(reflect.ValueOf(&n))
		return
	}
	if f.Type() == reflect.TypeOf(time.Time{}) {
		f.Set(reflect.ValueOf(t))
	}
}

func structValues(ptr any, creating bool) (db.Values, error) {
	v := reflect.ValueOf(ptr)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	t := v.Type()
	vals := db.Values{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		if sf.Tag.Get("db") == "-" || sf.Tag.Get("model") != "" {
			continue
		}
		if sf.Name == "ID" && creating {
			continue
		}
		col := columnOf(sf)
		if col == "-" {
			continue
		}
		fv := v.Field(i)
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				vals[col] = nil
				continue
			}
			fv = fv.Elem()
		}
		vals[col] = fv.Interface()
	}
	return vals, nil
}

func recordMap(record any) map[string]any {
	v := reflect.ValueOf(record)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return map[string]any{}
	}
	out := map[string]any{}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() || sf.Tag.Get("json") == "-" {
			continue
		}
		key := jsonOf(sf)
		fv := v.Field(i)
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() {
				out[key] = nil
				continue
			}
			fv = fv.Elem()
		}
		out[key] = fv.Interface()
	}
	return out
}
