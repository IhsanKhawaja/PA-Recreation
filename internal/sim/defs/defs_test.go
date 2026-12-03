package defs

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

func TestTableValid(t *testing.T) {
	if err := Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestGet(t *testing.T) {
	c := Get(Commander)
	if c == nil || c.ID != Commander || c.Layer != protocol.LayerLand {
		t.Fatalf("Get(commander) = %+v", c)
	}
	if Get("no_such_unit") != nil {
		t.Fatal("unknown ID should return nil")
	}
	if Get(Commander) != Get(Commander) {
		t.Fatal("Get should return a stable pointer into the table")
	}
}

func TestCatalogMatchesTable(t *testing.T) {
	cat := Catalog()
	if len(cat) != len(All) {
		t.Fatalf("catalog has %d entries, table %d", len(cat), len(All))
	}
	for i, info := range cat {
		d := All[i]
		if info.ID != d.ID || info.Chassis != d.Chassis || info.Radius != d.Radius || info.Layer != d.Layer {
			t.Fatalf("catalog entry %d mismatch: %+v vs %+v", i, info, d)
		}
	}
}
