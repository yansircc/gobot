package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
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
