## API 
### Response Values
All response are json strings of the format
```json
{
"status" : "success/failure"
"data" : "<json string representing game data on success>/<error message on failure>"
}
```

Name        |  Description
------------|-----------------------------------------------------
status      | `success` on success and `failure` on failure
data        | When applicable, return data that was requested.

### Request Endpoints

Name                     | Description
-------------------------|--------------------------------------
new     | Restart a game. In doing so, your last game will no longer exist. TODO: choose mode: single/multi/debug
query   | Query the current game
call    | Make your call for the round.
break   | Play a card from your hand onto the table. The card is the json from of `deck.Card`
register| Register a player to the game. On success, response `data` has authentication token

### Game Data
```json
{
    "players" : [
        {
            "name": "player0",
            "token": "token required to make all call/break in the game"
        },
        {
            "name": "player1",
            "token": "token is empty unless authorized or in debug mode<not implemented>"
        },
        {
            "name": "player2",
            "token": ""
        },
        {
            "name": "player3",
            "token": ""
        }
    ],
    "rounds" : [
    // round 1
    {
        "calls": ["0", "0", "0", "0"], // calls for the round indexed by players
        "scores": ["0", "0", "0", "0"], // score of each player in that round
        "hands": [
            [
                {"suit" : "0", "rank" : "0", "playable": true},
                ... all 13 cards in the hand, blurred out if not authorized...
            ],
            [],
            [],
            []
        ],
        "tricks" : [
        ]

    },
    // round 2, 3, 4, 5
    "roundnumber": 1, // zero-based current round; it is 5 after round 5 finishes
    "stage": 3,       // 0=not full, 1=dealt/calling, 2=called/playing, 3=done
    "completed": true,
    "totalscores": [3.7, 3.4, 4.7, 5.1] // settled five-round totals by player
}
```

When the fifth round is settled, the server writes `totalscores` once and sets
`stage` to `3` and `completed` to `true`. Subsequent `/query` requests return
that completed state immediately; they do not restart settlement or block on
the game lock. While rounds are still in progress, `roundnumber` is the
zero-based active round and query/call/play behavior remains unchanged.



