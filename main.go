package main

import (
	"os"

	bot "github.com/charliemort/housebot/Bot"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load(".env")
	bot.BotToken = os.Getenv("DISCORD_TOKEN")
	bot.Run()
}
