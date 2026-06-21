package main

import (
	"bufio"
	"bytes"
	"os"
	"strings"
)

const (
	kindMissingVersion = "missing_version"
	kindReplace        = "replace_directive"
)

type Issue struct {
	Line       int    `json:"line"`
	Kind       string `json:"kind"`
	Module     string `json:"module,omitempty"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion,omitempty"`
}

func AuditFile(path string) ([]Issue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Audit(data), nil
}

func Audit(data []byte) []Issue {
	issues := make([]Issue, 0)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	inRequire := false
	inReplace := false
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}
		switch {
		case line == "require (":
			inRequire = true
			continue
		case line == "replace (":
			inReplace = true
			continue
		case line == ")":
			inRequire = false
			inReplace = false
			continue
		case inRequire:
			issues = auditRequireLine(issues, lineNo, line)
		case inReplace:
			fields := strings.Fields(line)
			if len(fields) > 0 {
				issues = append(issues, Issue{
					Line:   lineNo,
					Kind:   kindReplace,
					Module: strings.Trim(fields[0], `"`),
					Detail: "replace directive overrides module resolution",
				})
			}
		default:
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			switch fields[0] {
			case "require":
				issues = auditRequireLine(issues, lineNo, line)
			case "replace":
				module := ""
				if len(fields) > 1 {
					module = strings.Trim(fields[1], `"`)
				}
				issues = append(issues, Issue{
					Line:   lineNo,
					Kind:   kindReplace,
					Module: module,
					Detail: "replace directive overrides module resolution",
				})
			}
		}
	}
	return issues
}

func auditRequireLine(issues []Issue, lineNo int, line string) []Issue {
	fields := strings.Fields(line)
	if len(fields) > 0 && fields[0] == "require" {
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return issues
	}
	module := strings.Trim(fields[0], `"`)
	if len(fields) < 2 {
		return append(issues, Issue{
			Line:   lineNo,
			Kind:   kindMissingVersion,
			Module: module,
			Detail: "require line has no version",
		})
	}
	if !strings.HasPrefix(fields[1], "v") {
		return append(issues, Issue{
			Line:   lineNo,
			Kind:   kindMissingVersion,
			Module: module,
			Detail: "require line has an invalid version",
		})
	}
	return issues
}

func stripComment(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		return line[:i]
	}
	return line
}
