package metadata

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type PythonExtractor struct{}

func (p *PythonExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".py"
}

func (p *PythonExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "text/x-python",
		"language":  "Python",
	}

	scanner := bufio.NewScanner(file)
	content := ""
	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}

	functionRegex := regexp.MustCompile(`def\s+\w+\s*\(`)
	functionCount := len(functionRegex.FindAllString(content, -1))
	meta["function_count"] = functionCount

	classRegex := regexp.MustCompile(`class\s+\w+`)
	classCount := len(classRegex.FindAllString(content, -1))
	meta["class_count"] = classCount

	importRegex := regexp.MustCompile(`^(import|from)\s+`)
	importCount := len(importRegex.FindAllString(content, -1))
	meta["import_count"] = importCount

	// Count variables (rough estimate)
	varRegex := regexp.MustCompile(`^[a-zA-Z_]\w*\s*=`)
	varCount := len(varRegex.FindAllString(content, -1))
	meta["variable_count"] = varCount

	// Check for special features
	meta["has_main"] = strings.Contains(content, "if __name__ == '__main__':")
	meta["has_docstrings"] = strings.Contains(content, `"""`) || strings.Contains(content, `'''`)
	meta["has_list_comprehensions"] = regexp.MustCompile(`\[.*\s+for\s+.*\s+in\s+.*\]`).MatchString(content)

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}

type CPPExtractor struct{}

func (c *CPPExtractor) Supports(file *os.File) bool {
	ext := strings.ToLower(filepath.Ext(file.Name()))
	return ext == ".cpp" || ext == ".cc" || ext == ".cxx"
}

func (c *CPPExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "text/x-c++src",
		"language":  "C++",
	}

	scanner := bufio.NewScanner(file)
	content := ""
	for scanner.Scan() {
		content += scanner.Text() + "\n"
	}

	functionRegex := regexp.MustCompile(`\w+\s+\w+\s*\([^)]*\)\s*\{`)
	functionCount := len(functionRegex.FindAllString(content, -1))
	meta["function_count"] = functionCount

	classRegex := regexp.MustCompile(`class\s+\w+`)
	classCount := len(classRegex.FindAllString(content, -1))
	meta["class_count"] = classCount

	structRegex := regexp.MustCompile(`struct\s+\w+`)
	structCount := len(structRegex.FindAllString(content, -1))
	meta["struct_count"] = structCount

	includeRegex := regexp.MustCompile(`^#include\s+`)
	includeCount := len(includeRegex.FindAllString(content, -1))
	meta["include_count"] = includeCount

	meta["has_templates"] = strings.Contains(content, "template<")

	namespaceRegex := regexp.MustCompile(`namespace\s+\w+`)
	namespaceCount := len(namespaceRegex.FindAllString(content, -1))
	meta["namespace_count"] = namespaceCount

	meta["has_pointers"] = strings.Contains(content, "*") || strings.Contains(content, "&")

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}
