<p align="center"><img src="public/icon.png" width="128" alt="Gopher Swarm icon"></p>

# Gopher Swarm

A massively multiplayer browser arena where every gopher is a goroutine, and the whole world runs in one small [Laravel for Go](https://laravel.com/go) binary.

Play it at **https://gopher-swarm.laravel.cloud**.

Eat pellets and smaller gophers, avoid the bigger ones, and press **Release the swarm** to drop 50 more bots into the world. The live meter in the corner shows what all of that costs the server: players, bots, goroutines, RAM, CPU, tick time and bytes sent per second.

## How it works

- **One world, in memory.** The `arena` package holds every gopher and pellet behind one `sync.RWMutex`. The database holds only the lobby's hall of fame.
- **A hall of fame that stays asleep.** The server records each player's best mass per life. The top 10 live in memory, one per name, and only a score that makes the board is written to Postgres. On Laravel Cloud that's a Serverless Postgres that scales to zero, so the database is idle almost all the time.
- **A server tick is the game loop.** A Laravel `Tick` named `arena-step` runs 20 times a second inside the web server process. It moves every gopher, resolves who ate whom, and wakes the players. A second tick, `arena-meter`, measures the process once a second.
- **A goroutine per gopher.**
  - Every bot runs its own goroutine. A few times a second it looks around under a read lock and decides to flee, hunt, graze or wander.
  - Every human gets a goroutine that wakes after each step, renders that player's view into a binary frame, and writes it to the socket. A slow browser misses frames; it never holds up the tick.
- **A raw WebSocket on the hot path.** `/ws` is a Laravel handler that reads the visitor's IP, then hands the connection to [`coder/websocket`](https://github.com/coder/websocket) through `web.WrapHandler`. The player's goroutine is the socket's only writer, so each socket reuses one read buffer and one write deadline. Frames are little-endian, fixed-point binary, about 2 KB each, and the layout is documented in [`arena/frame.go`](arena/frame.go). Laravel's Reverb speaks the Pusher protocol and rate-limits client messages, which suits presence and app events, not 20 position updates a second per player.
- **A thin browser.** The React page decodes frames, interpolates between the last two, and draws them on a canvas. It skips gophers off screen and caps the canvas at 2× pixel density, past which phones paint far more pixels for no visible gain.

## Difficulty

Bots are tuned so a new player has a fair start:

- Bots stop growing at 150 mass, so a player can always outgrow them.
- New and respawning players appear at least 600 units from any bigger gopher. In a crowded world they get the safest of 12 random spots.
- Spawn protection lasts 5 seconds.
- Bots don't chase human players under 30 mass. They still eat one that bumps into them.

On the live arena, a scripted player that runs from bigger gophers and chases food dies about once a minute, with a median life of 26 seconds. A player steering at random dies about 5 times a minute.

## Sharing a score

When a gopher is eaten, the browser draws a 1200×630 score card with the player's name, best mass, time survived and who ate them. Players can download it or copy it straight into a post. The server only adds the player's shown name to the welcome message, so the card matches what everyone else saw.

## Fair play

- **A few games per address.** Each IP address may have 20 games open at once (`SWARM_MAX_PER_IP`), so one script can't fill the arena. A refused browser is told why when its socket closes.
- **No offensive names.** Names that read as slurs or profanity become "Anonymous gopher". The filter sees through lookalike characters and spaced-out letters, as in "sh1t" or "f u c k", and checks word by word, so "Push It" and "Scunthorpe" are fine.

## Benchmarks

Measured on the live Laravel Cloud instance. It runs on `flex-512mb`, the smallest app instance size Cloud offers, where Go sees 2 vCPUs.

| Load | Goroutines | RAM (RSS) | CPU | Step | Tick | Frames out |
| --- | --- | --- | --- | --- | --- | --- |
| 300 bots, no players | 309 | about 26 MB | 4% of one CPU | 150 µs | 20 Hz | none |
| 300 bots, 150 players steering constantly | 609 | about 41 MB | 21% of one CPU | 205 µs | 20 Hz | 3,000 frames/s, about 5.4 MB/s |

Each player gets about 19 frames a second, averaging 1.9 KB each.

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
| `SWARM_MAX_PER_IP` | `20` | Most games one IP address may have open at once |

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

The hall of fame uses a Neon Serverless Postgres (0.25 compute units, sleeping after 5 minutes idle) attached to the environment, which gives the app its `DATABASE_URL`. Each deploy runs the migrations first:

```shell
./app migrate --force
```

Without `DATABASE_URL`, as in a local run, the hall of fame lives in memory only.

## License

Gopher Swarm is open-source software licensed under the [MIT license](LICENSE.md).
