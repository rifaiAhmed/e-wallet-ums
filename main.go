package main

import (
	"ewallet-framework/cmd"
	"ewallet-framework/helpers"
)

func main() {
	// load config
	helpers.SetupConfig()

	// load logger
	helpers.SetupLogger()

	// load database
	// helpers.SetupMySQL()

	// run grpc
	go cmd.ServeGRPC()

	// run http
	cmd.ServeHttp()
}
