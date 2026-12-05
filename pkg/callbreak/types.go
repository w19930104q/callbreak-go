package callbreak

import (
	"github.com/prasantadh/callbreak-go/pkg/deck"
	"time"
)

const (
	NCards   = 52
	NPlayers = 4
	NRounds  = 5
	NTricks  = NCards / NPlayers

	AssistMinTimeout = 50 * time.Millisecond
	AssistMaxTimeout = 30 * time.Second
)

// CallBreak implements the callbreak game
type CallBreak struct {
	// TODO: think about have a token that provides access to all data in game
	Players       [NPlayers]PlayerId `json:"players"`
	Rounds        [NRounds]Round     `json:"rounds"`
	Stage         Stage              `json:"stage"`
	TotalPlayers  int                `json:"totalplayers"`
	RoundNumber   int                `json:"roundnumber"`
	TotalScores   [NPlayers]float64  `json:"totalscores"`
	Completed     bool               `json:"completed"`
	workPermit    chan struct{}
	stageInterval time.Duration
	debug         bool
}

type PlayerId struct {
	Name  string `json:"name"`
	Token `json:"token"`
}

type Token string

type Strategy interface {
	Call(*CallBreak) (Score, error)
	Break(*CallBreak) (deck.Card, error)
}

type Round struct {
	Calls       [NPlayers]Score
	Scores      [NPlayers]Score
	Hands       [NPlayers]Hand
	Tricks      [NTricks]Trick
	TrickNumber int // current Trick number
}

type Score int

type Hand [NTricks]deck.Card

type Trick struct {
	Cards [NPlayers]deck.Card
	Lead  int // the card position that is 1st in this trick
	Size  int // number of cards played so far in this trick
}

// track the current state of the game
type Stage int

const (
	NOTFULL Stage = iota
	DEALT
	CALLED
	DONE
)
