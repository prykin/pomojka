package metadata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type JSONExtractor struct{}

func (j *JSONExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".json"
}

func (j *JSONExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "application/json",
		"format":    "JSON",
	}

	buffer := make([]byte, 2048)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	var jsonData interface{}
	if json.Unmarshal(buffer[:n], &jsonData) == nil {
		meta["is_valid"] = true

		switch v := jsonData.(type) {
		case map[string]interface{}:
			meta["root_type"] = "object"
			meta["key_count"] = len(v)

			stringCount, numberCount, boolCount, arrayCount, objectCount := 0, 0, 0, 0, 0
			for _, value := range v {
				switch value.(type) {
				case string:
					stringCount++
				case float64, int:
					numberCount++
				case bool:
					boolCount++
				case []interface{}:
					arrayCount++
				case map[string]interface{}:
					objectCount++
				}
			}

			meta["string_values"] = stringCount
			meta["number_values"] = numberCount
			meta["boolean_values"] = boolCount
			meta["array_values"] = arrayCount
			meta["object_values"] = objectCount

		case []interface{}:
			meta["root_type"] = "array"
			meta["array_length"] = len(v)

		default:
			meta["root_type"] = "primitive"
		}

	} else {
		meta["is_valid"] = false
	}

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}

type XMLExtractor struct{}

func (x *XMLExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".xml"
}

func (x *XMLExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "application/xml",
		"format":    "XML",
	}

	buffer := make([]byte, 2048)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	content := string(buffer[:n])

	hasXMLDecl := strings.Contains(content, "<?xml")
	hasRootElement := regexp.MustCompile(`<[^/?!][^>]*>`).MatchString(content)

	meta["has_xml_declaration"] = hasXMLDecl
	meta["has_root_element"] = hasRootElement
	meta["is_valid"] = hasRootElement

	rootRegex := regexp.MustCompile(`<([^/?!\s>]+)`)
	if matches := rootRegex.FindStringSubmatch(content); len(matches) > 1 {
		meta["root_element"] = matches[1]
	}

	elementRegex := regexp.MustCompile(`<[^/][^>]*>`)
	elementCount := len(elementRegex.FindAllString(content, -1))
	meta["element_count"] = elementCount

	attrRegex := regexp.MustCompile(`\s+[a-zA-Z_][a-zA-Z0-9_-]*\s*=`)
	attrCount := len(attrRegex.FindAllString(content, -1))
	meta["attribute_count"] = attrCount

	meta["has_namespaces"] = strings.Contains(content, "xmlns:")

	meta["has_dtd"] = strings.Contains(content, "<!DOCTYPE")

	meta["line_count"] = strings.Count(content, "\n") + 1

	return meta, nil
}
