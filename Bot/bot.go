package bot

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/bwmarrin/discordgo"
)

var BotToken string

func checkNilErr(e error) {
	if e != nil {
		log.Fatal(e)
	}
}

func Run() {
	// create sesh
	discord, err := discordgo.New("Bot " + BotToken)
	checkNilErr(err)

	DatabaseInit()
	CreateUser("tester", nil)
	GetAllUsers()

	discord.AddHandler(newMessage)

	err = discord.Open()
	checkNilErr(err)
	defer discord.Close()

	fmt.Println("Bot Running....")
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	<-c
}

func newMessage(discord *discordgo.Session, message *discordgo.MessageCreate) {
	fmt.Println(message.Content)
	if message.Author.ID == discord.State.User.ID {
		return
	}

	switch {
	case strings.Contains(message.Content, "!help"):
		discord.ChannelMessageSend(message.ChannelID, "hello")
	case strings.Contains(message.Content, "!ping"):
		discord.ChannelMessageSend(message.ChannelID, "pong")
	case strings.Contains(message.Content, "!users"):
		discord.ChannelMessageSend(message.ChannelID, GetAllUsers())
	case strings.Contains(message.Content, "!create"):
		CreateTransaction(message, discord)
	}
}

func CreateTransaction(msg *discordgo.MessageCreate, session *discordgo.Session) {
	segments := strings.Split(msg.Content, " ")
	switch len(segments) {
	case 1:
		session.ChannelMessageSend(msg.ChannelID, "!create <Transaction Name> <Amount Number> <Recipients....>")
		return
	case 2:
		session.ChannelMessageSend(msg.ChannelID, "!create "+segments[1]+" <Amount Number> <Recipients....>")
		return
	case 3:
		session.ChannelMessageSend(msg.ChannelID, "!create "+segments[1]+" "+segments[2]+" <Recipients....>")
		return
	}

	owner := GetUser(msg.Author.ID)
	var recipients []UserStruct
	for i := 3; i < len(segments); i++ {

	}
}
