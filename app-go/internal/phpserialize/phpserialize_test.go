package phpserialize

import (
	"reflect"
	"testing"
)

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		in   string
		want any
	}{
		{`N;`, nil},
		{`b:1;`, true},
		{`b:0;`, false},
		{`i:-42;`, int64(-42)},
		{`d:1.5;`, 1.5},
		{`s:5:"hello";`, "hello"},
		{`s:6:"Dáša";`, "Dáša"}, // length is in bytes, as PHP writes it
		{`s:3:"a;b";`, "a;b"},
		{`a:0:{}`, map[string]any{}},
		{`a:2:{i:0;s:1:"x";i:1;a:1:{s:1:"k";b:1;}}`, map[string]any{
			"0": "x", "1": map[string]any{"k": true},
		}},
		{`O:8:"stdClass":1:{s:1:"a";i:1;}`, map[string]any{"a": int64(1), "__class": "stdClass"}},
		// Real component value from common_node.
		{`a:6:{s:7:"mail_to";s:0:"";s:11:"mail_toname";s:0:"";s:15:"node_controller";s:13:"common_simple";s:14:"sending_failed";s:0:"";s:4:"text";s:0:"";s:4:"href";s:0:"";}`,
			map[string]any{"mail_to": "", "mail_toname": "", "node_controller": "common_simple",
				"sending_failed": "", "text": "", "href": ""}},
	}
	for _, tt := range tests {
		got, err := Unmarshal(tt.in)
		if err != nil {
			t.Errorf("Unmarshal(%q): %v", tt.in, err)
			continue
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Unmarshal(%q) = %#v, want %#v", tt.in, got, tt.want)
		}
	}
}

func TestUnmarshalErrors(t *testing.T) {
	for _, in := range []string{``, `x:1;`, `s:10:"short";`, `i:abc;`, `a:2:{i:0;i:1;}`, `i:1;trailing`, `a:1:{d:1.0;i:1;}`} {
		if _, err := Unmarshal(in); err == nil {
			t.Errorf("Unmarshal(%q): expected error", in)
		}
	}
}

func TestUnmarshalMap(t *testing.T) {
	for _, in := range []string{"", "N;"} {
		m, err := UnmarshalMap(in)
		if err != nil || len(m) != 0 {
			t.Errorf("UnmarshalMap(%q) = %v, %v; want empty map", in, m, err)
		}
	}
	if _, err := UnmarshalMap(`s:1:"x";`); err == nil {
		t.Error("UnmarshalMap of a string: expected error")
	}
	m, err := UnmarshalMap(`a:1:{s:12:"show_caption";s:1:"1";}`)
	if err != nil || m["show_caption"] != "1" {
		t.Errorf("got %v, %v", m, err)
	}
}
