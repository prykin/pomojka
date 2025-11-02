package metadata

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type BatchExtractor struct{}

func (b *BatchExtractor) Supports(file *os.File) bool {
	ext := strings.ToLower(filepath.Ext(file.Name()))
	return ext == ".bat" || ext == ".cmd"
}

func (b *BatchExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type":   "application/x-bat",
		"script_type": "batch",
		"shell":       "cmd.exe",
	}

	scanner := bufio.NewScanner(file)
	content := ""
	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}

	commandRegex := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*`)
	commands := commandRegex.FindAllString(content, -1)
	meta["command_count"] = len(commands)

	varRegex := regexp.MustCompile(`%[^%]+%`)
	varCount := len(varRegex.FindAllString(content, -1))
	meta["variable_count"] = varCount

	meta["has_goto"] = strings.Contains(content, "goto ")
	meta["has_call"] = strings.Contains(content, "call ")
	meta["has_if"] = strings.Contains(content, "if ")
	meta["has_for"] = strings.Contains(content, "for ")
	meta["has_echo"] = strings.Contains(content, "echo ")
	meta["has_rem"] = strings.Contains(content, "rem ")

	labelRegex := regexp.MustCompile(`^:\w+`)
	labelCount := len(labelRegex.FindAllString(content, -1))
	meta["label_count"] = labelCount

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}

type ShellExtractor struct{}

func (s *ShellExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".sh"
}

func (s *ShellExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type":   "application/x-shellscript",
		"script_type": "shell",
	}

	scanner := bufio.NewScanner(file)
	content := ""
	shebang := ""

	if scanner.Scan() {
		firstLine := scanner.Text()
		content += firstLine + "\n"
		if strings.HasPrefix(firstLine, "#!") {
			shebang = firstLine
		}
	}

	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}

	if strings.Contains(shebang, "bash") {
		meta["shell"] = "bash"
	} else if strings.Contains(shebang, "zsh") {
		meta["shell"] = "zsh"
	} else if strings.Contains(shebang, "sh") {
		meta["shell"] = "sh"
	} else {
		meta["shell"] = "unknown"
	}

	functionRegex := regexp.MustCompile(`^\s*\w+\s*\(\)\s*\{`)
	functionCount := len(functionRegex.FindAllString(content, -1))
	meta["function_count"] = functionCount

	varRegex := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*=`)
	varCount := len(varRegex.FindAllString(content, -1))
	meta["variable_count"] = varCount

	meta["has_pipes"] = strings.Contains(content, "|")
	meta["has_redirection"] = strings.Contains(content, ">") || strings.Contains(content, "<")
	meta["has_if"] = strings.Contains(content, "if ")
	meta["has_for"] = strings.Contains(content, "for ")
	meta["has_while"] = strings.Contains(content, "while ")
	meta["has_case"] = strings.Contains(content, "case ")

	// Count commands (rough estimate)
	commandRegex := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*\s`)
	commands := commandRegex.FindAllString(content, -1)
	meta["command_count"] = len(commands)

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}
