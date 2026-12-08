package service

import (
	"context"
	"fmt"
	"lab3/biz/dal/db"
	"lab3/biz/model/userService/user"
	"lab3/pkg/utils"

	"github.com/cloudwego/hertz/pkg/app"
)

type UserService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewUserService(ctx context.Context, c *app.RequestContext) *UserService {
	return &UserService{ctx: ctx, c: c}
}

func (*UserService) Register(req *user.UserRegisterRequest) (uid uint, err error) {
	exit, err := db.QueryUserByUsername(req.Username)
	if err != nil {
		return 0, err
	}
	if *exit != (db.User{}) {
		return 0, fmt.Errorf("用户已存在")
	}
	password, err := utils.SetPassword(req.Password)
	if err != nil {
		return 0, err
	}
	uid, err = db.CreatUser(req.Username, password)
	if err != nil {
		return 0, err
	}
	return uid, nil
}

func (*UserService) Login(req *user.UserLoginRequest) (uid uint, err error) {
	exit, err := db.QueryUserByUsername(req.Username)
	if err != nil {
		return 0, err
	}

	if exit.ID == 0 {
		return 0, fmt.Errorf("用户名或密码错误")
	}

	ok := utils.CheckPassword(exit, req.Password)
	if ok {
		return exit.ID, nil
	}
	return 0, fmt.Errorf("用户名或密码错误")
}
