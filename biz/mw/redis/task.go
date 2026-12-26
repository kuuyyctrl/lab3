package redis

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Task struct {
}

type TaskData struct {
	ID        uint
	Uid       uint
	Title     string
	Content   string
	Status    int
	View      uint
	CreatedAt time.Time
	UpdatedAt time.Time
	EndTime   time.Time
}

func zMember(id uint) redis.Z {
	return redis.Z{Score: float64(id), Member: strconv.FormatUint(uint64(id), 10)}
}

func (t *Task) CheckKey(key string) bool {
	if RedisTask.Exists(ctx, key).Val() == 1 {
		RedisTask.Expire(ctx, key, expiretime)
		return true
	}
	return false
}

func (t *Task) AddTid(key string, value uint) {
	RedisTask.ZAdd(ctx, key, zMember(value))
	RedisTask.Expire(ctx, key, expiretime)
}

func (t *Task) AddTids(key string, values []uint) {
	//if len(values) == 0 {
	//
	//	RedisTask.ZAdd(ctx, key, redis.Z{
	//		Score:  0,
	//		Member: "__empty__",
	//	})
	//	RedisFavorite.Expire(ctx, key, expireTime)
	//	return
	//}
	members := make([]redis.Z, len(values))
	for i, v := range values {
		members[i] = zMember(v)
	}
	RedisTask.ZAdd(ctx, key, members...)
	RedisTask.Expire(ctx, key, expiretime)
}

func (t *Task) GetCard(key string) int64 {
	n, err := RedisTask.ZCard(ctx, key).Result()
	if err != nil {
		return 0
	}
	return n
}

// GetTids 按 score 倒序取指定下标范围的 tid（Redis 下标从 0 开始）
func (t *Task) GetTids(key string, start, stop int64) ([]uint, error) {

	strs, err := RedisTask.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key:   key,
		Start: start,
		Stop:  stop,
		Rev:   true,
	}).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]uint, 0, len(strs))
	for _, s := range strs {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			continue
		}
		ids = append(ids, uint(v))
	}
	return ids, nil
}

func (t *Task) RemoveTid(key string, value uint) {
	RedisTask.ZRem(ctx, key, strconv.FormatUint(uint64(value), 10))
}

func (t *Task) AddTask(key string, data TaskData) {
	RedisTask.HSet(ctx, key, map[string]interface{}{
		"id":         data.ID,
		"uid":        data.Uid,
		"title":      data.Title,
		"content":    data.Content,
		"status":     data.Status,
		"view":       data.View,
		"created_at": data.CreatedAt.Unix(),
		"updated_at": data.UpdatedAt.Unix(),
		"end_time":   data.EndTime.Unix(),
	})
	RedisTask.Expire(ctx, key, expiretime)
}

func (t *Task) GetTask(key string) (*TaskData, bool) {
	m, err := RedisTask.HGetAll(ctx, key).Result()
	if err != nil || len(m) == 0 {
		return nil, false
	}

	id, _ := strconv.ParseUint(m["id"], 10, 64)
	uid, _ := strconv.ParseUint(m["uid"], 10, 64)
	status, _ := strconv.Atoi(m["status"])
	view, _ := strconv.ParseUint(m["view"], 10, 64)
	createdAt, _ := strconv.ParseInt(m["created_at"], 10, 64)
	updatedAt, _ := strconv.ParseInt(m["updated_at"], 10, 64)
	endTime, _ := strconv.ParseInt(m["end_time"], 10, 64)

	return &TaskData{
		ID:        uint(id),
		Uid:       uint(uid),
		Title:     m["title"],
		Content:   m["content"],
		Status:    status,
		View:      uint(view),
		CreatedAt: time.Unix(createdAt, 0),
		UpdatedAt: time.Unix(updatedAt, 0),
		EndTime:   time.Unix(endTime, 0),
	}, true
}

// IncrView 浏览量原子 +1
func (t *Task) IncrView(key string) {
	RedisTask.HIncrBy(ctx, key, "view", 1)
}

// UpdateStatus 更新状态字段
func (t *Task) UpdateStatus(key string, status int) {
	RedisTask.HSet(ctx, key, "status", status)
}

// DelTask 删除详情缓存
func (t *Task) DelTask(key string) {
	RedisTask.Del(ctx, key)
}
