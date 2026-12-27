package econ

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

const eps = 1e-9

func near(a, b float64) bool { return math.Abs(a-b) <= eps }

func TestStep(t *testing.T) {
	type acct struct{ stored, capacity, income float64 }
	cases := []struct {
		name           string
		metal, energy  acct
		reqs           []Request
		wantMetalEff   float64
		wantEnergyEff  float64
		wantFactors    []float64
		wantMetalStore float64
		wantEnStore    float64
		wantMetalDem   float64
		wantEnDem      float64
	}{
		{
			name:  "no demand: surplus goes to storage",
			metal: acct{0, 100, 10}, energy: acct{0, 1000, 50},
			wantMetalEff: 1, wantEnergyEff: 1,
			wantMetalStore: 10, wantEnStore: 50,
		},
		{
			name:  "demand below income",
			metal: acct{0, 100, 10}, energy: acct{0, 1000, 50},
			reqs:         []Request{{Metal: 4, Energy: 20, Progress: 0.1}},
			wantMetalEff: 1, wantEnergyEff: 1, wantFactors: []float64{1},
			wantMetalStore: 6, wantEnStore: 30,
			wantMetalDem: 4, wantEnDem: 20,
		},
		{
			name:  "demand above income, storage covers it",
			metal: acct{50, 100, 10}, energy: acct{500, 1000, 50},
			reqs:         []Request{{Metal: 30, Energy: 300, Progress: 0.1}},
			wantMetalEff: 1, wantEnergyEff: 1, wantFactors: []float64{1},
			wantMetalStore: 30, wantEnStore: 250,
			wantMetalDem: 30, wantEnDem: 300,
		},
		{
			name:  "storage empty: throttled to income/demand",
			metal: acct{0, 100, 10}, energy: acct{0, 1000, 400},
			reqs:         []Request{{Metal: 40, Energy: 100, Progress: 0.1}},
			wantMetalEff: 0.25, wantEnergyEff: 1, wantFactors: []float64{0.25},
			wantMetalStore: 0, wantEnStore: 400 - 25,
			wantMetalDem: 40, wantEnDem: 100,
		},
		{
			name:  "storage drains before throttling",
			metal: acct{10, 100, 10}, energy: acct{0, 1000, 400},
			reqs:         []Request{{Metal: 40, Energy: 0, Progress: 0.1}},
			wantMetalEff: 0.5, wantEnergyEff: 1, wantFactors: []float64{0.5},
			wantMetalStore: 0, wantEnStore: 400,
			wantMetalDem: 40,
		},
		{
			name:  "metal-limited: energy consumed at the metal rate",
			metal: acct{0, 100, 5}, energy: acct{0, 1000, 100},
			reqs:         []Request{{Metal: 10, Energy: 100, Progress: 0.1}},
			wantMetalEff: 0.5, wantEnergyEff: 1, wantFactors: []float64{0.5},
			wantMetalStore: 0, wantEnStore: 50,
			wantMetalDem: 10, wantEnDem: 100,
		},
		{
			name:  "energy-limited: metal consumed at the energy rate",
			metal: acct{0, 100, 20}, energy: acct{0, 1000, 25},
			reqs:         []Request{{Metal: 10, Energy: 100, Progress: 0.1}},
			wantMetalEff: 1, wantEnergyEff: 0.25, wantFactors: []float64{0.25},
			wantMetalStore: 20 - 2.5, wantEnStore: 0,
			wantMetalDem: 10, wantEnDem: 100,
		},
		{
			name:  "capacity clamp: excess is wasted",
			metal: acct{95, 100, 10}, energy: acct{990, 1000, 50},
			wantMetalEff: 1, wantEnergyEff: 1,
			wantMetalStore: 100, wantEnStore: 1000,
		},
		{
			name:  "two builds slowed equally",
			metal: acct{0, 100, 10}, energy: acct{0, 1000, 1000},
			reqs: []Request{
				{Metal: 20, Energy: 50, Progress: 0.1},
				{Metal: 20, Energy: 50, Progress: 0.05},
			},
			wantMetalEff: 0.25, wantEnergyEff: 1, wantFactors: []float64{0.25, 0.25},
			wantMetalStore: 0, wantEnStore: 1000 - 25,
			wantMetalDem: 40, wantEnDem: 100,
		},
		{
			name:  "metal-only build ignores an energy shortage",
			metal: acct{0, 100, 100}, energy: acct{0, 1000, 10},
			reqs: []Request{
				{Metal: 10, Energy: 0, Progress: 0.1},
				{Metal: 10, Energy: 40, Progress: 0.1},
			},
			wantMetalEff: 1, wantEnergyEff: 0.25, wantFactors: []float64{1, 0.25},
			wantMetalStore: 100 - 10 - 2.5, wantEnStore: 0,
			wantMetalDem: 20, wantEnDem: 40,
		},
		{
			name:  "free build is never throttled",
			metal: acct{0, 100, 0}, energy: acct{0, 1000, 0},
			reqs:         []Request{{Progress: 1}},
			wantMetalEff: 1, wantEnergyEff: 1, wantFactors: []float64{1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := Account{Stored: tc.metal.stored, Capacity: tc.metal.capacity, Income: tc.metal.income}
			e := Account{Stored: tc.energy.stored, Capacity: tc.energy.capacity, Income: tc.energy.income}
			res, factors := Step(&m, &e, tc.reqs, 1, nil)
			if !near(res.MetalEff, tc.wantMetalEff) || !near(res.EnergyEff, tc.wantEnergyEff) {
				t.Errorf("eff = (%v, %v), want (%v, %v)", res.MetalEff, res.EnergyEff, tc.wantMetalEff, tc.wantEnergyEff)
			}
			if len(factors) != len(tc.reqs) {
				t.Fatalf("got %d factors for %d requests", len(factors), len(tc.reqs))
			}
			for i := range factors {
				if !near(factors[i], tc.wantFactors[i]) {
					t.Errorf("factor[%d] = %v, want %v", i, factors[i], tc.wantFactors[i])
				}
			}
			if !near(m.Stored, tc.wantMetalStore) || !near(e.Stored, tc.wantEnStore) {
				t.Errorf("stored = (%v, %v), want (%v, %v)", m.Stored, e.Stored, tc.wantMetalStore, tc.wantEnStore)
			}
			if !near(m.Demand, tc.wantMetalDem) || !near(e.Demand, tc.wantEnDem) {
				t.Errorf("demand = (%v, %v), want (%v, %v)", m.Demand, e.Demand, tc.wantMetalDem, tc.wantEnDem)
			}
		})
	}
}

// With a sub-second dt, amounts scale by dt but efficiencies do not.
func TestStepScalesWithDT(t *testing.T) {
	m := Account{Stored: 0, Capacity: 100, Income: 10}
	e := Account{Stored: 0, Capacity: 1000, Income: 1000}
	res, f := Step(&m, &e, []Request{{Metal: 40, Energy: 40, Progress: 0.1}}, 0.05, nil)
	if !near(res.MetalEff, 0.25) || !near(f[0], 0.25) {
		t.Fatalf("eff = %v, factor = %v, want 0.25", res.MetalEff, f[0])
	}
	if !near(m.Stored, 0) || !near(e.Stored, (1000-10)*0.05) {
		t.Fatalf("stored = (%v, %v)", m.Stored, e.Stored)
	}
}

// Running dry over many ticks: storage drains first, then the build runs at
// exactly income/demand, and storage never goes negative.
func TestStorageDrainsThenThrottles(t *testing.T) {
	const dt = 0.05
	m := Account{Stored: 10, Capacity: 100, Income: 5}
	e := Account{Stored: 1000, Capacity: 1000, Income: 1000}
	reqs := []Request{{Metal: 10, Energy: 10, Progress: 0.01}}
	var f []float64
	full := 0
	for range 200 {
		_, f = Step(&m, &e, reqs, dt, f)
		if m.Stored < 0 {
			t.Fatalf("metal stored went negative: %v", m.Stored)
		}
		if f[0] == 1 {
			full++
		}
	}
	// 10 stored drains at a net 5/s, so about 2 s = 40 ticks at full speed.
	if full < 39 || full > 40 {
		t.Fatalf("ran at full speed for %d ticks, want ~40", full)
	}
	if !near(f[0], 0.5) || !near(m.Stored, 0) {
		t.Fatalf("after draining: factor %v stored %v, want 0.5 and 0", f[0], m.Stored)
	}
}

func TestRequestFor(t *testing.T) {
	r := RequestFor(protocol.Cost{Metal: 100, Energy: 400}, 10)
	// Build rate is metal per second (PA): 10/100 = 0.1 of the build per
	// second, and energy flows at the same pace (400 × 0.1).
	if !near(r.Progress, 0.1) || !near(r.Metal, 10) || !near(r.Energy, 40) {
		t.Fatalf("RequestFor = %+v", r)
	}
	if r := RequestFor(protocol.Cost{Metal: 100}, 0); r != (Request{}) {
		t.Fatalf("no build rate should request nothing, got %+v", r)
	}
	if r := RequestFor(protocol.Cost{}, 10); r.Metal != 0 || r.Energy != 0 || !math.IsInf(r.Progress, 1) {
		t.Fatalf("free item should be instant, got %+v", r)
	}
}

// A stockpile above Capacity (Account.Over) can be spent, is not refilled, and
// is gone once Stored is back within Capacity.
func TestStepStockpileAboveCapacity(t *testing.T) {
	m := Account{Stored: 300, Capacity: 100, Income: 10, Over: 200}
	e := Account{Stored: 1000, Capacity: 1000}
	Step(&m, &e, nil, 1, nil)
	if m.Stored != 300 || m.Over != 200 {
		t.Fatalf("idle: %v stored, %v over, want 300 and 200", m.Stored, m.Over)
	}
	req := []Request{{Metal: 60, Progress: 0.1}}
	res, _ := Step(&m, &e, req, 1, nil)
	if m.Stored != 250 || m.Over != 150 || res.MetalEff != 1 {
		t.Fatalf("spending: %v stored, %v over, efficiency %v, want 250, 150 and 1", m.Stored, m.Over, res.MetalEff)
	}
	Step(&m, &e, nil, 1, nil)
	if m.Stored != 250 {
		t.Fatalf("idle again: %v stored, want 250 (no refill)", m.Stored)
	}
	for range 4 {
		Step(&m, &e, req, 1, nil)
	}
	if m.Stored != 50 || m.Over != 0 {
		t.Fatalf("spent below capacity: %v stored, %v over, want 50 and 0", m.Stored, m.Over)
	}
	for range 20 {
		Step(&m, &e, nil, 1, nil)
	}
	if m.Stored != 100 {
		t.Errorf("refilled to %v, want the capacity 100", m.Stored)
	}
}
