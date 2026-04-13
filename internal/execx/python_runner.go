package execx

import (
	"context"
	"fmt"
	"os"
	"strings"

	"sshgui/internal/model"
)

func (r *Runner) RunPythonScript(ctx context.Context, host model.Host, scriptPath string, args ...string) (Result, error) {
	data, err := os.ReadFile(scriptPath)
	if err != nil {
		return Result{}, fmt.Errorf("read python script %s: %w", scriptPath, err)
	}

	command := "python3 -c " + singleQuote(string(data))
	if len(args) > 0 {
		command += " " + quoteArgs(args)
	}
	return r.Run(ctx, host, command)
}

func singleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}

func quoteArgs(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, singleQuote(arg))
	}
	return strings.Join(quoted, " ")
}
