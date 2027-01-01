package galaxy

import "slices"

// What a war can bring: technologies, which take a place each, and the loadouts a
// war begins with. What they do to the unit table is warmatch's (battle.go there).

// Tech is something the player has for the rest of the war, until it is given up for
// something else.
type Tech struct {
	ID, Name string
	Text     string   // what it does, in a few words
	Opens    bool     // it opens things to build, and doesn't only make them better
	Over     string   // the smaller one that is part of it: having both would waste a place
	Needs    []string // one of these has to be there, or it would do nothing
	Most     int      // how many of it there can be, 0 = one
	Rarity   int      // how often it turns up against the others
}

// The ones that the rest of the package, or warmatch, knows by name.
const (
	Bank = "bank" // a place more. It takes none
	Ally = "ally"

	startPlaces = 4
	MostPlaces  = 10
)

var (
	basic    = []string{"bots", "vehicles", "aircraft", "ships"}
	complete = []string{"bots2", "vehicles2", "aircraft2", "ships2"}
)

// Techs are all of them.
var Techs = slices.Concat([]Tech{
	{ID: "bots", Name: "Bots", Text: "Bot factories", Opens: true, Rarity: 8},
	{ID: "vehicles", Name: "Vehicles", Text: "Vehicle factories", Opens: true, Rarity: 8},
	{ID: "aircraft", Name: "Aircraft", Text: "Air factories", Opens: true, Rarity: 8},
	{ID: "ships", Name: "Ships", Text: "Shipyards", Opens: true, Rarity: 5},
	{ID: "bots2", Name: "All bots", Text: "Basic and advanced bots", Opens: true, Over: "bots", Rarity: 4},
	{ID: "vehicles2", Name: "All vehicles", Text: "Basic and advanced vehicles", Opens: true, Over: "vehicles", Rarity: 4},
	{ID: "aircraft2", Name: "All aircraft", Text: "Basic and advanced aircraft", Opens: true, Over: "aircraft", Rarity: 4},
	{ID: "ships2", Name: "All ships", Text: "Basic and advanced ships", Opens: true, Over: "ships", Rarity: 3},
	{ID: "orbit", Name: "Orbit", Text: "Launchers and everything in orbit", Opens: true, Rarity: 5},
	{ID: "guns", Name: "Heavy guns", Text: "Artillery, lobbers and siege cannons", Opens: true, Rarity: 5},
	{ID: "towers", Name: "Fortress", Text: "Advanced towers, flak and jammers", Opens: true, Needs: complete, Rarity: 4},
	{ID: "silos", Name: "Missiles", Text: "Nuclear missiles", Opens: true, Needs: complete, Rarity: 4},
	{ID: "titans", Name: "Titans", Text: "Titans", Opens: true, Needs: append([]string{"orbit"}, complete...), Rarity: 4},
}, better("bots", "Bot", "bots"), better("vehicles", "Vehicle", "vehicles"), better("aircraft", "Aircraft", "aircraft"), better("ships", "Ship", "ships"), []Tech{
	{ID: "satellites", Name: "Strong satellites", Text: "50% more health, 30% more damage", Needs: []string{"orbit"}, Rarity: 3},
	{ID: "drills", Name: "Deep drills", Text: "Extractors make 50% more metal", Rarity: 5},
	{ID: "plants", Name: "Hot cores", Text: "Energy plants make 50% more", Rarity: 4},
	{ID: "stores", Name: "Full stores", Text: "10,000 metal at the start", Rarity: 4},
	{ID: "hands", Name: "Quick hands", Text: "Builders work 50% faster", Rarity: 5},
	{ID: "crash", Name: "Crash program", Text: "Factories work 40% faster", Rarity: 5},
	{ID: "barrels", Name: "Long barrels", Text: "Towers reach 25% farther", Rarity: 4},
	{ID: "walls", Name: "Thick walls", Text: "Towers have twice the health", Rarity: 4},
	{ID: "masonry", Name: "Cheap towers", Text: "Towers cost half", Rarity: 4},
	{ID: "thrift", Name: "Cheap economy", Text: "Extractors and energy plants cost half", Rarity: 4},
	{ID: "foundry", Name: "Cheap guns", Text: "Heavy guns cost a quarter", Needs: []string{"guns"}, Rarity: 5},
	{ID: "shells", Name: "Heavy shells", Text: "30% more damage for heavy guns", Needs: []string{"guns"}, Rarity: 4},
	{ID: "hull", Name: "Commander hull", Text: "Your commander has twice the health", Rarity: 3},
	{ID: "cannon", Name: "Commander arms", Text: "Your commander does 60% more damage", Rarity: 3},
	{ID: "stride", Name: "Commander stride", Text: "Your commander walks twice as fast", Rarity: 2},
	{ID: "vanguard", Name: "Vanguard", Text: "A builder and eight units at the start", Rarity: 4},
	{ID: "yards", Name: "Titan yards", Text: "Titans cost 40% less", Needs: []string{"titans"}, Rarity: 5},
	{ID: "warheads", Name: "Cheap warheads", Text: "Missiles cost half", Needs: []string{"silos"}, Rarity: 5},
	{ID: Ally, Name: "Second commander", Text: "An ally fights beside you", Most: 2, Rarity: 2},
	{ID: Bank, Name: "Data bank", Text: "One more place for technology", Most: MostPlaces - startPlaces, Rarity: 5},
})

// better are what makes one kind of units better.
func better(id, one, many string) []Tech {
	needs := []string{id, id + "2"}
	return []Tech{
		{ID: id + "-armor", Name: one + " armor", Text: "50% more health for " + many, Needs: needs, Rarity: 4},
		{ID: id + "-arms", Name: one + " weapons", Text: "30% more damage for " + many, Needs: needs, Rarity: 4},
		{ID: id + "-engines", Name: one + " engines", Text: "30% faster " + many, Needs: needs, Rarity: 3},
		{ID: id + "-cheap", Name: "Cheap " + many, Text: "25% off " + many, Needs: needs, Rarity: 4},
	}
}

// TechOf is the technology of that ID.
func TechOf(id string) (Tech, bool) {
	i := slices.IndexFunc(Techs, func(t Tech) bool { return t.ID == id })
	if i < 0 {
		return Tech{}, false
	}
	return Techs[i], true
}

// Loadout is what a war begins with. The technologies in it take no places.
type Loadout struct {
	ID, Name string
	Text     string
	Techs    []string
	Places   int
	Bare     bool // no towers at all
}

// Loadouts are all of them. The first is there from the start, each of the others
// comes with the fall of a leader, for the wars after.
var Loadouts = []Loadout{
	{ID: "armor", Name: "Armor", Text: "Vehicles", Techs: []string{"vehicles"}, Places: startPlaces},
	{ID: "infantry", Name: "Infantry", Text: "Bots", Techs: []string{"bots"}, Places: startPlaces},
	{ID: "wing", Name: "Air wing", Text: "Aircraft, and stronger ones", Techs: []string{"aircraft", "aircraft-armor"}, Places: startPlaces},
	{ID: "assault", Name: "Assault", Text: "Bots, vehicles and aircraft, no towers", Techs: []string{"bots", "vehicles", "aircraft"}, Places: startPlaces, Bare: true},
	{ID: "siege", Name: "Siege", Text: "Bots, and heavy guns for a quarter", Techs: []string{"bots", "guns", "foundry"}, Places: startPlaces},
	{ID: "orbital", Name: "Orbital", Text: "Bots, and everything in orbit", Techs: []string{"bots", "orbit"}, Places: startPlaces},
	{ID: "general", Name: "General", Text: "Vehicles, two allies, two places fewer", Techs: []string{"vehicles", Ally, Ally}, Places: startPlaces - 2},
	{ID: "champion", Name: "Champion", Text: "Bots, a mighty commander, one place", Techs: []string{"bots", "hull", "cannon", "stride", "hands"}, Places: 1},
}

// LoadoutOf is the loadout of that ID.
func LoadoutOf(id string) (Loadout, bool) {
	i := slices.IndexFunc(Loadouts, func(l Loadout) bool { return l.ID == id })
	if i < 0 {
		return Loadout{}, false
	}
	return Loadouts[i], true
}
