package sorting

import (
	"cmp"
	"maps"
	"slices"
)

// Player is one entry on a scoreboard.
type Player struct {
	Name  string
	Score int
}

// Leaderboard returns the players sorted by Score, highest first; players
// with the same score are sorted by Name, A to Z. It does not change
// players.
func Leaderboard(players []Player) []Player {
	out := slices.Clone(players)
	slices.SortFunc(out, func(a, b Player) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score), // b first: descending
			cmp.Compare(a.Name, b.Name),
		)
	})
	return out
}

// Rank returns the 1-based position of the player called name on the
// Leaderboard of players, or 0 if there is no such player.
func Rank(players []Player, name string) int {
	i := slices.IndexFunc(Leaderboard(players), func(p Player) bool { return p.Name == name })
	return i + 1 // IndexFunc returns -1 when not found
}

// ByLength returns the words sorted by length, shortest first. Words of
// the same length keep the order they had in words. It does not change
// words.
func ByLength(words []string) []string {
	out := slices.Clone(words)
	slices.SortStableFunc(out, func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	})
	return out
}

// SortedKeys returns the keys of m, sorted A to Z.
func SortedKeys(m map[string]int) []string {
	return slices.Sorted(maps.Keys(m))
}
