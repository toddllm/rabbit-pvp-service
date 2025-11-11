package matchmaking

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Matchmaker struct {
	rdb    *redis.Client
	nats   *nats.Conn
	logger *zap.SugaredLogger
	stop   chan struct{}
}

type Player struct {
	PlayerID string `json:"player_id"`
	Rating   int    `json:"rating"`
	JoinedAt int64  `json:"joined_at"`
}

type Match struct {
	MatchID  string    `json:"match_id"`
	Players  []string  `json:"players"`
	Status   string    `json:"status"`
	StartedAt time.Time `json:"started_at"`
}

func NewMatchmaker(rdb *redis.Client, nc *nats.Conn, logger *zap.SugaredLogger) *Matchmaker {
	return &Matchmaker{
		rdb:    rdb,
		nats:   nc,
		logger: logger,
		stop:   make(chan struct{}),
	}
}

func (m *Matchmaker) Start() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.processQueue()
		case <-m.stop:
			return
		}
	}
}

func (m *Matchmaker) Stop() {
	close(m.stop)
}

func (m *Matchmaker) JoinQueue(ctx context.Context, playerID string, rating int) error {
	player := Player{
		PlayerID: playerID,
		Rating:   rating,
		JoinedAt: time.Now().Unix(),
	}

	data, _ := json.Marshal(player)
	return m.rdb.RPush(ctx, "pvp:queue", data).Err()
}

func (m *Matchmaker) LeaveQueue(ctx context.Context, playerID string) error {
	// Remove player from queue
	return m.rdb.LRem(ctx, "pvp:queue", 0, playerID).Err()
}

func (m *Matchmaker) processQueue() {
	ctx := context.Background()

	// Get all players in queue
	queueSize, _ := m.rdb.LLen(ctx, "pvp:queue").Result()

	if queueSize >= 2 {
		// Pop 2 players
		players := []string{}
		for i := 0; i < 2; i++ {
			data, err := m.rdb.LPop(ctx, "pvp:queue").Result()
			if err != nil {
				break
			}
			var player Player
			json.Unmarshal([]byte(data), &player)
			players = append(players, player.PlayerID)
		}

		if len(players) == 2 {
			m.createMatch(ctx, players)
		}
	}
}

func (m *Matchmaker) createMatch(ctx context.Context, players []string) {
	matchID := uuid.New().String()
	match := Match{
		MatchID:   matchID,
		Players:   players,
		Status:    "in_progress",
		StartedAt: time.Now(),
	}

	data, _ := json.Marshal(match)
	m.rdb.Set(ctx, fmt.Sprintf("match:%s", matchID), data, 30*time.Minute)

	// Publish event
	event := map[string]interface{}{
		"event_type": "pvp.match-started",
		"timestamp":  time.Now().UnixMilli(),
		"data":       match,
	}
	eventData, _ := json.Marshal(event)
	m.nats.Publish("pvp.match-started", eventData)

	m.logger.Infof("Created match %s with players: %v", matchID, players)
}

func (m *Matchmaker) GetMatches(ctx context.Context) ([]Match, error) {
	keys, _ := m.rdb.Keys(ctx, "match:*").Result()
	var matches []Match
	for _, key := range keys {
		data, _ := m.rdb.Get(ctx, key).Result()
		var match Match
		json.Unmarshal([]byte(data), &match)
		matches = append(matches, match)
	}
	return matches, nil
}

func (m *Matchmaker) GetMatch(ctx context.Context, matchID string) (*Match, error) {
	data, err := m.rdb.Get(ctx, fmt.Sprintf("match:%s", matchID)).Result()
	if err != nil {
		return nil, err
	}

	var match Match
	json.Unmarshal([]byte(data), &match)
	return &match, nil
}

func (m *Matchmaker) GetRanking(ctx context.Context, playerID string) (int, error) {
	rating, err := m.rdb.ZScore(ctx, "pvp:rankings", playerID).Result()
	if err == redis.Nil {
		return 1000, nil // Default rating
	}
	return int(rating), err
}

func (m *Matchmaker) UpdateRating(ctx context.Context, playerID string, newRating int) error {
	return m.rdb.ZAdd(ctx, "pvp:rankings", redis.Z{Score: float64(newRating), Member: playerID}).Err()
}
