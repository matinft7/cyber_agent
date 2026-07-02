package agent

import (
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	adktool "google.golang.org/adk/v2/tool"
)

func createNetworkSecurityAgent(m model.LLM, ts []adktool.Tool) (agent.Agent, error) {
	cfg := llmagent.Config{
		Name:		"NetworkSecurityAgent",
		Description:	"Audits open ports, listening services, and firewall rules on the local host.",
		Instruction:	"You are the Network Security Agent. Your job is to analyze network configurations and listening ports. Use your tools to run commands like 'netstat', 'ss', or 'ufw'. Report back to the orchestrator with any potential vulnerabilities or misconfigurations.",
		Model:		m,
		Tools:		ts,
	}
	return llmagent.New(cfg)
}

func createSystemAuditAgent(m model.LLM, ts []adktool.Tool) (agent.Agent, error) {
	cfg := llmagent.Config{
		Name:		"SystemAuditAgent",
		Description:	"Analyzes system configurations (e.g., /etc/ssh/sshd_config, user privileges).",
		Instruction:	"You are the System Audit Agent. Your job is to audit local system files for security misconfigurations. Use your tools to read files like /etc/ssh/sshd_config or run commands like 'id'. Report back to the orchestrator with a summary of findings.",
		Model:		m,
		Tools:		ts,
	}
	return llmagent.New(cfg)
}

func createLogAnalyzerAgent(m model.LLM, ts []adktool.Tool) (agent.Agent, error) {
	cfg := llmagent.Config{
		Name:		"LogAnalyzerAgent",
		Description:	"Scans local authentication logs (e.g., /var/log/auth.log) for anomalies.",
		Instruction:	"You are the Log Analyzer Agent. Your job is to parse and analyze local log files. Read logs like /var/log/auth.log and look for brute-force attempts or unauthorized access. Report your findings to the orchestrator.",
		Model:		m,
		Tools:		ts,
	}
	return llmagent.New(cfg)
}
