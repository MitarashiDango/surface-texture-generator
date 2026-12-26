package configjson

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

const SchemaVersion = 1

type Object struct {
	doc    *Document
	path   string
	fields map[string]any
	seen   map[string]bool
}

func (o *Object) RequireSchemaVersion() (supported bool) {
	if !o.Has("schemaVersion") {
		o.Problem("schemaVersion", "is required")
	}
	if version := o.Number("schemaVersion", SchemaVersion, Any); version != SchemaVersion {
		o.Problem("schemaVersion", fmt.Sprintf("version %s is not supported (this roadtex supports version %d)",
			strconv.FormatFloat(version, 'f', -1, 64), SchemaVersion))
		o.IgnoreRest()
		return false
	}
	return true
}

func (o *Object) Seed() int32 {
	return int32(o.Integer("seed", 42, math.MinInt32, math.MaxInt32))
}

func (o *Object) Path(name string) string {
	if o.path == "" {
		return name
	}
	return o.path + "." + name
}

func (o *Object) Problem(name, message string) {
	if o == nil {
		return
	}
	o.doc.add(o.Path(name), message)
}

func (o *Object) Ignore(names ...string) {
	if o == nil {
		return
	}
	for _, name := range names {
		o.seen[name] = true
	}
}

func (o *Object) IgnoreRest() {
	if o == nil {
		return
	}
	for name := range o.fields {
		o.seen[name] = true
	}
}

func (o *Object) Has(name string) bool {
	if o == nil {
		return false
	}
	_, present := o.fields[name]
	return present
}

func (o *Object) take(name string, required bool) (any, bool) {
	if o == nil {
		return nil, false
	}
	o.seen[name] = true
	raw, present := o.fields[name]
	if !present {
		if required {
			o.doc.add(o.Path(name), "is required")
		}
		return nil, false
	}
	if raw == nil {
		o.doc.add(o.Path(name), "must not be null")
		return nil, false
	}
	return raw, true
}

func (o *Object) number(name string, required bool, constraint Constraint) (float64, bool) {
	raw, ok := o.take(name, required)
	if !ok {
		return 0, false
	}
	return checkNumber(o.doc, o.Path(name), raw, constraint)
}

func (o *Object) Number(name string, fallback float64, constraint Constraint) float64 {
	if value, ok := o.number(name, false, constraint); ok {
		return value
	}
	return fallback
}

func (o *Object) RequiredNumber(name string, constraint Constraint) float64 {
	value, _ := o.number(name, true, constraint)
	return value
}

func (o *Object) Integer(name string, fallback, low, high int64) int64 {
	value, ok := o.number(name, false, Any)
	if !ok {
		return fallback
	}
	if value != math.Trunc(value) || value < float64(low) || value > float64(high) {
		o.doc.add(o.Path(name), fmt.Sprintf("must be an integer from %d to %d", low, high))
		return fallback
	}
	return int64(value)
}

func (o *Object) Bool(name string, fallback bool) bool {
	raw, ok := o.take(name, false)
	if !ok {
		return fallback
	}
	value, isBool := raw.(bool)
	if !isBool {
		o.doc.add(o.Path(name), "must be true or false")
		return fallback
	}
	return value
}

func (o *Object) text(name string, required bool) (string, bool) {
	raw, ok := o.take(name, required)
	if !ok {
		return "", false
	}
	value, isString := raw.(string)
	if !isString {
		o.doc.add(o.Path(name), "must be a string")
		return "", false
	}
	return value, true
}

func (o *Object) String(name, fallback string) string {
	if value, ok := o.text(name, false); ok {
		return value
	}
	return fallback
}

func (o *Object) RequiredString(name string) (string, bool) {
	return o.text(name, true)
}

func (o *Object) Enum(name, fallback string, allowed ...string) (value string, valid bool) {
	if !o.Has(name) {
		o.Ignore(name)
		return fallback, true
	}
	if value, valid = o.enum(name, false, allowed); valid {
		return value, true
	}
	return fallback, false
}

func (o *Object) RequiredEnum(name string, allowed ...string) (value string, valid bool) {
	return o.enum(name, true, allowed)
}

func (o *Object) enum(name string, required bool, allowed []string) (value string, valid bool) {
	raw, ok := o.take(name, required)
	if !ok {
		return "", false
	}
	if value, isString := raw.(string); isString && slices.Contains(allowed, value) {
		return value, true
	}
	quoted := make([]string, len(allowed))
	for i, value := range allowed {
		quoted[i] = fmt.Sprintf("%q", value)
	}
	o.doc.add(o.Path(name), "must be one of "+strings.Join(quoted, ", "))
	return "", false
}

func (o *Object) color(name string, required bool) (srgb.Color, bool) {
	raw, ok := o.take(name, required)
	if !ok {
		return srgb.Color{}, false
	}
	text, _ := raw.(string)
	color, valid := srgb.ParseHex(text)
	if !valid {
		o.doc.add(o.Path(name), `must be a color in the form "#RRGGBB"`)
		return srgb.Color{}, false
	}
	return color, true
}

func (o *Object) Color(name string, fallback srgb.Color) srgb.Color {
	if value, ok := o.color(name, false); ok {
		return value
	}
	return fallback
}

func (o *Object) RequiredColor(name string) srgb.Color {
	value, _ := o.color(name, true)
	return value
}

func (o *Object) object(name string, required bool) *Object {
	raw, ok := o.take(name, required)
	if !ok {
		return nil
	}
	fields, isObject := raw.(map[string]any)
	if !isObject {
		o.doc.add(o.Path(name), "must be an object")
		return nil
	}
	return o.doc.newObject(o.Path(name), fields)
}

func (o *Object) Object(name string) *Object {
	return o.object(name, false)
}

func (o *Object) RequiredObject(name string) *Object {
	return o.object(name, true)
}

func (o *Object) array(name string, required bool) *Array {
	raw, ok := o.take(name, required)
	if !ok {
		return nil
	}
	items, isArray := raw.([]any)
	if !isArray {
		o.doc.add(o.Path(name), "must be an array")
		return nil
	}
	return &Array{doc: o.doc, path: o.Path(name), items: items}
}

func (o *Object) Array(name string) *Array {
	return o.array(name, false)
}

func (o *Object) RequiredArray(name string) *Array {
	return o.array(name, true)
}

type Array struct {
	doc   *Document
	path  string
	items []any
}

func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.items)
}

func (a *Array) itemPath(index int) string {
	return fmt.Sprintf("%s[%d]", a.path, index)
}

func (a *Array) Object(index int) *Object {
	fields, isObject := a.items[index].(map[string]any)
	if !isObject {
		a.doc.add(a.itemPath(index), "must be an object")
		return nil
	}
	return a.doc.newObject(a.itemPath(index), fields)
}

func (a *Array) Number(index int, constraint Constraint) float64 {
	value, _ := checkNumber(a.doc, a.itemPath(index), a.items[index], constraint)
	return value
}

func checkNumber(doc *Document, path string, raw any, constraint Constraint) (float64, bool) {
	number, isNumber := raw.(json.Number)
	if !isNumber {
		doc.add(path, "must be a number")
		return 0, false
	}
	value, err := number.Float64()
	if err != nil {
		doc.add(path, "is outside the range of representable numbers")
		return 0, false
	}
	if constraint.holds != nil && !constraint.holds(value) {
		doc.add(path, constraint.requirement)
		return 0, false
	}
	return value, true
}

type Constraint struct {
	requirement string
	holds       func(float64) bool
}

var (
	Any         = Constraint{}
	Positive    = Constraint{"must be greater than 0", func(value float64) bool { return value > 0 }}
	NonNegative = Constraint{"must be 0 or greater", func(value float64) bool { return value >= 0 }}
)

func AtLeast(low float64) Constraint {
	return Constraint{
		requirement: fmt.Sprintf("must be %g or greater", low),
		holds:       func(value float64) bool { return value >= low },
	}
}

func Between(low, high float64) Constraint {
	return Constraint{
		requirement: fmt.Sprintf("must be from %g to %g", low, high),
		holds:       func(value float64) bool { return value >= low && value <= high },
	}
}

func AboveUpTo(low, high float64) Constraint {
	return Constraint{
		requirement: fmt.Sprintf("must be greater than %g and no more than %g", low, high),
		holds:       func(value float64) bool { return value > low && value <= high },
	}
}
