package dal

import (
	"lab3/biz/dal/db"
	"lab3/biz/mw/redis"
)

func Init() {
	db.Init()
	redis.Init()
}
