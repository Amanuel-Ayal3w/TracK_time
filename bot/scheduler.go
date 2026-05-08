package main

import (
	"database/sql"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/robfig/cron/v3"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	_ = godotenv.Load()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
	if chatIDStr == "" {
		log.Fatal("TELEGRAM_CHAT_ID environment variable is required")
	}

	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		log.Fatalf("Invalid TELEGRAM_CHAT_ID: %v", err)
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Bot connected to database")

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatalf("Failed to create Telegram bot: %v", err)
	}
	log.Printf("Authorized on Telegram as %s", bot.Self.UserName)

	reportCron := os.Getenv("REPORT_CRON")
	if reportCron == "" {
		reportCron = "0 21 * * *"
	}

	c := cron.New()
	_, err = c.AddFunc(reportCron, func() {
		log.Println("Running daily report...")
		sendDailyReport(db, bot, chatID)
	})
	if err != nil {
		log.Fatalf("Failed to schedule cron job: %v", err)
	}

	c.Start()
	log.Printf("Bot started. Report scheduled with cron: %s", reportCron)

	select {}
}

func sendDailyReport(db *sql.DB, bot *tgbotapi.BotAPI, chatID int64) {
	summaries, err := getTodaySummaries(db)
	if err != nil {
		log.Printf("Failed to get summaries: %v", err)
		return
	}

	message := formatDailyReport(summaries)

	msg := tgbotapi.NewMessage(chatID, message)
	msg.ParseMode = "Markdown"

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Failed to send Telegram message: %v", err)
		return
	}

	log.Println("Daily report sent successfully")
}
