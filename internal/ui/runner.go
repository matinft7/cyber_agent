package ui

import (
	"context"
	"log/slog"

	"cyber_agent/internal/agent"

	tea "github.com/charmbracelet/bubbletea"
	"google.golang.org/adk/v2/model"
	adkagent "google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"
)

type RunnerBridge struct {
	Runner	*runner.Runner
	Program	*tea.Program
}

func NewRunnerBridge(m model.LLM, p *tea.Program) (*RunnerBridge, error) {
	orchestrator, err := agent.NewOrchestrator(m)
	if err != nil {
		return nil, err
	}

	sessionSvc := session.InMemoryService()
	r, err := runner.New(runner.Config{
		AppName:		"CyberAgent",
		Agent:			orchestrator,
		SessionService:		sessionSvc,
		AutoCreateSession:	true,
	})
	if err != nil {
		return nil, err
	}

	return &RunnerBridge{
		Runner:		r,
		Program:	p,
	}, nil
}

type EventMsg struct {
	Event *session.Event
}

type ErrorMsg struct {
	Err error
}

type RunFinishedMsg struct{}

func (rb *RunnerBridge) RunAgent(prompt string, sessionID string) {
	go func() {
		ctx := context.Background()
		userID := "local_user"

		slog.Info("Starting runner.Run", "prompt", prompt)

		eventsIter := rb.Runner.Run(ctx, userID, sessionID, &genai.Content{
			Role:	"user",
			Parts: []*genai.Part{
				genai.NewPartFromText(prompt),
			},
		}, adkagent.RunConfig{
			StreamingMode: adkagent.StreamingModeNone,
		})

		for event, err := range eventsIter {
			slog.Info("Received event from runner", "err", err, "event", event)
			if err != nil {
				rb.Program.Send(ErrorMsg{Err: err})
				return
			}
			rb.Program.Send(EventMsg{Event: event})
		}

		slog.Info("Runner iteration completed")
		rb.Program.Send(RunFinishedMsg{})
	}()
}
