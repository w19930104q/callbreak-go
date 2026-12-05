package renderer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	cb "github.com/prasantadh/callbreak-go/pkg/callbreak"
	"github.com/prasantadh/callbreak-go/pkg/deck"
)

func codexReczzCompletedGame() cb.CallBreak {
	game := cb.CallBreak{
		Stage:       cb.DONE,
		RoundNumber: cb.NRounds,
		Completed:   true,
		TotalScores: [cb.NPlayers]float64{},
	}

	for roundIndex := 0; roundIndex < cb.NRounds; roundIndex++ {
		for player := 0; player < cb.NPlayers; player++ {
			game.Rounds[roundIndex].Calls[player] = cb.Score(1 + (roundIndex+player)%8)
			game.Rounds[roundIndex].Scores[player] = cb.Score((roundIndex*2 + player) % cb.NTricks)
		}
	}

	finalRound := &game.Rounds[cb.NRounds-1]
	finalRound.TrickNumber = cb.NTricks
	finalTrick := &finalRound.Tricks[cb.NTricks-1]
	finalTrick.Lead = 0
	finalTrick.Cards[0] = deck.Card{Suit: deck.Hukum, Rank: deck.Ekka}
	finalTrick.Cards[1] = deck.Card{Suit: deck.Chidi, Rank: deck.Bassa}
	finalTrick.Cards[2] = deck.Card{Suit: deck.Itta, Rank: deck.Dahar}
	finalTrick.Cards[3] = deck.Card{Suit: deck.Paan, Rank: deck.Nahar}

	game.TotalScores = cb.CalculateTotalScores(game.Rounds)
	return game
}

func TestCodexReczzFinalStateRenderingDoesNotIndexPastArrays(t *testing.T) {
	oldBottom, oldLeft, oldTop, oldRight := bottom, left, top, right
	t.Cleanup(func() {
		bottom, left, top, right = oldBottom, oldLeft, oldTop, oldRight
	})
	// Match Render(..., me=3): bottom is the human, then clockwise seats.
	bottom, left, top, right = 3, 0, 1, 2

	r := &Basic{}
	game := codexReczzCompletedGame()

	if got := activeRoundIndex(game); got != cb.NRounds-1 {
		t.Fatalf("activeRoundIndex(DONE) = %d, want %d", got, cb.NRounds-1)
	}
	if got := activeTrickIndex(&game.Rounds[cb.NRounds-1]); got != cb.NTricks-1 {
		t.Fatalf("activeTrickIndex(completed round) = %d, want %d", got, cb.NTricks-1)
	}

	scoreboard := r.renderScoreboard(game)
	if !strings.Contains(scoreboard, "Total:") {
		t.Fatal("final scoreboard did not contain Total")
	}
	for _, total := range game.TotalScores {
		want := fmt.Sprintf("% 2.1f", total)
		if !strings.Contains(scoreboard, want) {
			t.Fatalf("scoreboard missing settled total %s in:\n%s", want, scoreboard)
		}
	}

	table := r.renderTable(game)
	for _, suit := range []deck.Suit{deck.Hukum, deck.Chidi, deck.Itta, deck.Paan} {
		if !strings.Contains(table, suit.String()) {
			t.Fatalf("final table missing suit %s in:\n%s", suit.String(), table)
		}
	}

	// A terminal payload from an older/producer path may omit the new
	// settlement fields. Rendering must still derive the five-round total.
	legacy := game
	legacy.Completed = false
	legacy.TotalScores = [cb.NPlayers]float64{}
	legacyScoreboard := r.renderScoreboard(legacy)
	for _, total := range cb.CalculateTotalScores(legacy.Rounds) {
		want := fmt.Sprintf("% 2.1f", total)
		if !strings.Contains(legacyScoreboard, want) {
			t.Fatalf("legacy final scoreboard missing calculated total %s", want)
		}
	}
}

func TestCodexReczzCompletedGameJSONIncludesExplicitCompletion(t *testing.T) {
	game := codexReczzCompletedGame()
	payload, err := json.Marshal(game)
	if err != nil {
		t.Fatalf("marshal completed game: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal completed game: %v", err)
	}
	if decoded["stage"].(float64) != float64(cb.DONE) {
		t.Fatalf("stage = %v, want DONE(%d)", decoded["stage"], cb.DONE)
	}
	if decoded["completed"] != true {
		t.Fatalf("completed = %v, want true", decoded["completed"])
	}
	totals, ok := decoded["totalscores"].([]any)
	if !ok || len(totals) != cb.NPlayers {
		t.Fatalf("totalscores = %#v, want %d values", decoded["totalscores"], cb.NPlayers)
	}
}
