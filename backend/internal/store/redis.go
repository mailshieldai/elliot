package store

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "time"

    "github.com/redis/go-redis/v9"

    "github.com/mailshieldai/eliot/backend/internal/models"
)

// RedisStore provides a simple JSON document storage for scans and results
// using Redis keys. It mirrors the MemoryStore methods so the ScanService
// can operate unchanged whether running in-process or through a worker.
type RedisStore struct {
    rdb *redis.Client
}

func NewRedisStoreFromEnv() (*RedisStore, error) {
    addr := os.Getenv("REDIS_ADDR")
    if addr == "" {
        addr = "localhost:6379"
    }
    db := 0
    opts := &redis.Options{Addr: addr, DB: db, Password: os.Getenv("REDIS_PASSWORD")}
    r := redis.NewClient(opts)
    // Basic ping to validate connectivity
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
    defer cancel()
    if err := r.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("redis ping failed: %w", err)
    }
    return &RedisStore{rdb: r}, nil
}

func (s *RedisStore) scanKey(id string) string   { return "scan:" + id }
func (s *RedisStore) resultKey(id string) string { return "result:" + id }

func (s *RedisStore) CreateScan(id, target string) *models.Scan {
    now := time.Now().UTC()
    sc := &models.Scan{ID: id, Target: target, Status: models.ScanQueued, Progress: 0, CreatedAt: now, UpdatedAt: now}
    b, _ := json.Marshal(sc)
    _ = s.rdb.Set(context.Background(), s.scanKey(id), b, 0).Err()
    return sc
}

func (s *RedisStore) UpdateScan(id string, fn func(sc *models.Scan)) (*models.Scan, error) {
    ctx := context.Background()
    key := s.scanKey(id)
    val, err := s.rdb.Get(ctx, key).Bytes()
    if err != nil {
        if errors.Is(err, redis.Nil) {
            return nil, errors.New("scan not found")
        }
        return nil, err
    }
    var sc models.Scan
    if err := json.Unmarshal(val, &sc); err != nil {
        return nil, err
    }
    fn(&sc)
    sc.UpdatedAt = time.Now().UTC()
    b, _ := json.Marshal(&sc)
    if err := s.rdb.Set(ctx, key, b, 0).Err(); err != nil {
        return nil, err
    }
    return &sc, nil
}

func (s *RedisStore) GetScan(id string) (*models.Scan, bool) {
    ctx := context.Background()
    val, err := s.rdb.Get(ctx, s.scanKey(id)).Bytes()
    if err != nil {
        return nil, false
    }
    var sc models.Scan
    if err := json.Unmarshal(val, &sc); err != nil {
        return nil, false
    }
    return &sc, true
}

func (s *RedisStore) PutResult(res *models.ScanResult) {
    b, _ := json.Marshal(res)
    _ = s.rdb.Set(context.Background(), s.resultKey(res.ID), b, 0).Err()
}

func (s *RedisStore) GetResult(id string) (*models.ScanResult, bool) {
    val, err := s.rdb.Get(context.Background(), s.resultKey(id)).Bytes()
    if err != nil {
        return nil, false
    }
    var r models.ScanResult
    if err := json.Unmarshal(val, &r); err != nil {
        return nil, false
    }
    return &r, true
}

