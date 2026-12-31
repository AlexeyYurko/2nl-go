# 2nLine

Match-3 × tetromino puzzle game on a 10×10 board. Place falling shapes to form lines of 3+ same-colored tiles - horizontally, vertically, or diagonally - to clear them.

## How to run

Requires Go 1.26+.

```sh
go run ./cmd/2nl
```

Build a standalone binary:

```sh
go build -o 2nl ./cmd/2nl
```

## Controls

| Key | Action |
| --- | --- |
| ← → ↑ ↓ | Move shape |
| `R` | Rotate |
| `Space` | Settle shape |
| `C` | Shift tile colors within the shape |
| `P` | Pause |
| `N` | New game (also restarts after game over) |
| `-` / `+` | Adjust sound volume |
| `V` | Toggle tile labels (off by default) |
| `Enter` / `Space` | Start or restart after game over |
| Type + `Enter` | Enter your name after game over (top-10 scores only) |

## Gameplay

- A shape appears in the spawn zone in the centre of the board. Move, rotate, and settle it before the timer runs out; timeout settles the shape instead of ending the game
- Every settled tile stays on the board. Match 3+ tiles of the same color in a horizontal, vertical, or diagonal line to clear them
- Two upcoming shapes are shown below the board so you can plan ahead
- A line scores `50 × level × (line length - 2)` points before the combo multiplier
- Clearing lines on consecutive placements builds a combo: ×1, ×1.5, ×2, ×2.5, then ×3. A placement without a match resets it
- The timer starts at 20 seconds per shape, speeds up gradually, and never drops below 6 seconds
- Levels unlock more colors (4 initially, 5 at level 5, 6 at level 9) and shape types (4 initially, 7 at level 3, 11 at level 6)
- When a new shape can't fit in the spawn zone, the game is over. Your top scores are saved locally

## Project layout

```
cmd/2nl/            entry point
internal/logic/     pure game rules (shapes, matching, scoring) - no engine deps
internal/game/      Ebitengine rendering, input, animation
internal/assets/    embedded tile images
internal/sfx/       embedded sound effects
internal/leaderboard/  local high scores (JSON, user config dir)
```

## TODO

Wishlist, not in order of priority:

- [ ] Logo
- [ ] Game / settings selection
- [ ] Icons for pause / new game (reload) / settings / color shift instead of text boxes
- [x] Player name input after losing
- [ ] Music
- [x] Local scoreboard (working one)
- [x] Gradation of complexity (shapes/colors) - linear or in waves
