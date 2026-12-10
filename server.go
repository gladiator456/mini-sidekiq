package minisidekiq

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	RedisAddr   string
	Concurrency int
}

type Server struct {
	rdb         *redis.Client
	reg         *registry
	concurrency int
	wg          sync.WaitGroup
}

func NewServer(cfg Config) *Server {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 5
	}
	return &Server{
		rdb:         redis.NewClient(&redis.Options{Addr: cfg.RedisAddr}),
		reg:         newRegistry(),
		concurrency: cfg.Concurrency,
	}
}

func (s *Server) Register(jobType string, h HandlerFunc) {
	s.reg.register(jobType, h)
}

// Run workers chalata hai aur ctx cancel hone tak block karta hai.
func (s *Server) Run(ctx context.Context) {
	log.Printf("starting %d workers", s.concurrency)
	for i := 1; i <= s.concurrency; i++ {
		s.wg.Add(1)
		go s.workerLoop(ctx, i)
	}
	s.wg.Wait()
	s.rdb.Close()
	log.Println("all workers stopped, bye")
}

func (s *Server) workerLoop(ctx context.Context, id int) {
	defer s.wg.Done()
	for {
		if ctx.Err() != nil {
			log.Printf("[worker %d] stopping", id)
			return
		}

		res, err := s.rdb.BRPop(ctx, time.Second, "myqueue").Result()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			if ctx.Err() != nil {
				continue
			}
			log.Printf("[worker %d] redis error: %v", id, err)
			time.Sleep(time.Second)
			continue
		}

		job, err := UnmarshalJob([]byte(res[1]))
		if err != nil {
			log.Printf("[worker %d] bad job: %v", id, err)
			continue
		}
		s.process(id, job)
	}
}

func (s *Server) process(workerID int, job *Job) {
	h, err := s.reg.get(job.Type)
	if err != nil {
		log.Printf("[worker %d] %v", workerID, err)
		return
	}
	start := time.Now()
	// Background ctx: shutdown aane par chalti job cancel nahi hogi
	if err := h(context.Background(), job); err != nil {
		log.Printf("[worker %d] job %s failed: %v", workerID, job.ID, err)
		return // Step 8 mein yahan retry lagayenge
	}
	log.Printf("[worker %d] done %s in %v", workerID, job.ID, time.Since(start))
}