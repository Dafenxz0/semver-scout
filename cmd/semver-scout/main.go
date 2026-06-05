package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/Dafenxz0/semver-scout/internal/scout"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("semver-scout", flag.ContinueOnError)
	flags.SetOutput(stderr)
	gitRange := flags.String("range", "", "git range to inspect, for example v1.2.0..HEAD")
	jsonOutput := flags.Bool("json", false, "print JSON output")
	if err := flags.Parse(args); err != nil {
		return 2
	}

	subjects, err := inputSubjects(*gitRange, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "semver-scout: %v\n", err)
		return 1
	}

	report := scout.Analyze(subjects)
	if *jsonOutput {
		err = report.WriteJSON(stdout)
	} else {
		err = report.WriteText(stdout)
	}
	if err != nil {
		fmt.Fprintf(stderr, "semver-scout: %v\n", err)
		return 1
	}
	return 0
}

func inputSubjects(gitRange string, stdin io.Reader) ([]string, error) {
	if gitRange != "" {
		return gitSubjects(gitRange)
	}
	return scanLines(stdin), nil
}

func gitSubjects(gitRange string) ([]string, error) {
	command := exec.Command("git", "log", "--pretty=%s", gitRange)
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed for range %q: %w", gitRange, err)
	}
	return scanLines(strings.NewReader(string(output))), nil
}

func scanLines(reader io.Reader) []string {
	scanner := bufio.NewScanner(reader)
	subjects := []string{}
	for scanner.Scan() {
		subject := strings.TrimSpace(scanner.Text())
		if subject != "" {
			subjects = append(subjects, subject)
		}
	}
	return subjects
}
