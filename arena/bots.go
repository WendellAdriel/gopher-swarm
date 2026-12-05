package arena

import (
	"math"
	"math/rand/v2"
	"time"
)

const (
	botThinkEvery = 150 * time.Millisecond
	botSight      = 320.0
	wallMargin    = 150.0
)

// runBot is a bot's own goroutine: it looks around a few times a second and
// steers, while the arena's step does the moving.
func (a *Arena) runBot(bot *Player) {
	ticker := time.NewTicker(botThinkEvery + time.Duration(rand.Int64N(int64(botThinkEvery))))
	defer ticker.Stop()

	for {
		select {
		case <-bot.done:
			return
		case <-ticker.C:
			if angle, ok := a.think(bot); ok {
				bot.Steer(angle, 1)
			}
		}
	}
}

// think picks where a bot heads next: away from the nearest gopher that can
// eat it, toward the nearest one it can eat, toward food, or off a wall.
func (a *Arena) think(bot *Player) (float64, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if !bot.alive {
		return 0, false
	}

	if angle, ok := a.flee(bot); ok {
		return angle, true
	}

	if angle, ok := a.hunt(bot); ok {
		return angle, true
	}

	if angle, ok := a.graze(bot); ok {
		return angle, true
	}

	return a.wander(bot), true
}

func (a *Arena) flee(bot *Player) (float64, bool) {
	threat := a.nearestGopher(bot, func(other *Player) bool { return other.mass >= bot.mass*1.2 })
	if threat == nil {
		return 0, false
	}

	return math.Atan2(bot.y-threat.y, bot.x-threat.x), true
}

func (a *Arena) hunt(bot *Player) (float64, bool) {
	prey := a.nearestGopher(bot, func(other *Player) bool {
		if !other.Bot && other.mass < newcomerMass {
			return false
		}

		return !other.isProtected() && bot.mass >= other.mass*1.2
	})
	if prey == nil {
		return 0, false
	}

	return math.Atan2(prey.y-bot.y, prey.x-bot.x), true
}

// nearestGopher finds the closest living gopher in the bot's sight that
// matches, or nil.
func (a *Arena) nearestGopher(bot *Player, matches func(other *Player) bool) *Player {
	found, nearest := (*Player)(nil), botSight
	a.grid.near(bot.x, bot.y, botSight, func(other *Player) {
		if other == bot || !other.alive || !matches(other) {
			return
		}
		if d := distance(bot.x, bot.y, other.x, other.y); d < nearest {
			found, nearest = other, d
		}
	})

	return found
}

func (a *Arena) graze(bot *Player) (float64, bool) {
	food, nearest := -1, botSight
	a.pelletGrid.near(bot.x, bot.y, botSight, func(i int) {
		if d := distance(bot.x, bot.y, a.pellets[i].x, a.pellets[i].y); d < nearest {
			food, nearest = i, d
		}
	})

	if food < 0 {
		return 0, false
	}

	return math.Atan2(a.pellets[food].y-bot.y, a.pellets[food].x-bot.x), true
}

func (a *Arena) wander(bot *Player) float64 {
	if bot.x < wallMargin || bot.y < wallMargin || bot.x > WorldSize-wallMargin || bot.y > WorldSize-wallMargin {
		return math.Atan2(WorldSize/2-bot.y, WorldSize/2-bot.x)
	}

	angle, _ := bot.heading()

	return angle + (rand.Float64()-0.5)*0.8
}
