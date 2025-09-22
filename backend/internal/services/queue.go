package services

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "os"
    "time"

    "github.com/hibiken/asynq"
    "github.com/redis/go-redis/v9"
    "github.com/rs/zerolog/log"

    "github.com/mailshieldai/eliot/backend/internal/store"
)

const (
    QueueDefault = "scans"
    TaskScanRun  = "scan:run"
)

// Priority levels mapped to asynq queue names or priorities.
type Priority string

const (
    PriorityHigh   Priority = "high"
    PriorityMedium Priority = "medium"
    PriorityLow    Priority = "low"
)

// ScanTaskPayload defines job payload for executing a scan.
type ScanTaskPayload struct {
    ID         string    `json:"id"`
    Target     string    `json:"target"`
    Depth      int       `json:"depth"`
    Submitted  time.Time `json:"submitted"`
    Priority   Priority  `json:"priority"`
}

// QueueMetrics exposes lightweight metrics backed by Redis/asynq Inspector.
type QueueMetrics struct {
    // Queue depth per priority
    HighPending   int `json:"highPending"`
    MediumPending int `json:"mediumPending"`
    LowPending    int `json:"lowPending"`
    // Moving-average processing time in seconds across recent jobs
    AvgProcessingSeconds float64 `json:"avgProcessingSeconds"`
}

// QueueService wraps asynq client and inspector utilities for enqueuing and metrics.
type QueueService struct {
    client    *asynq.Client
    inspector *asynq.Inspector
    rdb       *redis.Client
    store     store.ScanStore
}

func NewQueueServiceFromEnv(st store.ScanStore) (*QueueService, error) {
    addr := os.Getenv("REDIS_ADDR")
    if addr == "" {
        addr = "localhost:6379"
    }
    pwd := os.Getenv("REDIS_PASSWORD")
    client := asynq.NewClient(asynq.RedisClientOpt{Addr: addr, Password: pwd})
    inspector := asynq.NewInspector(asynq.RedisClientOpt{Addr: addr, Password: pwd})
    rdb := redis.NewClient(&redis.Options{Addr: addr, Password: pwd})
    // health ping
    if err := rdb.Ping(context.Background()).Err(); err != nil {
        return nil, err
    }
    return &QueueService{client: client, inspector: inspector, rdb: rdb, store: st}, nil
}

func (q *QueueService) Close() error {
    return q.client.Close()
}

// SubmitScan creates a scan entry then enqueues a job with the requested priority.
func (q *QueueService) SubmitScan(ctx context.Context, id, target string, depth int, p Priority) (string, error) {
    if id == "" || target == "" {
        return "", errors.New("id and target required")
    }
    if p == "" { p = PriorityMedium }
    // record scan creation in shared store (Redis preferred)
    q.store.CreateScan(id, target)

    payload := &ScanTaskPayload{ID: id, Target: target, Depth: depth, Submitted: time.Now().UTC(), Priority: p}
    b, _ := json.Marshal(payload)
    task := asynq.NewTask(TaskScanRun, b)

    // Queue name per priority
    qname := string(p)
    opts := []asynq.Option{
        asynq.MaxRetry(3),                             // three attempts
        asynq.Queue(qname),                            // route to priority queue
        asynq.Retention(7 * 24 * time.Hour),           // keep for a week
        asynq.Timeout(2 * time.Hour),                  // per job timeout guard
        asynq.Deadline(time.Now().Add(24 * time.Hour)),// drop if not processed in a day
    }

    info, err := q.client.EnqueueContext(ctx, task, opts...)
    if err != nil {
        return "", err
    }
    return info.ID, nil
}

// Metrics returns basic queue depth and a moving-average processing time.
func (q *QueueService) Metrics(ctx context.Context) (*QueueMetrics, error) {
    m := &QueueMetrics{}
    // depth via inspector
    for _, name := range []string{string(PriorityHigh), string(PriorityMedium), string(PriorityLow)} {
        qi, err := q.inspector.GetQueueInfo(name)
        if err != nil { continue }
        switch name {
        case string(PriorityHigh):
            m.HighPending = qi.Pending
        case string(PriorityMedium):
            m.MediumPending = qi.Pending
        case string(PriorityLow):
            m.LowPending = qi.Pending
        }
    }
    // avg processing time kept as a Redis list of durations in ms: metrics:scan:dur
    vals, err := q.rdb.LRange(ctx, "metrics:scan:dur", 0, 49).Result()
    if err == nil && len(vals) > 0 {
        var sum float64
        for _, v := range vals {
            var ms float64
            fmt.Sscanf(v, "%f", &ms)
            sum += ms
        }
        m.AvgProcessingSeconds = sum / float64(len(vals)) / 1000.0
    }
    return m, nil
}

// NewAsynqServer creates a configured server for workers with sensible defaults:
// - concurrency limited; - exponential backoff; - dead-letter retention enabled.
func NewAsynqServerFromEnv(concurrency int) *asynq.Server {
    if concurrency <= 0 { concurrency = 5 }
    addr := os.Getenv("REDIS_ADDR")
    if addr == "" { addr = "localhost:6379" }
    pwd := os.Getenv("REDIS_PASSWORD")
    srv := asynq.NewServer(
        asynq.RedisClientOpt{Addr: addr, Password: pwd},
        asynq.Config{
            Concurrency: concurrency,
            Queues: map[string]int{ // weights: high > medium > low
                string(PriorityHigh):   6,
                string(PriorityMedium): 3,
                string(PriorityLow):    1,
            },
            RetryDelayFunc: asynq.DefaultRetryDelayFunc,
            ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, t *asynq.Task, err error) {
                log.Error().Err(err).Str("type", t.Type()).Msg("asynq task error")
            }),
        },
    )
    return srv
}

// RegisterHandlers wires the scan execution handler to the server using the provided scan service.
func RegisterHandlers(mux *asynq.ServeMux, scanSvc *ScanService) {
    mux.HandleFunc(TaskScanRun, func(ctx context.Context, task *asynq.Task) error {
        var p ScanTaskPayload
        if err := json.Unmarshal(task.Payload(), &p); err != nil {
            return err
        }
        start := time.Now()
        scanSvc.ExecuteScan(ctx, p.ID, p.Target, p.Depth)
        dur := time.Since(start).Milliseconds()
        // push duration for avg calc (cap at 50 entries)
        addr := os.Getenv("REDIS_ADDR")
        if addr == "" { addr = "localhost:6379" }
        rdb := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("REDIS_PASSWORD")})
        pipe := rdb.TxPipeline()
        pipe.LPush(ctx, "metrics:scan:dur", fmt.Sprintf("%d", dur))
        pipe.LTrim(ctx, "metrics:scan:dur", 0, 49)
        _, _ = pipe.Exec(ctx)
        return nil
    })
}
