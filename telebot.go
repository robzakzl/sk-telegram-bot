package main

import (
	"os"

	tele "gopkg.in/telebot.v4"
)

func makeBot() (*tele.Bot, error) {
	pref := tele.Settings{
		Token:   os.Getenv("SK_TELEGRAM_BOT_TOKEN"),
		Verbose: true,
	}

	bot, err := tele.NewBot(pref)
	return bot, err
}
