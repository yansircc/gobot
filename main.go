package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"sync"
	"time"

	"gopkg.in/telebot.v4"
)

func main() {
	workspace := flag.String("workspace", ".", "path to agent workspace")
	sessionID := flag.String("session", "", "session ID (default: generate new)")
	channel := flag.String("channel", "cli", "channel type: cli or telegram")
	flag.Parse()

	cfg, err := LoadConfig(*workspace)
	if err != nil {
		log.Fatal(err)
	}

	store, err := OpenStore(filepath.Join(*workspace, "data", "store.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	switch *channel {
	case "cli":
		runCLI(cfg, store, *sessionID)
	case "telegram":
		runTelegram(cfg, store)
	default:
		log.Fatalf("unknown channel: %s (use cli or telegram)", *channel)
	}
}

// runCLI 启动 CLI 模式（原有逻辑）
func runCLI(cfg *Config, store *Store, sessionID string) {
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	agent := &Agent{
		Config:    cfg,
		Store:     store,
		Channel:   NewCLIChannel(),
		SessionID: sessionID,
	}

	if err := agent.Run(); err != nil {
		if errors.Is(err, io.EOF) {
			fmt.Println("\nBye!")
			return
		}
		log.Fatal(err)
	}
}

// runTelegram 启动 Telegram Bot 模式
func runTelegram(cfg *Config, store *Store) {
	if cfg.Telegram.Token == "" {
		log.Fatal("telegram token is required (set TELEGRAM_BOT_TOKEN or config.toml [telegram] token)")
	}

	bot, err := telebot.NewBot(telebot.Settings{
		Token:  cfg.Telegram.Token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	})
	if err != nil {
		log.Fatalf("create telegram bot: %v", err)
	}

	var sessions sync.Map // chatID (int64) → *TelegramChannel

	bot.Handle(telebot.OnText, func(c telebot.Context) error {
		chatID := c.Chat().ID
		text := c.Text()

		val, loaded := sessions.Load(chatID)
		if !loaded {
			// 新用户，创建 channel 并启动 agent goroutine
			ch := NewTelegramChannel(bot, chatID)
			sessions.Store(chatID, ch)
			sid := fmt.Sprintf("tg-%d", chatID)
			go func() {
				agent := &Agent{
					Config:    cfg,
					Store:     store,
					Channel:   ch,
					SessionID: sid,
				}
				if err := agent.Run(); err != nil && !errors.Is(err, io.EOF) {
					log.Printf("[tg-%d] agent error: %v", chatID, err)
				}
				sessions.Delete(chatID)
			}()
			val = ch
		}

		ch := val.(*TelegramChannel)

		// 处理 /reset 命令
		if text == "/reset" {
			close(ch.inbox) // 终止当前 agent goroutine
			sessions.Delete(chatID)
			// 创建新 channel 和新 session
			newCh := NewTelegramChannel(bot, chatID)
			sessions.Store(chatID, newCh)
			sid := fmt.Sprintf("tg-%d-%d", chatID, time.Now().Unix())
			go func() {
				agent := &Agent{
					Config:    cfg,
					Store:     store,
					Channel:   newCh,
					SessionID: sid,
				}
				if err := agent.Run(); err != nil && !errors.Is(err, io.EOF) {
					log.Printf("[tg-%d] agent error: %v", chatID, err)
				}
				sessions.Delete(chatID)
			}()
			newCh.inbox <- "你好，我是新的对话，之前的上下文已清除。"
			return nil
		}

		ch.inbox <- text
		return nil
	})

	log.Printf("gobot telegram bot started (workspace=%s)", cfg.Workspace)
	bot.Start()
}

func generateSessionID() string {
	return time.Now().Format("20060102-150405")
}
