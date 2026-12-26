package db

import (
	"fmt"
	"lab3/biz/mw/redis"
	"math"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Task struct {
	gorm.Model
	User    User      `gorm:"ForeignKey:Uid"`
	Uid     uint      `gorm:"not null"`
	Title   string    `gorm:"index;not null"`
	Content string    `gorm:"type:longtext"`
	View    uint      `gorm:"default:0"`
	Status  int       `gorm:"default:0"` //0: 未完成, 1: 已完成
	EndTime time.Time `gorm:"default:0"`
}

// redis
// 1.uid:task:all Zset{tid...}
// 2.uid:task:pending Zset{tid...}
// 3.uid:task:completed Zset{tid...}
// 4.uid:task:tid hash{task{}}
var (
	ta = "task:all"
	tp = "task:pending"
	tc = "task:completed"
)

func CreateTask(uid uint64, title, content string) (*Task, error) {
	var ct_task Task
	rdTask := redis.Task{}
	ct_task = Task{
		Uid:     uint(uid),
		Title:   title,
		Content: content,
	}
	if err := DB.Create(&ct_task).Error; err != nil {
		return nil, err
	}
	tid := ct_task.ID
	suid := strconv.Itoa(int(uid))
	key1 := strings.Join([]string{suid, "task", "all"}, ":")
	key2 := strings.Join([]string{suid, "task", "pending"}, ":")
	if rdTask.CheckKey(key1) {
		rdTask.AddTid(key1, tid)
	}
	if rdTask.CheckKey(key2) {
		rdTask.AddTid(key2, tid)
	}
	return &ct_task, nil
}

func ShowTask(uid uint64, id uint64) (*Task, error) {
	var task Task
	var rdTask redis.Task
	suid := strconv.Itoa(int(uid))
	tid := strconv.Itoa(int(id))
	key := strings.Join([]string{suid, "task", tid}, ":")
	if !rdTask.CheckKey(key) {
		var dbTask Task
		if err := DB.Where("id = ?", id).First(&dbTask).Error; err != nil {
			return nil, err
		}
		if dbTask.Uid != uint(uid) {
			return nil, fmt.Errorf("no permission")
		}
		rdTask.AddTask(key, redis.TaskData{
			ID:        dbTask.ID,
			Uid:       dbTask.Uid,
			Title:     dbTask.Title,
			Content:   dbTask.Content,
			Status:    dbTask.Status,
			View:      dbTask.View,
			CreatedAt: dbTask.CreatedAt,
			UpdatedAt: dbTask.UpdatedAt,
			EndTime:   dbTask.EndTime,
		})
	}

	data, ok := rdTask.GetTask(key)
	if !ok || data == nil {
		return nil, fmt.Errorf("failed to load task cache")
	}
	task = Task{
		Model: gorm.Model{
			ID:        data.ID,
			CreatedAt: data.CreatedAt,
			UpdatedAt: data.UpdatedAt,
		},
		Uid:     data.Uid,
		Title:   data.Title,
		Content: data.Content,
		Status:  data.Status,
		View:    data.View,
		EndTime: data.EndTime,
	}

	rdTask.IncrView(key)
	task.View++
	DB.Model(&task).UpdateColumn("view", gorm.Expr("view + 1"))
	return &task, nil
}

func CompleteTask(uid uint64, id uint64) error {
	var task Task
	var rdTask redis.Task
	suid := strconv.Itoa(int(uid))
	tid := strconv.Itoa(int(id))
	key1 := strings.Join([]string{suid, tp}, ":")
	key2 := strings.Join([]string{suid, tc}, ":")
	key3 := strings.Join([]string{suid, "task", tid}, ":")

	err := DB.Where("id = ?", id).First(&task).Error
	if err != nil {
		return err
	}
	if task.Uid != uint(uid) {
		return fmt.Errorf("no permission")
	}
	now := time.Now()
	if err := DB.Model(&task).UpdateColumns(map[string]interface{}{
		"status":   1,
		"end_time": now,
	}).Error; err != nil {
		return err
	}
	if rdTask.CheckKey(key1) {
		rdTask.RemoveTid(key1, uint(id))
	}
	if rdTask.CheckKey(key2) {
		rdTask.AddTid(key2, uint(id))
	}
	rdTask.DelTask(key3)
	return nil
}

func PendingTask(uid uint64, id uint64) error {
	var task Task
	var rdTask redis.Task
	suid := strconv.Itoa(int(uid))
	tid := strconv.Itoa(int(id))
	key1 := strings.Join([]string{suid, tp}, ":")
	key2 := strings.Join([]string{suid, tc}, ":")
	key3 := strings.Join([]string{suid, "task", tid}, ":")

	err := DB.Where("id = ?", id).First(&task).Error
	if err != nil {
		return err
	}
	if task.Uid != uint(uid) {
		return fmt.Errorf("no permission")
	}
	if err := DB.Model(&task).UpdateColumns(map[string]interface{}{
		"status": 0,
	}).Error; err != nil {
		return err
	}
	if rdTask.CheckKey(key1) {
		rdTask.AddTid(key1, uint(id))
	}
	if rdTask.CheckKey(key2) {
		rdTask.RemoveTid(key2, uint(id))
	}
	rdTask.DelTask(key3)
	return nil
}

func DeleteTask(uid uint64, id uint64) error {
	var task Task
	var rdTask redis.Task
	suid := strconv.Itoa(int(uid))
	tid := strconv.Itoa(int(id))
	key1 := strings.Join([]string{suid, tp}, ":")
	key2 := strings.Join([]string{suid, tc}, ":")
	key3 := strings.Join([]string{suid, ta}, ":")
	key4 := strings.Join([]string{suid, "task", tid}, ":")

	err := DB.Model(&task).Where("id = ?", id).First(&task).Error
	if err != nil {
		return err
	}
	if task.Uid != uint(uid) {
		return fmt.Errorf("no permission")
	}
	err = DB.Delete(&task).Error
	if err != nil {
		return err
	}
	if rdTask.CheckKey(key1) {
		rdTask.RemoveTid(key1, uint(id))
	}
	if rdTask.CheckKey(key2) {
		rdTask.RemoveTid(key2, uint(id))
	}
	if rdTask.CheckKey(key3) {
		rdTask.RemoveTid(key3, uint(id))
	}
	rdTask.DelTask(key4)
	return nil
}

func ListTasks(uid uint64, pagesize, pagenum int32) (int64, []*Task, error) {
	rdTask := redis.Task{}
	suid := strconv.Itoa(int(uid))
	key := strings.Join([]string{suid, ta}, ":")
	var tasks []*Task
	if !rdTask.CheckKey(key) {
		var all []*Task
		if err := DB.Where("uid = ?", uid).Find(&all).Error; err != nil {
			return 0, nil, err
		}
		if len(all) == 0 {
			return 0, nil, nil
		}
		tids := make([]uint, 0, len(all))
		for _, v := range all {
			tids = append(tids, v.ID)
		}
		rdTask.AddTids(key, tids)
	}

	total := rdTask.GetCard(key)
	if total == 0 {
		return 0, nil, nil
	}
	maxPage := int(math.Ceil(float64(total) / float64(pagesize)))
	pn := int(pagenum)
	if pn < 1 {
		pn = 1
	}
	if pn > maxPage {
		pn = maxPage
	}

	start := int64((pn - 1) * int(pagesize))
	end := start + int64(pagesize) - 1
	ids, err := rdTask.GetTids(key, start, end)
	if err != nil {
		return total, nil, err
	}

	// 按 tid 读redis ，miss 回源 DB 并回填
	tasks = make([]*Task, 0, len(ids))
	for _, tid := range ids {
		tkey := strings.Join([]string{suid, "task", strconv.Itoa(int(tid))}, ":")
		if data, ok := rdTask.GetTask(tkey); ok && data != nil {
			tasks = append(tasks, &Task{
				Model: gorm.Model{
					ID:        data.ID,
					CreatedAt: data.CreatedAt,
					UpdatedAt: data.UpdatedAt,
				},
				Uid:     data.Uid,
				Title:   data.Title,
				Content: data.Content,
				Status:  data.Status,
				View:    data.View,
				EndTime: data.EndTime,
			})
			continue
		}

		var t Task
		if err := DB.Where("id = ?", tid).First(&t).Error; err != nil {
			continue
		}
		rdTask.AddTask(tkey, redis.TaskData{
			ID:        t.ID,
			Uid:       t.Uid,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			View:      t.View,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
			EndTime:   t.EndTime,
		})
		tasks = append(tasks, &t)
	}
	return total, tasks, nil
}

func ListCompletedTasks(uid uint64, pagesize, pagenum int32) (int64, []*Task, error) {
	rdTask := redis.Task{}
	suid := strconv.Itoa(int(uid))
	key := strings.Join([]string{suid, tc}, ":")
	var tasks []*Task
	if !rdTask.CheckKey(key) {
		var all []*Task
		if err := DB.Where("uid = ? AND status = 1", uid).Find(&all).Error; err != nil {
			return 0, nil, err
		}
		if len(all) == 0 {
			return 0, nil, nil
		}
		tids := make([]uint, 0, len(all))
		for _, v := range all {
			tids = append(tids, v.ID)
		}
		rdTask.AddTids(key, tids)
	}
	total := rdTask.GetCard(key)
	if total == 0 {
		return 0, nil, nil
	}
	maxPage := int(math.Ceil(float64(total) / float64(pagesize)))
	pn := int(pagenum)
	if pn < 1 {
		pn = 1
	}
	if pn > maxPage {
		pn = maxPage
	}

	start := int64((pn - 1) * int(pagesize))
	end := start + int64(pagesize) - 1
	ids, err := rdTask.GetTids(key, start, end)
	if err != nil {
		return 0, nil, err
	}

	// 按 tid 读redis ，miss 回源 DB 并回填
	tasks = make([]*Task, 0, len(ids))
	for _, tid := range ids {
		tkey := strings.Join([]string{suid, "task", strconv.Itoa(int(tid))}, ":")
		if data, ok := rdTask.GetTask(tkey); ok && data != nil {
			tasks = append(tasks, &Task{
				Model: gorm.Model{
					ID:        data.ID,
					CreatedAt: data.CreatedAt,
					UpdatedAt: data.UpdatedAt,
				},
				Uid:     data.Uid,
				Title:   data.Title,
				Content: data.Content,
				Status:  data.Status,
				View:    data.View,
				EndTime: data.EndTime,
			})
			continue
		}

		var t Task
		if err := DB.Where("id = ?", tid).First(&t).Error; err != nil {
			continue
		}
		rdTask.AddTask(tkey, redis.TaskData{
			ID:        t.ID,
			Uid:       t.Uid,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			View:      t.View,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
			EndTime:   t.EndTime,
		})
		tasks = append(tasks, &t)
	}
	return total, tasks, nil

}

func ListPendingTasks(uid uint64, pagesize, pagenum int32) (int64, []*Task, error) {
	rdTask := redis.Task{}
	suid := strconv.Itoa(int(uid))
	key := strings.Join([]string{suid, tp}, ":")
	var tasks []*Task
	if !rdTask.CheckKey(key) {
		var all []*Task
		if err := DB.Where("uid = ? AND status = 0", uid).Find(&all).Error; err != nil {
			return 0, nil, err
		}
		if len(all) == 0 {
			return 0, nil, nil
		}
		tids := make([]uint, 0, len(all))
		for _, v := range all {
			tids = append(tids, v.ID)
		}
		rdTask.AddTids(key, tids)
	}
	total := rdTask.GetCard(key)
	if total == 0 {
		return 0, nil, nil
	}
	maxPage := int(math.Ceil(float64(total) / float64(pagesize)))
	pn := int(pagenum)
	if pn < 1 {
		pn = 1
	}
	if pn > maxPage {
		pn = maxPage
	}

	start := int64((pn - 1) * int(pagesize))
	end := start + int64(pagesize) - 1
	ids, err := rdTask.GetTids(key, start, end)
	if err != nil {
		return 0, nil, err
	}

	// 按 tid 读redis ，miss 回源 DB 并回填
	tasks = make([]*Task, 0, len(ids))
	for _, tid := range ids {
		tkey := strings.Join([]string{suid, "task", strconv.Itoa(int(tid))}, ":")
		if data, ok := rdTask.GetTask(tkey); ok && data != nil {
			tasks = append(tasks, &Task{
				Model: gorm.Model{
					ID:        data.ID,
					CreatedAt: data.CreatedAt,
					UpdatedAt: data.UpdatedAt,
				},
				Uid:     data.Uid,
				Title:   data.Title,
				Content: data.Content,
				Status:  data.Status,
				View:    data.View,
				EndTime: data.EndTime,
			})
			continue
		}

		var t Task
		if err := DB.Where("id = ?", tid).First(&t).Error; err != nil {
			continue
		}
		rdTask.AddTask(tkey, redis.TaskData{
			ID:        t.ID,
			Uid:       t.Uid,
			Title:     t.Title,
			Content:   t.Content,
			Status:    t.Status,
			View:      t.View,
			CreatedAt: t.CreatedAt,
			UpdatedAt: t.UpdatedAt,
			EndTime:   t.EndTime,
		})
		tasks = append(tasks, &t)
	}
	return total, tasks, nil

}

func CompleteTasks(uid uint64) (int, error) {
	var rdTask redis.Task
	var tasks []*Task
	suid := strconv.Itoa(int(uid))
	key1 := strings.Join([]string{suid, tp}, ":")
	key2 := strings.Join([]string{suid, tc}, ":")
	// [FIX-BATCH] UpdateColumn 不会把行数据填充进 tasks，导致下面的 for 循环空转；
	// 先查出受影响的任务再批量更新。
	// result := DB.Model(&tasks).Where("uid = ? AND status = 0", uid).UpdateColumn("status", 1)
	if err := DB.Where("uid = ? AND status = 0", uid).Find(&tasks).Error; err != nil {
		return 0, err
	}
	// [FIX-ENDTIME] 与单个 CompleteTask 保持一致：完成时同时写入 end_time
	// result := DB.Model(&Task{}).Where("uid = ? AND status = 0", uid).UpdateColumn("status", 1)
	now := time.Now()
	result := DB.Model(&Task{}).Where("uid = ? AND status = 0", uid).UpdateColumns(map[string]interface{}{
		"status":   1,
		"end_time": now,
	})
	rdTask.DelTask(key1)
	rdTask.DelTask(key2)

	for _, t := range tasks {
		key3 := strings.Join([]string{suid, "task", strconv.Itoa(int(t.ID))}, ":")
		// [FIX-ENDTIME] 详情缓存里有 status 和 end_time 两个字段要变，
		// 与单个 CompleteTask 一样直接删掉让下次读从 DB 重建，避免 end_time 残留旧值
		// if rdTask.CheckKey(key3) {
		// 	rdTask.UpdateStatus(key3, 1)
		// }
		rdTask.DelTask(key3)
	}

	return int(result.RowsAffected), result.Error
}

func PendTasks(uid uint64) (int, error) {
	var rdTask redis.Task
	var tasks []*Task
	suid := strconv.Itoa(int(uid))
	key1 := strings.Join([]string{suid, tp}, ":")
	key2 := strings.Join([]string{suid, tc}, ":")
	// [FIX-BATCH] 同上：先查出受影响的任务，再批量更新，保证后面能遍历到 tasks
	// result := DB.Model(&Task{}).Where("uid = ? AND status = 1", uid).UpdateColumn("status", 0)
	if err := DB.Where("uid = ? AND status = 1", uid).Find(&tasks).Error; err != nil {
		return 0, err
	}
	result := DB.Model(&Task{}).Where("uid = ? AND status = 1", uid).UpdateColumn("status", 0)
	rdTask.DelTask(key1)
	rdTask.DelTask(key2)

	for _, t := range tasks {
		key3 := strings.Join([]string{suid, "task", strconv.Itoa(int(t.ID))}, ":")
		if rdTask.CheckKey(key3) {
			rdTask.UpdateStatus(key3, 0)
		}
	}
	return int(result.RowsAffected), result.Error
}

func DeleteCompletedTasks(uid uint64) (int, error) {
	var rdTask redis.Task
	var tasks []*Task
	suid := strconv.Itoa(int(uid))
	key2 := strings.Join([]string{suid, tc}, ":")
	// [FIX-BATCH] 先查出待删除任务，再执行批量删除，才能拿到 tid 删详情缓存
	// result := DB.Model(&tasks).Where("uid = ? AND status = 1", uid).Delete(&Task{})
	if err := DB.Where("uid = ? AND status = 1", uid).Find(&tasks).Error; err != nil {
		return 0, err
	}
	result := DB.Where("uid = ? AND status = 1", uid).Delete(&Task{})
	rdTask.DelTask(key2)
	// [FIX-ALL] 删除任务后同步清理 uid:task:all 集合，否则 ListTasks 总数和分页会包含已删任务
	keyAll := strings.Join([]string{suid, ta}, ":")
	for _, t := range tasks {
		key3 := strings.Join([]string{suid, "task", strconv.Itoa(int(t.ID))}, ":")
		rdTask.DelTask(key3)
		rdTask.RemoveTid(keyAll, t.ID)
	}
	return int(result.RowsAffected), result.Error
}

func DeletePendingTasks(uid uint64) (int, error) {
	var rdTask redis.Task
	var tasks []*Task
	suid := strconv.Itoa(int(uid))
	key1 := strings.Join([]string{suid, tp}, ":")
	// [FIX-BATCH] 同上：先查出待删除任务，再执行批量删除
	// result := DB.Model(&tasks).Where("uid = ? AND status = 0", uid).Delete(&Task{})
	if err := DB.Where("uid = ? AND status = 0", uid).Find(&tasks).Error; err != nil {
		return 0, err
	}
	result := DB.Where("uid = ? AND status = 0", uid).Delete(&Task{})
	rdTask.DelTask(key1)
	// [FIX-ALL] 同上：同步清理 uid:task:all 集合
	keyAll := strings.Join([]string{suid, ta}, ":")
	for _, t := range tasks {
		key3 := strings.Join([]string{suid, "task", strconv.Itoa(int(t.ID))}, ":")
		rdTask.DelTask(key3)
		rdTask.RemoveTid(keyAll, t.ID)
	}
	return int(result.RowsAffected), result.Error
}

func ListSearchTasks(uid uint64, pagesize, pagenum int32, info string) ([]*Task, error) {
	var total int64
	var tasks []*Task

	info = "%" + info + "%"
	err := DB.Model(&Task{}).
		Where("uid = ? AND (title LIKE ? OR content LIKE ?)", uid, info, info).
		Count(&total).Error
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return nil, fmt.Errorf("no tasks")
	}
	pn := int(pagenum)
	if float64(pagenum) > math.Ceil(float64(total)/float64(pagesize)) {
		pn = int(math.Ceil(float64(total) / float64(pagesize)))
	}
	err = DB.Where("uid = ? AND (title LIKE ? OR content LIKE ?)", uid, info, info).
		Offset((pn - 1) * int(pagesize)).Limit(int(pagesize)).Find(&tasks).Error
	return tasks, err
}
