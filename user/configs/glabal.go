package configs

import (
	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

var (
	Conf *Configs
	DB   *gorm.DB
	Rdb  *redis.Client
)
