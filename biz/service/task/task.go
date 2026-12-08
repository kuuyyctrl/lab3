package service

import (
	"context"
	"lab3/biz/dal/db"
	"lab3/biz/model/common"
	"lab3/biz/model/taskService/task"
	util "lab3/pkg/utils"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
)

type Task struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewTaskService(ctx context.Context, c *app.RequestContext) *Task {
	return &Task{
		ctx: ctx,
		c:   c,
	}
}

func (t *Task) Create(req *task.CreateTaskRequest) (*common.Task, error) {
	current_uid := t.c.GetUint64("current_uid")
	title := req.Title
	content := req.Content
	dbtask, err := db.CreateTask(current_uid, title, content)
	if err != nil {
		return nil, err
	}

	return util.BuildTask(dbtask), nil
}

func (t *Task) Show(req *task.TaskIdRequest) (*common.Task, error) {
	var id uint64
	id, _ = strconv.ParseUint(t.c.Param("id"), 10, 64)
	current_uid := t.c.GetUint64("current_uid")
	dbtask, err := db.ShowTask(current_uid, id)
	if err != nil {
		return nil, err
	}
	return util.BuildTask(dbtask), nil
}

func (t *Task) Complete(req *task.TaskIdRequest) (*common.Task, error) {
	var id uint64
	id, _ = strconv.ParseUint(t.c.Param("id"), 10, 64)
	current_uid := t.c.GetUint64("current_uid")
	dbtask, err := db.CompleteTask(current_uid, id)
	if err != nil {
		return nil, err
	}
	return util.BuildTask(dbtask), nil
}

func (t *Task) Pending(req *task.TaskIdRequest) (*common.Task, error) {
	var id uint64
	id, _ = strconv.ParseUint(t.c.Param("id"), 10, 64)
	current_uid := t.c.GetUint64("current_uid")
	dbtask, err := db.PendingTask(current_uid, id)
	if err != nil {
		return nil, err
	}
	return util.BuildTask(dbtask), nil
}

func (t *Task) Delete(req *task.TaskIdRequest) error {
	var id uint64
	id, _ = strconv.ParseUint(t.c.Param("id"), 10, 64)
	current_uid := t.c.GetUint64("current_uid")
	err := db.DeleteTask(current_uid, id)
	return err
}

func (t *Task) List(req *task.ListTaskRequest) ([]*common.Task, error) {
	pagenum, pagesize := util.PageFormat(req.PageNum, req.PageSize)
	current_uid := t.c.GetUint64("current_uid")
	dbTasks, err := db.ListTasks(current_uid, pagesize, pagenum)
	if err != nil {
		return nil, err
	}
	return util.BuildTasks(dbTasks), nil
}

func (t *Task) ListCompleted(req *task.ListTaskRequest) ([]*common.Task, error) {
	pagenum, pagesize := util.PageFormat(req.PageNum, req.PageSize)
	current_uid := t.c.GetUint64("current_uid")
	dbTasks, err := db.ListCompletedTasks(current_uid, pagesize, pagenum)
	if err != nil {
		return nil, err
	}
	return util.BuildTasks(dbTasks), nil
}

func (t *Task) ListPending(req *task.ListTaskRequest) ([]*common.Task, error) {
	pagenum, pagesize := util.PageFormat(req.PageNum, req.PageSize)
	current_uid := t.c.GetUint64("current_uid")
	dbTasks, err := db.ListPendingTasks(current_uid, pagesize, pagenum)
	if err != nil {
		return nil, err
	}
	return util.BuildTasks(dbTasks), nil
}

func (t *Task) CompleteAll(req *task.ListTaskRequest) (int, error) {
	current_uid := t.c.GetUint64("current_uid")
	total, err := db.CompleteTasks(current_uid)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (t *Task) PendAll(req *task.ListTaskRequest) (int, error) {
	current_uid := t.c.GetUint64("current_uid")
	total, err := db.PendTasks(current_uid)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (t *Task) DeleteCompletedTasks(req *task.ListTaskRequest) (int, error) {
	current_uid := t.c.GetUint64("current_uid")
	total, err := db.DeleteCompletedTasks(current_uid)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (t *Task) DeletePendingTasks(req *task.ListTaskRequest) (int, error) {
	current_uid := t.c.GetUint64("current_uid")
	total, err := db.DeletePendingTasks(current_uid)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func (t *Task) Search(req *task.SearchTaskRequest) ([]*common.Task, error) {
	pagenum, pagesize := util.PageFormat(req.PageNum, req.PageSize)
	current_uid := t.c.GetUint64("current_uid")
	dbTasks, err := db.ListSearchTasks(current_uid, pagesize, pagenum, req.Info)
	if err != nil {
		return nil, err
	}
	return util.BuildTasks(dbTasks), nil
}
