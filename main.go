package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("modaudit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	strict := fs.Bool("strict", false, "fail on replace directives too")
	suggest := fs.Bool("suggest", false, "look up latest versions through the module proxy")
	proxyURL := fs.String("proxy", "https://proxy.golang.org", "module proxy base URL")
	timeout := fs.Duration("timeout", 5*time.Second, "proxy request timeout")
	asJSON := fs.Bool("json", false, "write issues as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	path := filepath.Join(dir, "go.mod")
	issues, err := AuditFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "modaudit: %v\n", err)
		return 2
	}
	if *suggest {
		client := newProxyClient(*proxyURL, *timeout)
		for i := range issues {
			if issues[i].Kind != kindMissingVersion || issues[i].Module == "" {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), *timeout)
			latest, lookupErr := client.Latest(ctx, issues[i].Module)
			cancel()
			if lookupErr == nil {
				issues[i].Suggestion = latest
			}
		}
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(issues); err != nil {
			fmt.Fprintf(stderr, "modaudit: %v\n", err)
			return 2
		}
	} else {
		for _, issue := range issues {
			fmt.Fprintf(stdout, "%s:%d: %s: %s\n", path, issue.Line, issue.Kind, issue.Detail)
			if issue.Suggestion != "" {
				fmt.Fprintf(stdout, "  latest: %s\n", issue.Suggestion)
			}
		}
	}
	if len(issues) == 0 {
		return 0
	}
	if *strict {
		return 1
	}
	for _, issue := range issues {
		if issue.Kind == kindMissingVersion {
			return 1
		}
	}
	return 0
}
