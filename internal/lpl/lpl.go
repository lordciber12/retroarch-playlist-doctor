// Package lpl reads and writes RetroArch JSON playlists (.lpl, RetroArch 1.7.5+).
//
// Unknown fields are preserved and key order is kept, so a parse/serialize round
// trip of a file written by RetroArch is byte-identical.
package lpl

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// ErrLegacy is returned for the old (pre-1.7.5) line based playlist format.
var ErrLegacy = errors.New("legacy text playlist format is not supported (JSON .lpl required)")

// Object is a JSON object that remembers key order and keeps values raw.
type Object struct {
	keys []string
	vals map[string]json.RawMessage
}

// NewObject returns an empty object.
func NewObject() *Object { return &Object{vals: map[string]json.RawMessage{}} }

// Keys returns the keys in file order.
func (o *Object) Keys() []string { return append([]string(nil), o.keys...) }

// Has reports whether the key exists.
func (o *Object) Has(k string) bool { _, ok := o.vals[k]; return ok }

// Raw returns the raw JSON value of a key.
func (o *Object) Raw(k string) (json.RawMessage, bool) { v, ok := o.vals[k]; return v, ok }

// String returns the string value of a key, or "" when absent or not a string.
func (o *Object) String(k string) string {
	raw, ok := o.vals[k]
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) != nil {
		return ""
	}
	return s
}

// SetRaw sets a raw JSON value, appending the key if new.
func (o *Object) SetRaw(k string, raw json.RawMessage) {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = raw
}

// SetString sets a string value, appending the key if new.
func (o *Object) SetString(k, v string) { o.SetRaw(k, json.RawMessage(quote(v))) }

// Clone returns a deep copy.
func (o *Object) Clone() *Object {
	c := NewObject()
	for _, k := range o.keys {
		c.SetRaw(k, append(json.RawMessage(nil), o.vals[k]...))
	}
	return c
}

func quote(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return string(bytes.TrimRight(b.Bytes(), "\n"))
}

func parseObject(data []byte) (*Object, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, errors.New("expected a JSON object")
	}
	o := NewObject()
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, err
		}
		k, ok := kt.(string)
		if !ok {
			return nil, errors.New("expected a string key")
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		o.SetRaw(k, raw)
	}
	if _, err := dec.Token(); err != nil { // closing brace
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after the JSON object")
	}
	return o, nil
}

// Playlist is a parsed playlist: the header fields plus the item list.
type Playlist struct {
	Root            *Object // header fields; the "items" key position is kept
	Items           []*Object
	trailingNewline bool
}

// New returns an empty playlist with RetroArch's default header.
func New() *Playlist {
	r := NewObject()
	r.SetString("version", "1.5")
	r.SetString("default_core_path", "")
	r.SetString("default_core_name", "")
	for _, k := range []string{"label_display_mode", "right_thumbnail_mode", "left_thumbnail_mode", "sort_mode"} {
		r.SetRaw(k, json.RawMessage("0"))
	}
	r.SetRaw("items", json.RawMessage("[]"))
	return &Playlist{Root: r, trailingNewline: true}
}

// Parse parses playlist bytes. ErrLegacy is returned for non-JSON playlists.
func Parse(data []byte) (*Playlist, error) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, errors.New("file is empty")
	}
	if trimmed[0] != '{' {
		return nil, ErrLegacy
	}
	root, err := parseObject(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	p := &Playlist{Root: root, trailingNewline: len(data) > 0 && data[len(data)-1] == '\n'}
	if raw, ok := root.Raw("items"); ok {
		var rawItems []json.RawMessage
		if err := json.Unmarshal(raw, &rawItems); err != nil {
			return nil, fmt.Errorf("\"items\" is not an array: %w", err)
		}
		for i, ri := range rawItems {
			it, err := parseObject(ri)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			p.Items = append(p.Items, it)
		}
	}
	return p, nil
}

// Marshal serializes the playlist in RetroArch's layout (2-space indent).
func (p *Playlist) Marshal() ([]byte, error) {
	var b bytes.Buffer
	keys := p.Root.Keys()
	if !p.Root.Has("items") {
		keys = append(keys, "items")
	}
	b.WriteString("{")
	for i, k := range keys {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString("\n  " + quote(k) + ": ")
		if k != "items" {
			raw, _ := p.Root.Raw(k)
			if err := writeRaw(&b, raw, "  "); err != nil {
				return nil, err
			}
			continue
		}
		if len(p.Items) == 0 {
			b.WriteString("[]")
			continue
		}
		b.WriteString("[")
		for j, it := range p.Items {
			if j > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n    {")
			for n, ik := range it.keys {
				if n > 0 {
					b.WriteString(",")
				}
				b.WriteString("\n      " + quote(ik) + ": ")
				if err := writeRaw(&b, it.vals[ik], "      "); err != nil {
					return nil, err
				}
			}
			b.WriteString("\n    }")
		}
		b.WriteString("\n  ]")
	}
	b.WriteString("\n}")
	if p.trailingNewline {
		b.WriteString("\n")
	}
	return b.Bytes(), nil
}

func writeRaw(b *bytes.Buffer, raw json.RawMessage, prefix string) error {
	if len(raw) == 0 {
		return errors.New("empty value")
	}
	return json.Indent(b, raw, prefix, "  ")
}

// Convenience accessors for the well-known item fields.

func Path(it *Object) string     { return it.String("path") }
func Label(it *Object) string    { return it.String("label") }
func CorePath(it *Object) string { return it.String("core_path") }
func DBName(it *Object) string   { return it.String("db_name") }
