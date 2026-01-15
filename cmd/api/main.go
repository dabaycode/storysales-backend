package main

import "gitlab.com/softeamapps/storysdk-backend/internal/api"

// @title Backend API for StorySDK
// @version 1.0
// @description API Server for story sdk

// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	api.Run()
}
