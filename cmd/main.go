package main

import (
	"log"
	"restapi/cmd/api"
	"restapi/config"
	"restapi/db"

	"github.com/go-sql-driver/mysql"
)

func main() {
	db, err := db.NewMySQLDB(mysql.Config{
		User: config.ENV.DBUser,
		Passwd: config.ENV.DBPassword,
		Addr: config.ENV.DBHost,
		DBName: config.ENV.DBName,
		AllowNativePasswords: true,
		Net: "tcp",
	})
	if  err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	server := api.NewAPIServer(":" + config.ENV.Port, db)

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}