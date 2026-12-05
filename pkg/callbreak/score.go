package callbreak

// RoundScore returns the settled score for one player in one round.
// Winning fewer tricks than the call loses the call. Winning the call
// earns the call, and each extra trick earns one tenth of a point.
func RoundScore(round Round, player int) float64 {
	called := float64(round.Calls[player])
	won := float64(round.Scores[player])

	if won < called {
		return -called
	}
	return called + (won-called)/10
}

// CalculateTotalScores sums the settled scores of all five rounds.
// Future and partially played rounds contain zero calls/scores and do
// not affect a total calculated while the game is in progress.
func CalculateTotalScores(rounds [NRounds]Round) [NPlayers]float64 {
	var totals [NPlayers]float64
	for roundIndex := 0; roundIndex < NRounds; roundIndex++ {
		for player := 0; player < NPlayers; player++ {
			totals[player] += RoundScore(rounds[roundIndex], player)
		}
	}
	return totals
}

// settleFinalScoresLocked records the one-time final total. The caller must
// hold workPermit. Assigning the result keeps settlement idempotent if the
// same completed state is inspected more than once.
func (game *CallBreak) settleFinalScoresLocked() {
	game.TotalScores = CalculateTotalScores(game.Rounds)
	game.Completed = true
}
