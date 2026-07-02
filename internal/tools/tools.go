package tools

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/shlex"
	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
)

var RequestApproval func(toolName string, args map[string]any) bool

var allowedCommands = map[string]bool{
	"netstat":	true,
	"ss":		true,
	"ps":		true,
	"id":		true,
	"ufw":		true,
	"ls":		true,
	"cat":		true,
	"grep":		true,
}

var allowedDirs = []string{
	"/etc/ssh/",
	"/var/log/",
	"/etc/ufw/",
}

type CommandArgs struct {
	Command	string	`json:"command"`

	Args	string	`json:"args"`
}

func commandExecutor(ctx agent.Context, args CommandArgs) (string, error) {
	cmdName := strings.TrimSpace(args.Command)
	if !allowedCommands[cmdName] {
		return "", fmt.Errorf("security violation: command '%s' is not whitelisted", cmdName)
	}

	if RequestApproval != nil {
		if !RequestApproval("CommandExecutor", map[string]any{"command": cmdName, "args": args.Args}) {
			return "", errors.New("execution denied by user")
		}
	}

	var cmdArgs []string
	if strings.TrimSpace(args.Args) != "" {
		var err error
		cmdArgs, err = shlex.Split(args.Args)
		if err != nil {
			return "", fmt.Errorf("failed to parse command arguments: %v", err)
		}
	}

	cmd := exec.CommandContext(ctx, cmdName, cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("command execution failed: %v, output: %s", err, string(out))
	}

	return string(out), nil
}

type FileReaderArgs struct {
	Path string `json:"path"`
}

func fileReader(ctx agent.Context, args FileReaderArgs) (string, error) {
	cleanPath := filepath.Clean(args.Path)

	isAllowed := false
	for _, dir := range allowedDirs {
		if strings.HasPrefix(cleanPath, dir) {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		return "", fmt.Errorf("security violation: access to path '%s' is denied", cleanPath)
	}

	if RequestApproval != nil {
		if !RequestApproval("FileReader", map[string]any{"path": cleanPath}) {
			return "", errors.New("file read denied by user")
		}
	}

	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %v", err)
	}

	return string(data), nil
}

func NewCommandExecutorTool() (tool.Tool, error) {
	cfg := functiontool.Config{
		Name:			"CommandExecutor",
		Description:		"Executes a local shell command. Only explicitly whitelisted commands are allowed: netstat, ss, ps, id, ufw, ls, cat, grep.",
		RequireConfirmation:	false,
	}
	return functiontool.New(cfg, commandExecutor)
}

func NewFileReaderTool() (tool.Tool, error) {
	cfg := functiontool.Config{
		Name:			"FileReader",
		Description:		"Reads the content of local files. Access is strictly restricted to allowed directories: /etc/ssh/, /var/log/, /etc/ufw/.",
		RequireConfirmation:	false,
	}
	return functiontool.New(cfg, fileReader)
}
