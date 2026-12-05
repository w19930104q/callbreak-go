package callbreak

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

func codexReczzTestGameWithTokens() *CallBreak {
	game := &CallBreak{workPermit: make(chan struct{}, 1)}
	for player := range game.Players {
		game.Players[player] = PlayerId{
			Name:  fmt.Sprintf("player-%d", player),
			Token: Token(fmt.Sprintf("token-%d", player)),
		}
	}
	game.TotalPlayers = NPlayers
	return game
}

func codexReczzAdvanceTestStage(t *testing.T, game *CallBreak) {
	t.Helper()

	select {
	case game.workPermit <- struct{}{}:
	default:
		t.Fatal("test attempted to advance while workPermit was already held")
	}
	defer func() { <-game.workPermit }()

	game.advanceStageLocked()
}

func codexReczzCallAllPlayersInTurnOrder(t *testing.T, game *CallBreak, call Score) {
	t.Helper()
	for range game.Players {
		next := game.Next()
		if next == NPlayers {
			t.Fatal("expected a player whose call is due")
		}
		token := game.Players[next].Token
		if err := game.Call(token, call); err != nil {
			t.Fatalf("player %d call failed: %v", next, err)
		}
	}
}

func TestCodexReczzRoundScoreRules(t *testing.T) {
	tests := []struct {
		name string
		call Score
		wins Score
		want float64
	}{
		{name: "missed call", call: 5, wins: 3, want: -5},
		{name: "made call", call: 5, wins: 5, want: 5},
		{name: "two extra tricks", call: 5, wins: 7, want: 5.2},
		{name: "all thirteen tricks", call: 1, wins: 13, want: 2.2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			round := Round{
				Calls:  [NPlayers]Score{tt.call},
				Scores: [NPlayers]Score{tt.wins},
			}
			if got := RoundScore(round, 0); got != tt.want {
				t.Fatalf("RoundScore() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCodexReczzFiveRoundsCompleteSettleOnceAndQueriesAvailable(t *testing.T) {
	game := codexReczzTestGameWithTokens()
	tokens := [NPlayers]Token{
		game.Players[0].Token,
		game.Players[1].Token,
		game.Players[2].Token,
		game.Players[3].Token,
	}

	codexReczzAdvanceTestStage(t, game) // Deal the first round.
	if game.Stage != DEALT {
		t.Fatalf("Stage after deal = %v, want DEALT", game.Stage)
	}
	codexReczzCallAllPlayersInTurnOrder(t, game, 1)
	codexReczzAdvanceTestStage(t, game) // Move calls into card play.
	if game.Stage != CALLED {
		t.Fatalf("Stage after calls = %v, want CALLED", game.Stage)
	}

	for roundIndex := 0; roundIndex < NRounds; roundIndex++ {
		for trickIndex := 0; trickIndex < NTricks; trickIndex++ {
			round := &game.Rounds[roundIndex]
			if round.TrickNumber != trickIndex {
				t.Fatalf("round %d TrickNumber = %d before trick %d",
					roundIndex, round.TrickNumber, trickIndex)
			}

			for play := 0; play < NPlayers; play++ {
				moves, err := GetValidMoves(game)
				if err != nil {
					t.Fatalf("round %d trick %d move %d: %v",
						roundIndex, trickIndex, play, err)
				}
				next := game.Next()
				if next == NPlayers {
					t.Fatalf("round %d trick %d expected next player", roundIndex, trickIndex)
				}
				if err := game.Break(tokens[next], moves[0]); err != nil {
					t.Fatalf("round %d trick %d player %d play failed: %v",
						roundIndex, trickIndex, next, err)
				}
			}

			codexReczzAdvanceTestStage(t, game) // Resolve the completed trick.
		}

		var tricksWon int
		for player := range game.Rounds[roundIndex].Scores {
			tricksWon += int(game.Rounds[roundIndex].Scores[player])
		}
		if tricksWon != NTricks {
			t.Fatalf("round %d resolved %d tricks, want %d", roundIndex, tricksWon, NTricks)
		}

		if roundIndex < NRounds-1 {
			if game.Stage != DEALT {
				t.Fatalf("after round %d Stage = %v, want DEALT", roundIndex, game.Stage)
			}
			if game.RoundNumber != roundIndex+1 {
				t.Fatalf("RoundNumber after round %d = %d, want %d",
					roundIndex, game.RoundNumber, roundIndex+1)
			}
			codexReczzCallAllPlayersInTurnOrder(t, game, 1)
			codexReczzAdvanceTestStage(t, game)
			if game.Stage != CALLED {
				t.Fatalf("round %d calls Stage = %v, want CALLED", roundIndex+1, game.Stage)
			}
		}
	}

	if game.Stage != DONE {
		t.Fatalf("final Stage = %v, want DONE", game.Stage)
	}
	if game.RoundNumber != NRounds {
		t.Fatalf("final RoundNumber = %d, want %d", game.RoundNumber, NRounds)
	}
	if !game.Completed {
		t.Fatal("Completed = false after five rounds")
	}

	wantTotals := CalculateTotalScores(game.Rounds)
	if !reflect.DeepEqual(game.TotalScores, wantTotals) {
		t.Fatalf("TotalScores = %v, want %v", game.TotalScores, wantTotals)
	}

	// Re-running settlement assigns the same result instead of accumulating.
	before := game.TotalScores
	game.settleFinalScoresLocked()
	if !reflect.DeepEqual(game.TotalScores, before) {
		t.Fatalf("repeated settlement changed totals: %v -> %v", before, game.TotalScores)
	}

	// The polling step must remain a no-op in the terminal state.
	codexReczzAdvanceTestStage(t, game)
	if game.Stage != DONE || game.RoundNumber != NRounds || !game.Completed {
		t.Fatalf("terminal advance changed state: stage=%v round=%d completed=%v",
			game.Stage, game.RoundNumber, game.Completed)
	}

	for player, token := range tokens {
		for attempt := 0; attempt < 3; attempt++ {
			query, err := game.Query(token)
			if err != nil {
				t.Fatalf("player %d query after completion attempt %d: %v", player, attempt, err)
			}
			if query.Stage != DONE || !query.Completed {
				t.Fatalf("player %d query state = stage %v completed %v",
					player, query.Stage, query.Completed)
			}
			if !reflect.DeepEqual(query.TotalScores, game.TotalScores) {
				t.Fatalf("player %d query totals = %v, want %v",
					player, query.TotalScores, game.TotalScores)
			}
			if query.Players[player].Token != token {
				t.Fatalf("player %d did not receive its own token", player)
			}
			for other := range query.Players {
				if other != player && query.Players[other].Token != "" {
					t.Fatalf("player %d received token for player %d", player, other)
				}
			}
		}
	}

	if _, err := game.Query(Token("not-a-real-token")); err == nil {
		t.Fatal("Query with an unknown token succeeded")
	}
}

func TestCodexReczzUpdateStageReleasesPermitAfterDone(t *testing.T) {
	game := &CallBreak{
		workPermit:    make(chan struct{}, 1),
		stageInterval: 5 * time.Millisecond,
	}
	go game.updateStage()

	game.workPermit <- struct{}{}
	game.Stage = DONE
	<-game.workPermit

	// Let the fast polling loop observe DONE and exit its loop.
	time.Sleep(50 * time.Millisecond)

	queryDone := make(chan error, 1)
	go func() {
		_, err := game.Query(Token("missing-token"))
		queryDone <- err
	}()

	select {
	case err := <-queryDone:
		if err == nil {
			t.Fatal("expected unknown token error, but query acquired the lock")
		}
	case <-time.After(time.Second):
		t.Fatal("Query blocked after DONE; updateStage leaked workPermit")
	}
}
