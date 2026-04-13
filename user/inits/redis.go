package inits

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"zgw/ks/chat_room/user/configs"
)

var ctx = context.Background()

func RedisInit() {
	RC := configs.Conf.Redis
	Addr := fmt.Sprintf("%s:%d", RC.Host, RC.Port)
	configs.Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: RC.Password, // no password set
		DB:       RC.Database, // use default DB
	})

	if err = configs.Rdb.Ping(ctx).Err(); err != nil {
		panic(err)
		return
	}
	fmt.Println("redis连接成功")

}
