package configjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"unicode/utf8"
)

var utf8ByteOrderMark = []byte("\uFEFF")

type Problem struct {
	Path    string
	Message string
}

type Document struct {
	problems []Problem
	objects  []*Object
}

func Parse(data []byte) (*Document, *Object) {
	doc := &Document{}
	data = bytes.TrimPrefix(data, utf8ByteOrderMark)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		var syntaxError *json.SyntaxError
		if errors.As(err, &syntaxError) {
			line, column := positionOfInvalidCharacter(data, syntaxError)
			doc.add("", fmt.Sprintf("invalid JSON at line %d, column %d: %v", line, column, err))
		} else {
			doc.add("", fmt.Sprintf("invalid JSON: %v", err))
		}
		return doc, nil
	}
	if _, err := decoder.Token(); err != io.EOF {
		doc.add("", "invalid JSON: unexpected data after the top-level value")
		return doc, nil
	}
	fields, ok := value.(map[string]any)
	if !ok {
		doc.add("", "must be an object")
		return doc, nil
	}
	return doc, doc.newObject("", fields)
}

func positionOfInvalidCharacter(data []byte, syntaxError *json.SyntaxError) (line, column int) {
	throughInvalidCharacter := data[:syntaxError.Offset]
	_, invalidCharacterSize := utf8.DecodeLastRune(throughInvalidCharacter)
	before := throughInvalidCharacter[:len(throughInvalidCharacter)-invalidCharacterSize]
	lineStart := bytes.LastIndexByte(before, '\n') + 1
	return bytes.Count(before, []byte("\n")) + 1, utf8.RuneCount(before[lineStart:]) + 1
}

func (d *Document) Finish() []Problem {
	for _, object := range d.objects {
		var unknown []string
		for name := range object.fields {
			if !object.seen[name] {
				unknown = append(unknown, name)
			}
		}
		sort.Strings(unknown)
		for _, name := range unknown {
			d.add(object.Path(name), "unknown field")
		}
	}
	return d.problems
}

func (d *Document) add(path, message string) {
	d.problems = append(d.problems, Problem{Path: path, Message: message})
}

func (d *Document) newObject(path string, fields map[string]any) *Object {
	object := &Object{doc: d, path: path, fields: fields, seen: map[string]bool{}}
	d.objects = append(d.objects, object)
	return object
}
