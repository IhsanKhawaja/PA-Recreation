// Package econ is the flow-based economy (see CLAUDE.md "Economy rules").
//
// Nothing is paid upfront. Every tick each build in progress asks for a share
// of its cost, and each player's metal and energy decide how much of that
// request is granted:
//
//	available = Stored + Income·dt
//	needed    = Demand·dt            (sum of all full-speed requests)
//	eff       = 1                    if available ≥ needed
//	          = available / needed   otherwise
//
// Storage drains before any throttling, and every build is slowed by the same
// per-resource factor.
//
// Two resources, one factor per build: a build progresses at the minimum
// efficiency of the resources it actually requests, and it consumes BOTH
// resources at that reduced rate. A metal-starved build therefore leaves its
// energy unused (it stays in storage) instead of burning energy for no
// progress. A build that requests only one resource is only slowed by that
// resource. So all builds requesting the same resources are slowed equally.
//
// The package is pure: no World and no unit types. The sim passes requests
// in a fixed order (sorted by entity ID) so float sums are deterministic.
package econ

import (
	"math"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
)

// Account is one player's state for one resource. Rates are per second.
type Account struct {
	Stored   float64
	Capacity float64
	Income   float64 // production per second, set by the caller each tick
	Demand   float64 // full-speed request per second, set by Step

	// Over is how much of Stored may sit above Capacity (MN-2: a large
	// starting stockpile). It only ever shrinks: the surplus can be spent but
	// not refilled. After every Step it is max(0, Stored-Capacity), so it is
	// 0 in every game that starts within its capacity.
	Over float64
}

// Request is what one build in progress asks for at full speed, per second.
type Request struct {
	Metal    float64
	Energy   float64
	Progress float64 // fraction of the build completed per second at full speed
}

// RequestFor returns the full-speed request of a builder with buildRate
// (metal per second, like PA) working on an item that costs cost.
// The build takes Metal/buildRate seconds, and each resource is spent
// evenly over that time: rate = cost × buildRate / Metal. An item with no
// metal cost falls back to Energy/buildRate.
//
// A free item (zero cost) has Progress = +Inf, meaning it completes on the
// first tick; callers clamp progress to 1. No build rate requests nothing.
func RequestFor(cost protocol.Cost, buildRate float64) Request {
	if buildRate <= 0 {
		return Request{}
	}
	total := cost.Metal
	if total <= 0 {
		total = cost.Energy
	}
	if total <= 0 {
		return Request{Progress: math.Inf(1)}
	}
	k := buildRate / total
	return Request{Metal: float64(cost.Metal * k), Energy: float64(cost.Energy * k), Progress: k}
}

// Result reports one player's efficiencies for the tick.
type Result struct {
	MetalEff  float64
	EnergyEff float64
}

// Step advances one player's economy by dt seconds. It sets each account's
// Demand, grants every request a factor in [0, 1] (written to factors, which
// is reused if large enough and returned), deducts what the granted requests
// consume, adds income, and clamps storage to [0, Capacity] (excess income is
// wasted; see Account.Over for a stockpile above Capacity). A build's progress this tick is req.Progress × factor × dt.
func Step(metal, energy *Account, reqs []Request, dt float64, factors []float64) (Result, []float64) {
	metal.Demand, energy.Demand = 0, 0
	for _, r := range reqs {
		metal.Demand += r.Metal
		energy.Demand += r.Energy
	}
	res := Result{
		MetalEff:  efficiency(metal, dt),
		EnergyEff: efficiency(energy, dt),
	}

	factors = factors[:0]
	var usedM, usedE float64
	for _, r := range reqs {
		f := 1.0
		if r.Metal > 0 {
			f = min(f, res.MetalEff)
		}
		if r.Energy > 0 {
			f = min(f, res.EnergyEff)
		}
		factors = append(factors, f)
		usedM += float64(r.Metal * f)
		usedE += float64(r.Energy * f)
	}
	settle(metal, usedM, dt)
	settle(energy, usedE, dt)
	return res, factors
}

func efficiency(a *Account, dt float64) float64 {
	need := float64(a.Demand * dt)
	if need <= 0 {
		return 1
	}
	return min(1, (a.Stored+float64(a.Income*dt))/need)
}

// settle applies income and consumption (both per second) to storage.
func settle(a *Account, used, dt float64) {
	limit := max(a.Capacity, min(a.Stored, a.Capacity+a.Over)) // Capacity unless a stockpile sits above it
	a.Stored = min(max(a.Stored+float64((a.Income-used)*dt), 0), limit)
	a.Over = max(0, a.Stored-a.Capacity)
}
