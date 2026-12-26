package configjson_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/MitarashiDango/surface-texture-generator/internal/configjson"
	"github.com/MitarashiDango/surface-texture-generator/internal/srgb"
)

func parse(t *testing.T, text string) (*configjson.Document, *configjson.Object) {
	t.Helper()
	doc, root := configjson.Parse([]byte(text))
	if root == nil {
		t.Fatalf("Parse(%s) returned no object: %v", text, doc.Finish())
	}
	return doc, root
}

func assertProblems(t *testing.T, doc *configjson.Document, want ...configjson.Problem) {
	t.Helper()
	got := doc.Finish()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %v; want %v", got, want)
	}
}

func TestParseRejectsDocumentsThatAreNotASingleObject(t *testing.T) {
	tests := []string{
		``,
		`{`,
		`{"a": 1,}`,
		`[]`,
		`1`,
		`"text"`,
		`null`,
		`{} {}`,
	}
	for _, text := range tests {
		doc, root := configjson.Parse([]byte(text))
		problems := doc.Finish()
		if root != nil || len(problems) != 1 || problems[0].Path != "" {
			t.Errorf("Parse(%q): object = %v, problems = %v; want no object and 1 problem at the top level", text, root, problems)
		}
	}
}

func TestParseSkipsALeadingByteOrderMark(t *testing.T) {
	doc, root := parse(t, "\uFEFF"+`{"value": 7}`)
	value := root.Number("value", 0, configjson.Any)

	if value != 7 {
		t.Errorf("value = %v; want 7", value)
	}
	assertProblems(t, doc)
}

func TestParseReportsTheLineAndColumnOfSyntaxErrors(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"{\n  \"a\": 1,\n  \"b\": oops\n}", "line 3, column 8"},
		{`{"a": 1,}`, "line 1, column 9"},
		{"{\n  \"label\": \"abc\n}", "line 2, column 16"},
		{`x`, "line 1, column 1"},
		{"{\"名前\": 1,\n\"幅\": ?}", "line 2, column 6"},
	}
	for _, test := range tests {
		doc, _ := configjson.Parse([]byte(test.text))
		problems := doc.Finish()
		if len(problems) != 1 || !strings.Contains(problems[0].Message, test.want) {
			t.Errorf("Parse(%q): problems = %v; want 1 problem that contains %q", test.text, problems, test.want)
		}
	}
}

func TestFieldsThatAreNotReadAreReportedAsUnknown(t *testing.T) {
	doc, root := parse(t, `{"zeta": 1, "known": 2, "alpha": 3, "nested": {"known": 4, "extra": 5}}`)
	root.Number("known", 0, configjson.Any)
	root.Object("nested").Number("known", 0, configjson.Any)

	assertProblems(t, doc,
		configjson.Problem{Path: "alpha", Message: "unknown field"},
		configjson.Problem{Path: "zeta", Message: "unknown field"},
		configjson.Problem{Path: "nested.extra", Message: "unknown field"},
	)
}

func TestIgnoredFieldsAreNotReportedAndNotValidated(t *testing.T) {
	doc, root := parse(t, `{"unused": null, "group": {"a": null, "b": "text"}}`)
	root.Ignore("unused", "absent")
	root.Object("group").IgnoreRest()

	assertProblems(t, doc)
}

func TestNullIsRejectedForEveryKindOfValue(t *testing.T) {
	doc, root := parse(t, `{"number": null, "flag": null, "text": null, "choice": null, "color": null, "object": null, "array": null}`)
	root.Number("number", 0, configjson.Any)
	root.Bool("flag", false)
	root.String("text", "")
	root.Enum("choice", "a", "a", "b")
	root.Color("color", srgb.Color{})
	root.Object("object")
	root.Array("array")

	assertProblems(t, doc,
		configjson.Problem{Path: "number", Message: "must not be null"},
		configjson.Problem{Path: "flag", Message: "must not be null"},
		configjson.Problem{Path: "text", Message: "must not be null"},
		configjson.Problem{Path: "choice", Message: "must not be null"},
		configjson.Problem{Path: "color", Message: "must not be null"},
		configjson.Problem{Path: "object", Message: "must not be null"},
		configjson.Problem{Path: "array", Message: "must not be null"},
	)
}

func TestValuesOfTheWrongTypeAreRejectedAndReplacedByTheFallback(t *testing.T) {
	doc, root := parse(t, `{"number": "1", "flag": 1, "text": 2, "color": 3, "object": [], "array": {}}`)
	number := root.Number("number", 1.5, configjson.Any)
	flag := root.Bool("flag", true)
	text := root.String("text", "fallback")
	color := root.Color("color", srgb.Color{R: 1, G: 2, B: 3})
	object := root.Object("object")
	array := root.Array("array")

	if number != 1.5 || !flag || text != "fallback" || color != (srgb.Color{R: 1, G: 2, B: 3}) || object != nil || array != nil {
		t.Errorf("got %v, %v, %q, %v, %v, %v; want the fallback of each accessor", number, flag, text, color, object, array)
	}
	assertProblems(t, doc,
		configjson.Problem{Path: "number", Message: "must be a number"},
		configjson.Problem{Path: "flag", Message: "must be true or false"},
		configjson.Problem{Path: "text", Message: "must be a string"},
		configjson.Problem{Path: "color", Message: `must be a color in the form "#RRGGBB"`},
		configjson.Problem{Path: "object", Message: "must be an object"},
		configjson.Problem{Path: "array", Message: "must be an array"},
	)
}

func TestValuesOfTheRightTypeAreReturned(t *testing.T) {
	doc, root := parse(t, `{"number": 2.5, "flag": true, "text": "hello", "choice": "b", "color": "#102030", "object": {"inner": 7}, "array": [1, 2]}`)
	number := root.Number("number", 0, configjson.Any)
	flag := root.Bool("flag", false)
	text := root.String("text", "")
	choice, choiceValid := root.Enum("choice", "a", "a", "b")
	color := root.Color("color", srgb.Color{})
	inner := root.Object("object").Number("inner", 0, configjson.Any)
	array := root.Array("array")

	if number != 2.5 || !flag || text != "hello" || choice != "b" || !choiceValid || color != (srgb.Color{R: 0x10, G: 0x20, B: 0x30}) || inner != 7 {
		t.Errorf("got %v, %v, %q, %q, %v, %v, %v", number, flag, text, choice, choiceValid, color, inner)
	}
	if array.Len() != 2 || array.Number(0, configjson.Any) != 1 || array.Number(1, configjson.Any) != 2 {
		t.Errorf("array was not read as [1, 2]")
	}
	assertProblems(t, doc)
}

func TestMissingOptionalFieldsUseTheFallback(t *testing.T) {
	doc, root := parse(t, `{}`)
	number := root.Number("number", 1.5, configjson.Positive)
	integer := root.Integer("integer", 42, 0, 100)
	flag := root.Bool("flag", true)
	text := root.String("text", "fallback")
	choice, choiceValid := root.Enum("choice", "a", "a", "b")
	color := root.Color("color", srgb.Color{R: 1, G: 2, B: 3})

	if number != 1.5 || integer != 42 || !flag || text != "fallback" || choice != "a" || !choiceValid || color != (srgb.Color{R: 1, G: 2, B: 3}) {
		t.Errorf("got %v, %v, %v, %q, %q, %v, %v; want the fallback of each accessor", number, integer, flag, text, choice, choiceValid, color)
	}
	if root.Object("object") != nil || root.Array("array") != nil {
		t.Errorf("a missing object or array must be returned as nil")
	}
	assertProblems(t, doc)
}

func TestMissingRequiredFieldsAreReported(t *testing.T) {
	doc, root := parse(t, `{}`)
	root.RequiredNumber("number", configjson.Any)
	root.RequiredString("text")
	root.RequiredColor("color")
	root.RequiredObject("object")
	root.RequiredArray("array")

	assertProblems(t, doc,
		configjson.Problem{Path: "number", Message: "is required"},
		configjson.Problem{Path: "text", Message: "is required"},
		configjson.Problem{Path: "color", Message: "is required"},
		configjson.Problem{Path: "object", Message: "is required"},
		configjson.Problem{Path: "array", Message: "is required"},
	)
}

func TestAnObjectThatWasNotGivenYieldsFallbacksWithoutProblems(t *testing.T) {
	doc, root := parse(t, `{}`)
	missing := root.Object("missing")

	number := missing.Number("number", 1.5, configjson.Positive)
	required := missing.RequiredNumber("required", configjson.Positive)
	nested := missing.RequiredObject("nested")
	length := missing.RequiredArray("array").Len()
	missing.Problem("number", "must not be reported")
	missing.Ignore("anything")
	missing.IgnoreRest()

	if number != 1.5 || required != 0 || nested != nil || length != 0 || missing.Has("number") {
		t.Errorf("got %v, %v, %v, %v", number, required, nested, length)
	}
	assertProblems(t, doc)
}

func TestNumberConstraints(t *testing.T) {
	tests := []struct {
		name       string
		constraint configjson.Constraint
		value      string
		wantValid  bool
	}{
		{"positive accepts a value above 0", configjson.Positive, "0.001", true},
		{"positive rejects 0", configjson.Positive, "0", false},
		{"positive rejects a negative value", configjson.Positive, "-0.001", false},
		{"non-negative accepts 0", configjson.NonNegative, "0", true},
		{"non-negative rejects a negative value", configjson.NonNegative, "-0.001", false},
		{"at-least accepts the lower bound", configjson.AtLeast(0.1), "0.1", true},
		{"at-least rejects a value below the lower bound", configjson.AtLeast(0.1), "0.099", false},
		{"between accepts the lower bound", configjson.Between(-0.5, 0.5), "-0.5", true},
		{"between accepts the upper bound", configjson.Between(-0.5, 0.5), "0.5", true},
		{"between rejects a value below the lower bound", configjson.Between(-0.5, 0.5), "-0.501", false},
		{"between rejects a value above the upper bound", configjson.Between(-0.5, 0.5), "0.501", false},
		{"above-up-to rejects the lower bound", configjson.AboveUpTo(0, 0.5), "0", false},
		{"above-up-to accepts a value above the lower bound", configjson.AboveUpTo(0, 0.5), "0.001", true},
		{"above-up-to accepts the upper bound", configjson.AboveUpTo(0, 0.5), "0.5", true},
		{"above-up-to rejects a value above the upper bound", configjson.AboveUpTo(0, 0.5), "0.501", false},
		{"any accepts a negative value", configjson.Any, "-1e30", true},
		{"a number too large for float64 is rejected", configjson.Any, "1e999", false},
	}
	for _, test := range tests {
		doc, root := parse(t, `{"value": `+test.value+`}`)
		root.Number("value", 0, test.constraint)
		if valid := len(doc.Finish()) == 0; valid != test.wantValid {
			t.Errorf("%s: valid = %v; want %v", test.name, valid, test.wantValid)
		}
	}
}

func TestInteger(t *testing.T) {
	tests := []struct {
		value     string
		want      int64
		wantValid bool
	}{
		{"7", 7, true},
		{"7.0", 7, true},
		{"-5", -5, true},
		{"10", 10, true},
		{"7.5", 0, false},
		{"-6", 0, false},
		{"11", 0, false},
		{`"7"`, 0, false},
	}
	for _, test := range tests {
		doc, root := parse(t, `{"value": `+test.value+`}`)
		got := root.Integer("value", 0, -5, 10)
		valid := len(doc.Finish()) == 0
		if got != test.want || valid != test.wantValid {
			t.Errorf("Integer(%s) = %v, valid %v; want %v, valid %v", test.value, got, valid, test.want, test.wantValid)
		}
	}
}

func TestEnumRejectsValuesOutsideTheAllowedSet(t *testing.T) {
	tests := []string{`"c"`, `"A"`, `""`, `1`}
	for _, value := range tests {
		doc, root := parse(t, `{"choice": `+value+`}`)
		got, valid := root.Enum("choice", "a", "a", "b")
		if got != "a" || valid {
			t.Errorf("Enum(%s) = %q, %v; want the fallback and false", value, got, valid)
		}
		assertProblems(t, doc, configjson.Problem{Path: "choice", Message: `must be one of "a", "b"`})
	}
}

func TestRequiredEnum(t *testing.T) {
	tests := []struct {
		text        string
		want        string
		wantValid   bool
		wantMessage string
	}{
		{`{"choice": "b"}`, "b", true, ""},
		{`{}`, "", false, "is required"},
		{`{"choice": "c"}`, "", false, `must be one of "a", "b"`},
		{`{"choice": null}`, "", false, "must not be null"},
	}
	for _, test := range tests {
		doc, root := parse(t, test.text)
		got, valid := root.RequiredEnum("choice", "a", "b")
		if got != test.want || valid != test.wantValid {
			t.Errorf("RequiredEnum in %s = %q, %v; want %q, %v", test.text, got, valid, test.want, test.wantValid)
		}
		if test.wantValid {
			assertProblems(t, doc)
		} else {
			assertProblems(t, doc, configjson.Problem{Path: "choice", Message: test.wantMessage})
		}
	}
}

func TestArrayItemsReportTheirIndex(t *testing.T) {
	doc, root := parse(t, `{"objects": [{}, 5], "numbers": [1, "x", -1]}`)
	objects := root.Array("objects")
	objects.Object(0)
	second := objects.Object(1)
	numbers := root.Array("numbers")
	numbers.Number(0, configjson.NonNegative)
	numbers.Number(1, configjson.NonNegative)
	numbers.Number(2, configjson.NonNegative)

	if second != nil {
		t.Errorf("an item that is not an object must be returned as nil")
	}
	assertProblems(t, doc,
		configjson.Problem{Path: "objects[1]", Message: "must be an object"},
		configjson.Problem{Path: "numbers[1]", Message: "must be a number"},
		configjson.Problem{Path: "numbers[2]", Message: "must be 0 or greater"},
	)
}
