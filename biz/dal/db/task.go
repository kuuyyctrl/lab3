package db

import (
	"fmt"
	"math"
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

func CreateTask(uid uint64, title, content string) (*Task, error) {
	var ct_task Task
	ct_task = Task{
		Uid:     uint(uid),
		Title:   title,
		Content: content,
	}
	err := DB.Create(&ct_task).Error

	return &ct_task, err
}

func ShowTask(uid uint64, id uint64) (*Task, error) {
	var task Task
	err := DB.Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	if task.Uid != uint(uid) {
		return nil, fmt.Errorf("no permission")
	}

	task.View++ // 仅同步内存副本，保证本次响应返回的是最新值
	DB.Model(&task).UpdateColumn("view", gorm.Expr("view + 1"))
	return &task, nil
}

func CompleteTask(uid uint64, id uint64) (*Task, error) {
	var task Task
	err := DB.Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	if task.Uid != uint(uid) {
		return nil, fmt.Errorf("no permission")
	}
	DB.Model(&task).UpdateColumn("status", 1)
	DB.Model(&task).UpdateColumn("end_time", time.Now())
	return &task, nil
}

func PendingTask(uid uint64, id uint64) (*Task, error) {
	var task Task
	err := DB.Where("id = ?", id).First(&task).Error
	if err != nil {
		return nil, err
	}
	if task.Uid != uint(uid) {
		return nil, fmt.Errorf("no permission")
	}
	DB.Model(&task).UpdateColumn("status", 0)
	return &task, nil
}

func DeleteTask(uid uint64, id uint64) error {
	var task Task
	err := DB.Model(&task).Where("id = ?", id).First(&task).Error
	if err != nil {
		return err
	}
	if task.Uid != uint(uid) {
		return fmt.Errorf("no permission")
	}
	err = DB.Delete(&task).Error
	return err
}

func ListTasks(uid uint64, pagesize, pagenum int32) ([]*Task, error) {
	var total int64
	var tasks []*Task
	err := DB.Model(&Task{}).Where("uid = ?", uid).Count(&total).Error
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
	err = DB.Where("uid = ?", uid).Offset((pn - 1) * int(pagesize)).Limit(int(pagesize)).Find(&tasks).Error
	return tasks, err
}

func ListCompletedTasks(uid uint64, pagesize, pagenum int32) ([]*Task, error) {
	var total int64
	var tasks []*Task
	err := DB.Model(&Task{}).Where("uid = ? AND status = 1", uid).Count(&total).Error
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
	err = DB.Where("uid = ?", uid).Where("status = ?", 1).Offset((pn - 1) * int(pagesize)).Limit(int(pagesize)).Find(&tasks).Error
	return tasks, err
}

func ListPendingTasks(uid uint64, pagesize, pagenum int32) ([]*Task, error) {
	var total int64
	var tasks []*Task
	err := DB.Model(&Task{}).Where("uid = ? AND status = 0", uid).Count(&total).Error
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
	err = DB.Where("uid = ?", uid).Where("status = ?", 0).Offset((pn - 1) * int(pagesize)).Limit(int(pagesize)).Find(&tasks).Error
	return tasks, err
}

func CompleteTasks(uid uint64) (int, error) {
	result := DB.Model(&Task{}).Where("uid = ? AND status = 0", uid).UpdateColumn("status", 1)
	return int(result.RowsAffected), result.Error
}

func PendTasks(uid uint64) (int, error) {
	result := DB.Model(&Task{}).Where("uid = ? AND status = 1", uid).UpdateColumn("status", 0)
	return int(result.RowsAffected), result.Error
}

func DeleteCompletedTasks(uid uint64) (int, error) {
	result := DB.Model(&Task{}).Where("uid = ? AND status = 1", uid).Delete(&Task{})
	return int(result.RowsAffected), result.Error
}

func DeletePendingTasks(uid uint64) (int, error) {
	result := DB.Model(&Task{}).Where("uid = ? AND status = 0", uid).Delete(&Task{})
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
