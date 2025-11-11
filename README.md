# PvP Service

Go + Redis service for PvP matchmaking, rankings, and arena management in the RABBIT game.

## Features

- **Matchmaking**: Automatic matching based on rating
- **Queue System**: Join/leave PvP queue
- **Rankings**: ELO-based ranking system
- **Match History**: Track active and past matches
- **Real-time Events**: NATS integration

## Technology

- **Go** - High-performance matchmaking
- **Redis** - Fast queue and ranking storage
- **NATS** - Event streaming

## API Endpoints

- `POST /api/v1/queue/join` - Join PvP queue
- `POST /api/v1/queue/leave` - Leave queue
- `GET /api/v1/matches` - Get active matches
- `GET /api/v1/matches/:match_id` - Get match details
- `GET /api/v1/rankings` - Get top rankings
- `GET /api/v1/rankings/:player_id` - Get player ranking

## Setup

```bash
go run cmd/server/main.go
```

## Environment Variables

- `PORT=8009`
- `REDIS_ADDR=localhost:6379`
- `NATS_URL=nats://localhost:4222`

## Matchmaking

- Processes queue every 5 seconds
- Matches players with similar ratings
- Default rating: 1000
- Match duration: 30 minutes timeout

## License

Proprietary - RABBIT Game
