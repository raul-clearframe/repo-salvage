package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/raul-clearframe/repo-salvage/internal/audit"
)

func JSON(result audit.Result) ([]byte, error) {
	return json.MarshalIndent(result, "", "  ")
}

func Markdown(result audit.Result) string {
	var report strings.Builder
	fmt.Fprintln(&report, "# Go repository triage")
	fmt.Fprintln(&report)
	fmt.Fprintf(&report, "- Module: `%s`\n", result.Module)
	fmt.Fprintf(&report, "- Root: `%s`\n", result.Root)
	fmt.Fprintf(&report, "- Generated: `%s`\n", result.GeneratedAt.UTC().Format("2006-01-02T15:04:05Z"))
	fmt.Fprintf(&report, "- Observed risk: **%s**\n", strings.ToUpper(string(result.Risk.Level)))
	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "## Inventory")
	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "| Packages | Go files | Test files | Lines | TODO/FIXME |")
	fmt.Fprintln(&report, "| ---: | ---: | ---: | ---: | ---: |")
	fmt.Fprintf(&report, "| %d | %d | %d | %d | %d |\n", result.Metrics.Packages, result.Metrics.GoFiles, result.Metrics.TestFiles, result.Metrics.Lines, result.Metrics.Todos)
	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "## Executable evidence")
	fmt.Fprintln(&report)
	for _, check := range result.Checks {
		fmt.Fprintf(&report, "### %s — %s\n\n", check.Name, strings.ToUpper(string(check.Status)))
		fmt.Fprintf(&report, "Command: `%s`\n\n", check.Command)
		fmt.Fprintf(&report, "Exit code: `%d` · Duration: `%d ms`\n", check.ExitCode, check.DurationMS)
		output := strings.TrimRight(check.Output, "\r\n")
		if output != "" {
			fmt.Fprintln(&report)
			for _, line := range strings.Split(output, "\n") {
				line = strings.TrimRight(line, " \t\r")
				if line == "" {
					fmt.Fprintln(&report)
					continue
				}
				fmt.Fprintln(&report, "    "+line)
			}
		}
		fmt.Fprintln(&report)
	}
	fmt.Fprintln(&report, "## Findings")
	fmt.Fprintln(&report)
	if len(result.Risk.Findings) == 0 {
		fmt.Fprintln(&report, "No findings were produced by the configured checks.")
	} else {
		for _, finding := range result.Risk.Findings {
			fmt.Fprintf(&report, "- **%s** (%s): %s", finding.Code, finding.Severity, finding.Summary)
			if finding.Evidence != "" {
				fmt.Fprintf(&report, " Evidence: %s", finding.Evidence)
			}
			fmt.Fprintln(&report)
		}
	}
	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "## Limitation")
	fmt.Fprintln(&report)
	fmt.Fprintln(&report, "This triage preserves read-only evidence and does not decide whether a rewrite is required. A maintainer must interpret the results in the repository's product and operational context.")
	return report.String()
}
