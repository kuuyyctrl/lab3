package jwt

import (
	"context"
	"lab3/biz/model/userService/user"
	service "lab3/biz/service/user"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/hertz-contrib/jwt"
)

var (
	JwtMiddleware *jwt.HertzJWTMiddleware
	identity      = "uid"
)

func Init() {
	JwtMiddleware, _ = jwt.New(&jwt.HertzJWTMiddleware{
		Timeout:     2 * time.Hour,
		MaxRefresh:  7 * 24 * time.Hour,
		Key:         []byte("lab3"),
		TokenLookup: "header: Authorization",
		IdentityKey: identity,
		Authenticator: func(ctx context.Context, c *app.RequestContext) (interface{}, error) {
			var UserLogin user.UserLoginRequest
			err := c.BindAndValidate(&UserLogin)
			if err != nil {
				return nil, err
			}
			userService := service.NewUserService(ctx, c)

			uid, err := userService.Login(&UserLogin)
			if err != nil {
				return nil, err
			}
			c.Set(identity, uid)
			return uid, nil
		},

		PayloadFunc: func(data interface{}) jwt.MapClaims {
			uid, ok := data.(uint)
			if ok {
				return jwt.MapClaims{
					identity: uid,
				}
			}
			return jwt.MapClaims{}
		},
		LoginResponse: func(ctx context.Context, c *app.RequestContext, code int, token string, expire time.Time) {
			c.Set("token", token)
		},
		Authorizator: func(data interface{}, ctx context.Context, c *app.RequestContext) bool {
			if v, ok := data.(float64); ok {
				uid := uint64(v)
				c.Set("current_uid", uid)
				hlog.CtxInfof(ctx, "Token is verified clientIP: "+c.ClientIP())
				return true
			}
			return false
		},

		// Validation failed, build the message
		HTTPStatusMessageFunc: func(e error, ctx context.Context, c *app.RequestContext) string {
			return e.Error()
		},

		Unauthorized: func(ctx context.Context, c *app.RequestContext, code int, message string) {
			c.JSON(consts.StatusOK, utils.H{
				"code":    10001,
				"message": message,
			})
		},
	})
}
