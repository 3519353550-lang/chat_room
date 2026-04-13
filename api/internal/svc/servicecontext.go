// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"zgw/ks/chat_room/api/internal/config"
	"zgw/ks/chat_room/api/internal/middleware"
	"zgw/ks/chat_room/user/usersclient"
)

type ServiceContext struct {
	Config   config.Config
	AuthType rest.Middleware
	UserRpc  usersclient.Users
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:   c,
		AuthType: middleware.NewAuthTypeMiddleware().Handle,
		UserRpc:  usersclient.NewUsers(zrpc.MustNewClient(c.UserRpc)),
	}
}
