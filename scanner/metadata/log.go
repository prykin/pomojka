package metadata

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type LogExtractor struct{}

func (l *LogExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".log"
}

func (l *LogExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "text/plain",
		"format":    "log",
	}

	scanner := bufio.NewScanner(file)
	lineCount := 0
	errorCount := 0
	warningCount := 0
	infoCount := 0

	// Date pattern detection
	var dateFormats []string
	hasTimestamps := false

	// Sample some lines to detect patterns
	sampleLines := make([]string, 0, 10)

	for scanner.Scan() {
		line := scanner.Text()
		lineCount++

		if lineCount <= 10 {
			sampleLines = append(sampleLines, line)
		}

		lineLower := strings.ToLower(line)
		if strings.Contains(lineLower, "error") {
			errorCount++
		}
		if strings.Contains(lineLower, "warn") {
			warningCount++
		}
		if strings.Contains(lineLower, "info") {
			infoCount++
		}

		if !hasTimestamps {
			// Common date patterns
			patterns := []string{
				`\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}`,
				`\d{2}/\d{2}/\d{4} \d{2}:\d{2}:\d{2}`,
				`\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}`,
				`\w{3} \d{2} \d{2}:\d{2}:\d{2}`,
				`\d{2}-\w{3}-\d{4} \d{2}:\d{2}:\d{2}`,
			}

			for _, pattern := range patterns {
				if regexp.MustCompile(pattern).MatchString(line) {
					hasTimestamps = true
					if !contains(dateFormats, pattern) {
						dateFormats = append(dateFormats, pattern)
					}
					break
				}
			}
		}
	}

	meta["line_count"] = lineCount
	meta["error_count"] = errorCount
	meta["warning_count"] = warningCount
	meta["info_count"] = infoCount
	meta["has_timestamps"] = hasTimestamps

	if len(dateFormats) > 0 {
		meta["timestamp_formats"] = dateFormats
	}

	// Estimate date range from sample lines
	if len(sampleLines) > 0 {
		earliest, latest := estimateDateRange(sampleLines)
		if !earliest.IsZero() {
			meta["estimated_start_date"] = earliest.Format(time.RFC3339)
		}
		if !latest.IsZero() {
			meta["estimated_end_date"] = latest.Format(time.RFC3339)
		}
	}

	return meta, nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func estimateDateRange(lines []string) (time.Time, time.Time) {
	var earliest, latest time.Time

	// Common date formats to try parsing
	formats := []string{
		"2006-01-02 15:04:05",
		"01/02/2006 15:04:05",
		"2006/01/02 15:04:05",
		"Jan 02 15:04:05",
		"02-Jan-2006 15:04:05",
	}

	for _, line := range lines {
		for _, format := range formats {
			if strings.Contains(line, "-") || strings.Contains(line, "/") || strings.Contains(line, ":") {
				if t, err := time.Parse(format, extractDateString(line, format)); err == nil {
					if earliest.IsZero() || t.Before(earliest) {
						earliest = t
					}
					if latest.IsZero() || t.After(latest) {
						latest = t
					}
				}
			}
		}
	}

	return earliest, latest
}

func extractDateString(line, format string) string {
	// TODO: use regex or custom parser (for now it's using time.Parse)
	return line
}
