# stuff might do later but likely not for v0/v1

## later

- sudden death skull animation
- bot ladder with ratings, personalities, boss dragon with phases
- bots have two dials: how well they solve and how mean they trap
- bot lines generated offline, hand-curated, never live LLM calls
- peasant bot: lowest rating on the roster, super polite, average solver, but picks the meanest traps. don't announce it, finding out is the joke
- ??? bot: hidden until you beat the others. rating shows as ???
  - solves optimally (worked out ahead of time for our answers list), only sees its own colors, human-ish solve times
  - traps are random picks, that's its weakness. you can't outsolve it, so you wait for an easy word and call bold
  - beating it has to take skill, not just luck: it always plays the same way (same opener, same follow-ups) and you see its full board after each round, so you can learn which traps slow it down
  - never calls its shot, that's the player's edge
  - tune by simulation: a strong player should beat it clearly more often than an average one
  - look: small round suit of knight armor with a shadow inside controlling it. black eye holes, no arms or legs, floats, bits of shadow leak out of the gaps. you can tell something's in there but never see it. ominous but kiddish
  - says "..." all match, one secret line if you beat it
  - shadow leaks out more when you call or when it's losing. beat it and the armor drops empty
  - card shows your closest score so losing still feels like progress. beating it gets its own share card
  - hints before you unlock it: faded slot in the roster with just the black eyes showing, other bots are scared of it
- call your shot: part of the game, not a room setting. you never have to call, but everyone can. after your first guess call "5 or less", "4 or less" or "3 or less"
  - win the round = 5. hit your call: 5 or less = +1, 4 or less = +2, 3 or less = +4. no call = 0
  - miss = +1 to whoever trapped you. that's the reason to call: you're betting their trap won't stop you
  - most points wins the match. numbers are guesses, test by hand in v0
  - calls are shown live, so everyone knows what you're going for. no slowdown or effects, the hype comes from the players
  - match only ends early if the trailing player can't catch up even with the best call
- game review (grade each guess)
- replays/ghosts: every run saves guess + colors + time, race your own best / friends / randoms
- challenge a friend link = they race your ghost
- async traps: send a friend a trap by link, they solve it whenever and send one back
- friends: recent players first, then friend codes
- opener modes as a room setting: off / random (same for both) / pick from 3
- progression: xp, medieval titles (peasant → squire → knight → lord → king), cosmetic unlocks only, nothing pay to win
- stream mode (chat joins the room)
- weekly leaderboard, unlockable emotes, seasonal themes (valentine's, halloween)
- cosmetics monetization (needs accounts)
- discord activity
- match history, achievements, suggestion box

## notes for when we write the specs

bots
- launch with ~3 that feel really different to fight (double letters, _ATCH type words, fast but easy traps), not 10 difficulty levels
- lines react to what just happened (fell for its trap, solved in 2, missed your call, it failed your word, you're afk). 2-3 per moment, not every round, no repeats in a match
- your record vs each bot
- end of a bot match: big "now trap a friend" button with the invite link
- friends can each design one (name, trap style, lines), then run a bot tournament
- toy ones: parrot (opens with the last word it trapped you with), coward (always calls 5), gambler (always calls 3), goldfish (forgets its colors)

simulated matches
- bots play thousands of matches with no network or ui, to get win rates per matchup
- fake players: average, strong, ???. use it to tune ??? and the call your shot numbers
- gambler near the top = +4 is too strong. avg and strong beating ??? equally = it's just luck
- doesn't tell us if it's fun, that's playtesting
- good update post: "my bots played 100,000 matches to balance my game"

call your shot
- try it by hand with friends in v0. if people call without being reminded, move it into v1 right after the starter bot
- if everyone spams 3, make a missed 3 cost more
- menu shows the bet, not the math: 5 or less +1 / 4 or less +2 / 3 or less +4 / no call, "miss and sam gets +1"
- first guess counts, so show guesses left. small buttons by the board, making your second guess = no call
- round result adds up the points so it's clear where they came from

getting people to play
- no content creator stuff needed: invite links, share cards and rematches do the work
- home screen says it in one line: pick a word to trap your friend, they pick one for you, fewest guesses wins
- call, your board and opponent's colors all fit on one phone screen, so a screen recording is already a clip
- first push: friends, a few discords, reddit where it's allowed

## maybe

- gauntlet (not sold on it)
- veto in the trap pick, match tokens (only if depth is needed)
- ranked/matchmaking only with a consistent player base, bot fallback after ~10s
- community trap: everyone votes on tomorrow's word from 3 (needs a big player base, feels like a plain daily)
- daily bot duel: same bot + same traps for everyone that day

## not doing

- other word lengths
- unlimited guesses
- blind mode
- hard mode
- plain daily
- draft mode
- mirror mode (both solve the same word, no trap = not duelle)