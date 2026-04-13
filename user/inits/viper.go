package inits

import (
	"fmt"
	"github.com/spf13/viper"
	"zgw/ks/chat_room/user/configs"
)

func ViperInit() {
	viper.SetConfigFile("../user/configs/dev.yaml")
	viper.ReadInConfig()
	viper.Unmarshal(&configs.Conf)
	fmt.Println("动态配置文件加载", configs.Conf)
}
