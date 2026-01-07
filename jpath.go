package jpath

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type JSON struct {
	v any
}

// Parse decodes raw JSON into a JSON wrapper for path access.
func Parse(b []byte) (JSON, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()

	var v any
	if err := dec.Decode(&v); err != nil {
		return JSON{}, err
	}
	return JSON{v: v}, nil
}

// MustParse panics if parsing fails.
func MustParse(b []byte) JSON {
	j, err := Parse(b)
	if err != nil {
		panic(err)
	}
	return j
}

// Get extracts a value from raw JSON using a simple path syntax.
// Example paths: "id", "name", "user.name", "[0].id".
func Get(raw []byte, path string) (any, error) {
	j, err := Parse(raw)
	if err != nil {
		return nil, err
	}
	value := j.Get(path)
	return value.Any()
}

// Get supports dot-path: "a.b.c" and array index: "items[0].id".
func (j JSON) Get(path string) Value {
	v, ok := getPath(j.v, path)
	if !ok {
		return Value{exists: false}
	}
	return Value{v: v, exists: true}
}

type Value struct {
	v      any
	exists bool
}

func (v Value) Exists() bool { return v.exists }

func (v Value) Any() (any, error) {
	if !v.exists {
		return nil, errors.New("path not found")
	}
	return v.v, nil
}

func (v Value) String() (string, error) {
	if !v.exists {
		return "", errors.New("path not found")
	}
	switch x := v.v.(type) {
	case string:
		return x, nil
	case json.Number:
		return x.String(), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	case bool:
		if x {
			return "true", nil
		}
		return "false", nil
	default:
		return "", fmt.Errorf("not a string (got %T)", v.v)
	}
}

func (v Value) Int() (int64, error) {
	if !v.exists {
		return 0, errors.New("path not found")
	}
	switch x := v.v.(type) {
	case json.Number:
		return x.Int64()
	case float64:
		return int64(x), nil
	case int64:
		return x, nil
	case int:
		return int64(x), nil
	default:
		return 0, fmt.Errorf("not a number (got %T)", v.v)
	}
}

func (v Value) Float() (float64, error) {
	if !v.exists {
		return 0, errors.New("path not found")
	}
	switch x := v.v.(type) {
	case json.Number:
		return x.Float64()
	case float64:
		return x, nil
	default:
		return 0, fmt.Errorf("not a number (got %T)", v.v)
	}
}

func (v Value) Bool() (bool, error) {
	if !v.exists {
		return false, errors.New("path not found")
	}
	x, ok := v.v.(bool)
	if !ok {
		return false, fmt.Errorf("not a bool (got %T)", v.v)
	}
	return x, nil
}

func getPath(root any, path string) (any, bool) {
	tokens := tokenize(path)
	cur := root
	for _, t := range tokens {
		switch tk := t.(type) {
		case string:
			m, ok := cur.(map[string]any)
			if !ok {
				return nil, false
			}
			nxt, ok := m[tk]
			if !ok {
				return nil, false
			}
			cur = nxt
		case int:
			a, ok := cur.([]any)
			if !ok {
				return nil, false
			}
			if tk < 0 || tk >= len(a) {
				return nil, false
			}
			cur = a[tk]
		default:
			return nil, false
		}
	}
	return cur, true
}

// tokenize supports: a.b.c, items[0].id, a[1][2].x
func tokenize(path string) []any {
	var out []any
	if path == "" {
		return out
	}

	parts := strings.Split(path, ".")
	for _, p := range parts {
		for len(p) > 0 {
			br := strings.IndexByte(p, '[')
			if br == -1 {
				out = append(out, p)
				break
			}

			if br > 0 {
				out = append(out, p[:br])
			}

			for br != -1 && br < len(p) && p[br] == '[' {
				end := strings.IndexByte(p[br:], ']')
				if end == -1 {
					out = append(out, p[br:])
					p = ""
					break
				}
				end = br + end
				idxStr := p[br+1 : end]
				idx, err := strconv.Atoi(idxStr)
				if err != nil {
					out = append(out, -1)
				} else {
					out = append(out, idx)
				}
				if end+1 >= len(p) {
					p = ""
					break
				}
				p = p[end+1:]
				br = 0
				if len(p) > 0 && p[0] != '[' {
					break
				}
			}
		}
	}
	return out
}
