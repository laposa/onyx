// Package phpserialize decodes values produced by PHP's serialize().
// Onyx stores several common_node columns (component, other_data, relations,
// display_permission_group_acl) in this format.
//
// Decoded types: nil (N), bool (b), int64 (i), float64 (d), string (s), and
// map[string]any for arrays (a) and objects (O). Array keys are converted to
// strings. Objects additionally carry their class name under "__class".
package phpserialize

import (
	"fmt"
	"strconv"
)

// Unmarshal decodes a single serialized PHP value.
func Unmarshal(data string) (any, error) {
	d := decoder{s: data}
	v, err := d.value()
	if err != nil {
		return nil, err
	}
	if d.pos != len(d.s) {
		return nil, fmt.Errorf("phpserialize: unexpected trailing data at offset %d", d.pos)
	}
	return v, nil
}

// UnmarshalMap decodes a serialized PHP array. An empty string or "N;"
// yields an empty map.
func UnmarshalMap(data string) (map[string]any, error) {
	if data == "" {
		return map[string]any{}, nil
	}
	v, err := Unmarshal(data)
	if err != nil {
		return nil, err
	}
	switch m := v.(type) {
	case nil:
		return map[string]any{}, nil
	case map[string]any:
		return m, nil
	default:
		return nil, fmt.Errorf("phpserialize: expected array, got %T", v)
	}
}

type decoder struct {
	s   string
	pos int
}

func (d *decoder) errorf(format string, args ...any) error {
	return fmt.Errorf("phpserialize: offset %d: %s", d.pos, fmt.Sprintf(format, args...))
}

func (d *decoder) expect(c byte) error {
	if d.pos >= len(d.s) || d.s[d.pos] != c {
		return d.errorf("expected %q", c)
	}
	d.pos++
	return nil
}

// until reads up to (not including) the terminator and consumes it.
func (d *decoder) until(term byte) (string, error) {
	start := d.pos
	for d.pos < len(d.s) {
		if d.s[d.pos] == term {
			v := d.s[start:d.pos]
			d.pos++
			return v, nil
		}
		d.pos++
	}
	return "", d.errorf("missing %q", term)
}

func (d *decoder) int(term byte) (int64, error) {
	raw, err := d.until(term)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, d.errorf("invalid integer %q", raw)
	}
	return n, nil
}

// str reads len:"bytes" where len is a byte count, as PHP writes it.
func (d *decoder) str() (string, error) {
	n, err := d.int(':')
	if err != nil {
		return "", err
	}
	if err := d.expect('"'); err != nil {
		return "", err
	}
	if n < 0 || d.pos+int(n) > len(d.s) {
		return "", d.errorf("string length %d out of range", n)
	}
	v := d.s[d.pos : d.pos+int(n)]
	d.pos += int(n)
	if err := d.expect('"'); err != nil {
		return "", err
	}
	return v, nil
}

func (d *decoder) value() (any, error) {
	if d.pos+1 >= len(d.s) {
		return nil, d.errorf("unexpected end of data")
	}
	kind := d.s[d.pos]
	d.pos++
	if kind == 'N' {
		return nil, d.expect(';')
	}
	if err := d.expect(':'); err != nil {
		return nil, err
	}
	switch kind {
	case 'b':
		n, err := d.int(';')
		return n != 0, err
	case 'i':
		return d.int(';')
	case 'd':
		raw, err := d.until(';')
		if err != nil {
			return nil, err
		}
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, d.errorf("invalid float %q", raw)
		}
		return f, nil
	case 's':
		v, err := d.str()
		if err != nil {
			return nil, err
		}
		return v, d.expect(';')
	case 'a':
		return d.array(nil)
	case 'O':
		class, err := d.str()
		if err != nil {
			return nil, err
		}
		if err := d.expect(':'); err != nil {
			return nil, err
		}
		return d.array(&class)
	default:
		return nil, d.errorf("unsupported type %q", kind)
	}
}

// array reads count:{key;value;...} and returns it as a map.
func (d *decoder) array(class *string) (map[string]any, error) {
	n, err := d.int(':')
	if err != nil {
		return nil, err
	}
	if err := d.expect('{'); err != nil {
		return nil, err
	}
	m := make(map[string]any, n)
	for i := int64(0); i < n; i++ {
		k, err := d.value()
		if err != nil {
			return nil, err
		}
		var key string
		switch k := k.(type) {
		case string:
			key = k
		case int64:
			key = strconv.FormatInt(k, 10)
		default:
			return nil, d.errorf("invalid array key type %T", k)
		}
		v, err := d.value()
		if err != nil {
			return nil, err
		}
		m[key] = v
	}
	if class != nil {
		m["__class"] = *class
	}
	return m, d.expect('}')
}
