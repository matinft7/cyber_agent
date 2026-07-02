package agent

import (
	"fmt"

	"cyber_agent/internal/tools"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	adktool "google.golang.org/adk/v2/tool"
)

func NewOrchestrator(m model.LLM) (agent.Agent, error) {

	safeExecTool, err := tools.NewCommandExecutorTool()
	if err != nil {
		return nil, fmt.Errorf("failed to create CommandExecutorTool: %w", err)
	}

	secureReaderTool, err := tools.NewFileReaderTool()
	if err != nil {
		return nil, fmt.Errorf("failed to create FileReaderTool: %w", err)
	}

	sharedTools := []adktool.Tool{safeExecTool, secureReaderTool}

	netAgent, err := createNetworkSecurityAgent(m, sharedTools)
	if err != nil {
		return nil, fmt.Errorf("failed to create NetworkSecurityAgent: %w", err)
	}

	sysAgent, err := createSystemAuditAgent(m, sharedTools)
	if err != nil {
		return nil, fmt.Errorf("failed to create SystemAuditAgent: %w", err)
	}

	logAgent, err := createLogAnalyzerAgent(m, sharedTools)
	if err != nil {
		return nil, fmt.Errorf("failed to create LogAnalyzerAgent: %w", err)
	}

	subAgents := []agent.Agent{netAgent, sysAgent, logAgent}

	cfg := llmagent.Config{
		Name:		"OrchestratorAgent",
		Description:	"The main coordinator for security auditing tasks.",
		Instruction:	"You are the primary Orchestrator Agent for a Server Security Auditing CLI tool. Break down the user's request, delegate tasks to your specialized sub-agents (NetworkSecurityAgent, SystemAuditAgent, LogAnalyzerAgent), aggregate their findings, and present a final, structured Markdown report to the user.",
		Model:		m,
		SubAgents:	subAgents,
	}

	return llmagent.New(cfg)
}
