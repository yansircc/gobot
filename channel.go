package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"gopkg.in/telebot.v4"
)

// CLIChannel 通过 stdin/stdout 与用户交互
type CLIChannel struct {
	scanner *bufio.Scanner
}

// NewCLIChannel 创建 CLI 渠道
func NewCLIChannel() *CLIChannel {
	return &CLIChannel{scanner: bufio.NewScanner(os.Stdin)}
}

// Read 从 stdin 读取一行用户输入
func (c *CLIChannel) Read() (string, error) {
	fmt.Print("> ")
	if !c.scanner.Scan() {
		if err := c.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return c.scanner.Text(), nil
}

// Write 输出文本到 stdout
func (c *CLIChannel) Write(text string) error {
	fmt.Println(text)
	return nil
}

// TelegramChannel 通过 Telegram Bot API 与单个用户交互
// 每个用户（chatID）拥有独立的 TelegramChannel 实例
type TelegramChannel struct {
	bot    *telebot.Bot
	chatID int64
	inbox  chan string // Telegram handler → Read()
}

// NewTelegramChannel 创建 Telegram 渠道
func NewTelegramChannel(bot *telebot.Bot, chatID int64) *TelegramChannel {
	return &TelegramChannel{
		bot:    bot,
		chatID: chatID,
		inbox:  make(chan string, 8),
	}
}

// Read 阻塞等待 Telegram 用户消息
func (c *TelegramChannel) Read() (string, error) {
	msg, ok := <-c.inbox
	if !ok {
		return "", io.EOF
	}
	return msg, nil
}

// Write 发送文本消息到 Telegram 用户
func (c *TelegramChannel) Write(text string) error {
	if text == "" {
		return nil
	}
	// Telegram 单条消息限制 4096 字符，超长自动分片
	const maxLen = 4096
	for len(text) > maxLen {
		if _, err := c.bot.Send(&telebot.Chat{ID: c.chatID}, text[:maxLen]); err != nil {
			return fmt.Errorf("telegram send: %w", err)
		}
		text = text[maxLen:]
	}
	if _, err := c.bot.Send(&telebot.Chat{ID: c.chatID}, text); err != nil {
		return fmt.Errorf("telegram send: %w", err)
	}
	return nil
}
