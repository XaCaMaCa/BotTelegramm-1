package main

import (
	"flag"
	"log"
	"os"

	"my_BotManan/clients/telegram"
	event_consumer "my_BotManan/consumer/event-consumer"
	"my_BotManan/storage/files"
)

const (
	tgBotHost   = "api.telegram.org"
	storagePath = "./files_storage"
	batchSize   = 100
)

func main() {
	token := mustToken()
	storagePath := mustStoragePath()

	// Инициализация клиента Telegram
	tgClient := telegram.NewClient(tgBotHost, token)

	// Инициализация файлового хранилища
	fileStorage := files.New(storagePath)

	// Инициализация процессора событий
	eventsProcessor := telegram.NewProcessor(&tgClient, fileStorage)
	log.Println("бот запущен...")

	consumer := event_consumer.NewConsumer(eventsProcessor, batchSize, eventsProcessor)
	if err := consumer.Start(); err != nil {
		log.Fatal("ошибка при запуске обработчика событий:", err)
	}

}

func mustToken() string {
	token := flag.String(
		"tg-bot-token",
		"",
		"токен для доступа к telegram bot",
	)
	flag.Parse()

	if *token == "" {
		// Пробуем получить из переменной окружения
		if token := os.Getenv("BOT_TOKEN"); token != "" {
			return token
		}
		log.Fatal("токен не указан. Используйте флаг -tg-bot-token или переменную окружения BOT_TOKEN")
	}
	return *token
}

func mustStoragePath() string {
	path := flag.String(
		"storage-path",
		storagePath,
		"путь к директории для хранения файлов",
	)
	flag.Parse()

	return *path
}
