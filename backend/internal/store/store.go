package store

import (
    "errors"
    "sync"
    "time"

    "github.com/mailshieldai/eliot/backend/internal/models"
)

type MemoryStore struct {
    mu        sync.RWMutex
    scans     map[string]*models.Scan
    results   map[string]*models.ScanResult
}

// ScanStore is the minimal store interface required by scanning services.
// Both MemoryStore and RedisStore implement this interface.
type ScanStore interface {
    CreateScan(id, target string) *models.Scan
    UpdateScan(id string, fn func(sc *models.Scan)) (*models.Scan, error)
    GetScan(id string) (*models.Scan, bool)
    PutResult(res *models.ScanResult)
    GetResult(id string) (*models.ScanResult, bool)
}

func NewMemoryStore() *MemoryStore {
    return &MemoryStore{
        scans:   make(map[string]*models.Scan),
        results: make(map[string]*models.ScanResult),
    }
}

func (s *MemoryStore) CreateScan(id, target string) *models.Scan {
    s.mu.Lock()
    defer s.mu.Unlock()
    now := time.Now().UTC()
    sc := &models.Scan{ID: id, Target: target, Status: models.ScanQueued, Progress: 0, CreatedAt: now, UpdatedAt: now}
    s.scans[id] = sc
    return sc
}

func (s *MemoryStore) UpdateScan(id string, fn func(sc *models.Scan)) (*models.Scan, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    sc, ok := s.scans[id]
    if !ok {
        return nil, errors.New("scan not found")
    }
    fn(sc)
    sc.UpdatedAt = time.Now().UTC()
    return sc, nil
}

func (s *MemoryStore) GetScan(id string) (*models.Scan, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    sc, ok := s.scans[id]
    return sc, ok
}

func (s *MemoryStore) PutResult(res *models.ScanResult) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.results[res.ID] = res
}

func (s *MemoryStore) GetResult(id string) (*models.ScanResult, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    r, ok := s.results[id]
    return r, ok
}
