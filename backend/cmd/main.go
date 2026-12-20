package main

import (
	"github.com/Zyprush18/Scorely/config"
	"github.com/Zyprush18/Scorely/routes"
)

// @title           Scorely API
// @version         1.0
// @description     REST API ujian sekolah (Scorely).
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	config.Configfunc()
	redisClient := config.ConnectRedis()
	defer redisClient.Close()
	routes.RunApp(redisClient)
}
