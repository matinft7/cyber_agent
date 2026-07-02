package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"path/filepath"

	"cyber_agent/internal/tools"
	"cyber_agent/internal/ui"

	tea "github.com/charmbracelet/bubbletea"
	"google.golang.org/adk/v2/model/gemini"
	"google.golang.org/genai"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get user home dir: %v", err)
	}

	logDir := filepath.Join(home, ".cyber_agent")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	logPath := filepath.Join(logDir, "audit.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return fmt.Errorf("failed to open audit.log: %v", err)
	}
	defer f.Close()
	logger := slog.New(slog.NewJSONHandler(f, nil))
	slog.SetDefault(logger)

	ctx := context.Background()
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("please set GEMINI_API_KEY environment variable")
	}

	m, err := gemini.NewModel(ctx, "gemini-2.5-flash", &genai.ClientConfig{APIKey: apiKey})
	if err != nil {
		return fmt.Errorf("failed to create gemini model: %v", err)
	}

	bridge, err := ui.NewRunnerBridge(m, nil)
	if err != nil {
		return fmt.Errorf("failed to create runner bridge: %v", err)
	}

	appModel := ui.NewModel(bridge)

	p := tea.NewProgram(appModel, tea.WithAltScreen(), tea.WithMouseCellMotion())
	bridge.Program = p

	tools.RequestApproval = func(toolName string, args map[string]any) bool {
		replyChan := make(chan bool)
		p.Send(ui.ConfirmationReqMsg{
			ToolName:  toolName,
			Args:      args,
			ReplyChan: replyChan,
		})

		return <-replyChan
	}

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running program: %v", err)
	}

	return nil
}
