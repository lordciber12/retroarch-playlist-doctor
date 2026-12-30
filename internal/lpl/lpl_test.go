package lpl

import (
	"errors"
	"strings"
	"testing"
)

const sample = `{
  "version": "1.5",
  "default_core_path": "",
  "default_core_name": "",
  "label_display_mode": 0,
  "right_thumbnail_mode": 0,
  "left_thumbnail_mode": 0,
  "sort_mode": 0,
  "future_field": {
    "a": [
      1,
      2,
      {
        "b": null
      }
    ],
    "z": 1.50
  },
  "items": [
    {
      "path": "/roms/Fish & Chips <Deluxe>.zip#game.rom",
      "label": "Fish & Chips",
      "core_path": "DETECT",
      "core_name": "DETECT",
      "crc32": "00000000|crc",
      "db_name": "Demo.lpl",
      "extra": [
        true,
        false
      ]
    }
  ]
}
`

func TestRoundTripIsByteIdentical(t *testing.T) {
	p, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Items) != 1 || Label(p.Items[0]) != "Fish & Chips" {
		t.Fatalf("unexpected items: %+v", p.Items)
	}
	out, err := p.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != sample {
		t.Fatalf("round trip differs:\n%s", out)
	}
}

func TestUnknownFieldsAndOrderSurviveEdit(t *testing.T) {
	p, _ := Parse([]byte(sample))
	p.Items[0].SetString("path", "/new/path.rom")
	out, _ := p.Marshal()
	s := string(out)
	for _, want := range []string{"\"z\": 1.50", "\"b\": null", "\"extra\": [", `"path": "/new/path.rom"`} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if strings.Index(s, `"path"`) > strings.Index(s, `"label"`) {
		t.Error("key order changed")
	}
	if _, err := Parse(out); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyAndNewPlaylist(t *testing.T) {
	p := New()
	out, err := p.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	q, err := Parse(out)
	if err != nil || len(q.Items) != 0 {
		t.Fatalf("%v %v", q, err)
	}
}

func TestLegacyAndBroken(t *testing.T) {
	if _, err := Parse([]byte("/path/game.rom\nName\nDETECT\n")); !errors.Is(err, ErrLegacy) {
		t.Errorf("want ErrLegacy, got %v", err)
	}
	for _, bad := range []string{"", "{", `{"items": 5}`, `{"items": [1]}`, `{"a":1} x`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestBOMAccepted(t *testing.T) {
	if _, err := Parse([]byte("\xef\xbb\xbf" + sample)); err != nil {
		t.Fatal(err)
	}
}
