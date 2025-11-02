package metadata

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type HTMLExtractor struct{}

func (h *HTMLExtractor) Supports(file *os.File) bool {
	ext := strings.ToLower(filepath.Ext(file.Name()))
	return ext == ".html" || ext == ".htm"
}

func (h *HTMLExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "text/html",
	}

	buffer := make([]byte, 2048)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	meta["has_doctype"] = strings.Contains(strings.ToLower(content), "<!doctype")

	titleRegex := regexp.MustCompile(`(?i)<title[^>]*>([^<]*)</title>`)
	if matches := titleRegex.FindStringSubmatch(content); len(matches) > 1 {
		meta["title"] = strings.TrimSpace(matches[1])
	}

	scriptRegex := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>|<script[^>]*/>`)
	scriptCount := len(scriptRegex.FindAllString(content, -1))
	meta["script_count"] = scriptCount

	linkRegex := regexp.MustCompile(`(?i)<link[^>]*rel=["\']stylesheet["\'][^>]*>`)
	linkCount := len(linkRegex.FindAllString(content, -1))
	meta["stylesheet_count"] = linkCount

	metaRegex := regexp.MustCompile(`(?i)<meta[^>]*>`)
	metaTagCount := len(metaRegex.FindAllString(content, -1))
	meta["meta_tag_count"] = metaTagCount

	formRegex := regexp.MustCompile(`(?i)<form[^>]*>`)
	formCount := len(formRegex.FindAllString(content, -1))
	meta["form_count"] = formCount

	return meta, nil
}

type CSSExtractor struct{}

func (c *CSSExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".css"
}

func (c *CSSExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "text/css",
	}

	buffer := make([]byte, 4096)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	ruleRegex := regexp.MustCompile(`\{[^}]*\}`)
	ruleCount := len(ruleRegex.FindAllString(content, -1))
	meta["rule_count"] = ruleCount

	// Count selectors (rough estimate by splitting on '{')
	parts := strings.Split(content, "{")
	selectorCount := 0
	for _, part := range parts {
		selector := strings.TrimSpace(part)
		if selector != "" && !strings.Contains(selector, "}") {
			selectorCount++
		}
	}
	meta["selector_count"] = selectorCount

	mediaRegex := regexp.MustCompile(`@media[^{]*\{`)
	mediaCount := len(mediaRegex.FindAllString(content, -1))
	meta["media_query_count"] = mediaCount

	keyframeRegex := regexp.MustCompile(`@keyframes[^{]*\{`)
	keyframeCount := len(keyframeRegex.FindAllString(content, -1))
	meta["keyframe_count"] = keyframeCount

	importRegex := regexp.MustCompile(`@import[^;]*;`)
	importCount := len(importRegex.FindAllString(content, -1))
	meta["import_count"] = importCount

	return meta, nil
}

type JavaScriptExtractor struct{}

func (j *JavaScriptExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".js"
}

func (j *JavaScriptExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "application/javascript",
	}

	buffer := make([]byte, 4096)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	functionRegex := regexp.MustCompile(`function\s+\w+\s*\([^)]*\)`)
	functionCount := len(functionRegex.FindAllString(content, -1))
	arrowRegex := regexp.MustCompile(`\w+\s*=>\s*`)
	arrowCount := len(arrowRegex.FindAllString(content, -1))
	meta["function_count"] = functionCount + arrowCount

	varRegex := regexp.MustCompile(`\b(var|let|const)\s+\w+`)
	varCount := len(varRegex.FindAllString(content, -1))
	meta["variable_count"] = varCount

	classRegex := regexp.MustCompile(`class\s+\w+`)
	classCount := len(classRegex.FindAllString(content, -1))
	meta["class_count"] = classCount

	importRegex := regexp.MustCompile(`import\s+.*?\s+from\s+['"][^'"]+['"]`)
	importCount := len(importRegex.FindAllString(content, -1))
	meta["import_count"] = importCount

	exportRegex := regexp.MustCompile(`export\s+`)
	exportCount := len(exportRegex.FindAllString(content, -1))
	meta["export_count"] = exportCount

	asyncRegex := regexp.MustCompile(`async\s+function`)
	asyncCount := len(asyncRegex.FindAllString(content, -1))
	meta["async_function_count"] = asyncCount

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}
