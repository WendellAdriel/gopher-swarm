# Gopher Swarm

A massively multiplayer browser arena where every gopher is a goroutine, and the whole world runs in one small [Laravel for Go](https://laravel.com/go) binary.

Play it at **https://gopher-swarm.laravel.cloud**.

Eat pellets and smaller gophers, avoid the bigger ones, and press **Release the swarm** to drop 50 more bots into the world. The live meter in the corner shows what all of that costs the server: players, bots, goroutines, RAM, CPU, tick time and bytes sent per second.

## How it works

- **One world, in memory.** The `arena` package holds every gopher and pellet behind one `sync.RWMutex`. There's no database.
- **A server tick is the game loop.** A Laravel `Tick` named `arena-step` runs 20 times a second inside the web server process. It moves every gopher, resolves who ate whom, and wakes the players. A second tick, `arena-meter`, measures the process once a second.
- **A goroutine per gopher.**
  - Every bot runs its own goroutine. A few times a second it looks around under a read lock and decides to flee, hunt, graze or wander.
  - Every human gets a goroutine that wakes after each step, renders that player's view into a binary frame, and writes it to the socket. A slow browser misses frames; it never holds up the tick.
- **A raw WebSocket on the hot path.** `/ws` is a standard `http.Handler` (using [`coder/websocket`](https://github.com/coder/websocket)) mounted with `route.Handle`. Frames are little-endian, fixed-point binary, about 2 KB each, and the layout is documented in [`arena/frame.go`](arena/frame.go). Laravel's Reverb speaks the Pusher protocol and rate-limits client messages, which suits presence and app events, not 20 position updates a second per player.
- **A thin browser.** The React page decodes frames, interpolates between the last two, and draws them on a canvas.

Measured on the live Laravel Cloud instance (`flex-512mb`, 2 vCPUs) with 300 bots and 150 connected players steering constantly: 609 goroutines, about 41 MB RSS, 18% of one CPU, a 192 µs step, a 19 to 20 Hz tick and about 5.9 MB/s of frames. Idle, with only the bots, it uses 310 goroutines and about 26 MB RSS.

## Running locally

You need Go 1.27+, Node.js and the [Laravel CLI](https://laravel.com/go/docs/installation).

```shell
cp .env.example .env
laravel key:generate
npm install
laravel dev
```

Then open http://127.0.0.1:8000.

| Variable | Default | Purpose |
| --- | --- | --- |
| `SWARM_BOTS` | `300` | Bots that always roam the arena |
| `SWARM_MAX_SWARM` | `1000` | Most extra bots visitors may release at once |
| `SWARM_MAX_PLAYERS` | `300` | Most human players connected at once |

## Checks

```shell
make check            # format check, lint, gohawk, go mod verify, tests, govulncheck
make test-race
npm run check
npm run types:check
```

CI runs the same commands on every push.

## Deployment

The app runs on [Laravel Cloud](https://cloud.laravel.com) as one `flex-512mb` replica with Scale-to-Zero off, because the world lives in that process's memory. Several replicas would each run a separate world. Cloud builds the frontend and the binary:

```shell
npm ci --audit false
npm run build

CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o app .
```

## License

Gopher Swarm is open-source software licensed under the [MIT license](LICENSE.md).
