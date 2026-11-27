package queue

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client *redis.Client
	stream string
}

type JobPayload struct {
	JobID      string
	DeliveryID string
	Repo       string
	PRNumber   int
	Action     string
	CommitSHA  string
}

func NewRedisQueue(addr, stream string) (*RedisQueue, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
		Protocol: 2,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := rdb.Ping(ctx).Err()
	if err != nil {
		rdb.Close()
		return nil, err
	}
	return &RedisQueue{client: rdb, stream: stream}, err
}

func (q *RedisQueue) IsDuplicate(ctx context.Context, deliveryID string) (bool, error) {
	added, err := q.client.SetNX(ctx, "delivery:"+deliveryID, 1, 24*time.Hour).Result()
	return !added, err
}

func (q *RedisQueue) EnqueueJob(ctx context.Context, job JobPayload) error {
	return q.client.XAdd(ctx, &redis.XAddArgs{
		Stream: q.stream,
		Values: map[string]any{
			"job_id":      job.JobID,
			"delivery_id": job.DeliveryID,
			"repo":        job.Repo,
			"pr_number":   job.PRNumber,
			"action":      job.Action,
			"commit_sha":  job.CommitSHA,
		},
	}).Err()
}

func (q *RedisQueue) Close() error {
	return q.client.Close()
}
