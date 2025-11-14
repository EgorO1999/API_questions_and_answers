package main

import (
	"API_QA/db"
	"API_QA/server"
)

func main() {
	db.RunMigrations()
	dataBase := db.ConnectGORM()
	server.Init(dataBase)
	server.InitRoutes()
	server.Run()
}
