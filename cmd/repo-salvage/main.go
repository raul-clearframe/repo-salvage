package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/raul-clearframe/repo-salvage/internal/audit"
	"github.com/raul-clearframe/repo-salvage/internal/report"
)

type options struct {
	Root           string
	Format         string
	Output         string
	Timeout        time.Duration
	MaxOutputBytes int
}

type auditFunc func(context.Context, audit.Config, audit.Runner) (audit.Result, error)

func parseOptions(args []string) (options, error) {
	parsed := options{}
	flags := flag.NewFlagSet("repo-salvage", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&parsed.Format, "format", "markdown", "report format: markdown or json")
	flags.StringVar(&parsed.Output, "output", "", "write report to a file instead of stdout")
	flags.DurationVar(&parsed.Timeout, "timeout", 2*time.Minute, "timeout for each Go command")
	flags.IntVar(&parsed.MaxOutputBytes, "max-output", 16*1024, "maximum output bytes preserved per command")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() > 1 {
		return options{}, errors.New("expected at most one repository path")
	}
	parsed.Root = "."
	if flags.NArg() == 1 {
		parsed.Root = flags.Arg(0)
	}
	if parsed.Format != "markdown" && parsed.Format != "json" {
		return options{}, fmt.Errorf("unsupported format %q: use markdown or json", parsed.Format)
	}
	if parsed.Timeout <= 0 {
		return options{}, errors.New("timeout must be positive")
	}
	if parsed.MaxOutputBytes <= 0 {
		return options{}, errors.New("max-output must be positive")
	}
	return parsed, nil
}

func run(args []string, stdout, stderr io.Writer, auditFn auditFunc) int {
	options, err := parseOptions(args)
	if err != nil {
		fmt.Fprintf(stderr, "repo-salvage: %v\n", err)
		return 2
	}

	result, err := auditFn(context.Background(), audit.Config{
		Root:           options.Root,
		CommandTimeout: options.Timeout,
		MaxOutputBytes: options.MaxOutputBytes,
	}, audit.ExecRunner{})
	if err != nil {
		fmt.Fprintf(stderr, "repo-salvage: %v\n", err)
		return 1
	}

	var payload []byte
	if options.Format == "json" {
		payload, err = report.JSON(result)
	} else {
		payload = []byte(report.Markdown(result))
	}
	if err != nil {
		fmt.Fprintf(stderr, "repo-salvage: render report: %v\n", err)
		return 1
	}
	if len(payload) == 0 || payload[len(payload)-1] != '\n' {
		payload = append(payload, '\n')
	}

	if options.Output != "" {
		if err := os.WriteFile(options.Output, payload, 0o644); err != nil {
			fmt.Fprintf(stderr, "repo-salvage: write report: %v\n", err)
			return 1
		}
		return 0
	}
	if _, err := stdout.Write(payload); err != nil {
		fmt.Fprintf(stderr, "repo-salvage: write output: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, audit.Run))
}
