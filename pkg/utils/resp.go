package utils

import (
	"lab3/biz/dal/db"
	"lab3/biz/model/common"
)

type ErrResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func BuildErrResp(err error) *ErrResp {
	return &ErrResp{
		Status:  400,
		Message: err.Error(),
	}
}

func BuildTask(dbTask *db.Task) *common.Task {
	var task common.Task
	// [FIX-ZERO] Status/View 在 proto 中声明为 optional，生成的是指针字段；
	// 显式取地址赋值后，即使值为 0 也会出现在 JSON 响应中（不再被 omitempty 省略）。
	status := int32(dbTask.Status)
	view := uint32(dbTask.View)
	task = common.Task{
		Id:        uint64(dbTask.ID),
		Title:     dbTask.Title,
		Content:   dbTask.Content,
		Status:    &status,
		View:      &view,
		StartTime: (dbTask.CreatedAt).Format("2006-01-02 15:04:05"),
		EndTime:   (dbTask.EndTime).Format("2006-01-02 15:04:05"),
	}
	return &task
}

func BuildTasks(dbTasks []*db.Task) []*common.Task {
	var tasks []*common.Task
	for _, dbTask := range dbTasks {
		status := int32(dbTask.Status)
		view := uint32(dbTask.View)
		task := common.Task{
			Id:        uint64(dbTask.ID),
			Title:     dbTask.Title,
			Content:   dbTask.Content,
			Status:    &status,
			View:      &view,
			StartTime: (dbTask.CreatedAt).Format("2006-01-02 15:04:05"),
			EndTime:   (dbTask.EndTime).Format("2006-01-02 15:04:05"),
		}
		tasks = append(tasks, &task)
	}
	return tasks
}
