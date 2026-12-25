package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_tap46_snow_test.go — tap46 (#8149): a generic {2} beside two snow
// lands and two plain lands, with a held {S}{S} instant. The climb leaves
// out one planned land at a time. Leaving out one snow land keeps one snow
// source, which still cannot pay {S}{S}, so the plan scored the same as the
// one that tapped both snow lands and the climb stopped there. The
// held-cards tie-break counted coloured pips only, not {S} (CR 107.4h), so
// both snow lands paid the {2} and the held card was refused.

const (
	testTap46SnowIsland = "test-tap46-snow-covered-island"
	testTap46SnowForest = "test-tap46-snow-covered-forest"
	testTap46Island     = "test-tap46-island"
	testTap46Forest     = "test-tap46-forest"
)

func tap46Table(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap46SnowIsland:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap46SnowForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap46Island:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testTap46Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	return g, g.Seats[0]
}

// The #8149 board: Snow-Covered Island, Snow-Covered Forest, Island and
// Forest, all untapped. It returns the snow lands and the plain ones.
func tap46Board(g *Game, p *Player) (snow, plain []uuid.UUID) {
	snow = []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Snow-Covered Island", "Basic Snow Land — Island", testTap46SnowIsland),
		pushBattlefieldForTest(g, p.ID, "Snow-Covered Forest", "Basic Snow Land — Forest", testTap46SnowForest),
	}
	plain = []uuid.UUID{
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testTap46Island),
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testTap46Forest),
	}
	return snow, plain
}

// #8149: a {2} artifact cast with a {S}{S} instant held. Only the Island
// and the Forest may pay the {2}: the snow lands stay untapped, so the held
// card stays payable.
func TestAutoTapSnowHeldKeepsBothSnowLands(t *testing.T) {
	g, p := tap46Table(t)
	snow, plain := tap46Board(g, p)
	pushHandSpell(p, "Test Tap46 Snow Instant", "Instant", "{S}{S}")
	if err := castAutoTapped(g, p, "{2}"); err != nil {
		t.Fatalf("auto-tapped {2}: %v", err)
	}
	tapped := tappedNames(g, p.ID)
	for _, id := range snow {
		if tapped[id] {
			t.Errorf("%s tapped for {2}; the Island and the Forest pay it and keep both snow lands for the held {S}{S}", g.sourceNameLocked(id))
		}
	}
	for _, id := range plain {
		if !tapped[id] {
			t.Errorf("%s untapped; the {2} should be paid by the Island and the Forest", g.sourceNameLocked(id))
		}
	}
}
