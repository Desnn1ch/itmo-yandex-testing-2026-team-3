package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
)

type suite struct {
	name     string
	packages string
}

var suites = []suite{
	{"unit", "./internal/tariff/..."},
	{"api", "./delivery/..."},
	{"contract", "./tests/contract/..."},
	{"system", "./tests/system/..."},
}

func main() {
	name := flag.String("suite", "", "unit, api, contract, system, or all")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	os.Exit(check(*name))
}

func check(name string) int {
	if name != "all" {
		for _, candidate := range suites {
			if candidate.name == name {
				return test(candidate)
			}
		}
		fmt.Fprintln(os.Stderr, "use -suite unit, api, contract, system, or all")
		return 2
	}

	for _, action := range []string{"build", "vet"} {
		cmd := exec.Command("go", action, "./...")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return commandStatus(err)
		}
	}

	status := 0
	for _, candidate := range suites {
		code := test(candidate)
		if code != 0 && (status == 0 || status == 2) {
			status = code
		}
	}
	return status
}

func test(candidate suite) int {
	fmt.Fprintln(os.Stderr, "Suite:", candidate.name)
	cmd := exec.Command("go", "test", "-count=1", "-json", candidate.packages)
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return commandStatus(err)
	}
	if err := cmd.Start(); err != nil {
		return commandStatus(err)
	}

	stream := io.TeeReader(stdout, os.Stdout)
	decoder := json.NewDecoder(stream)
	passed := false
	for {
		var event struct {
			Action string
			Test   string
		}
		err = decoder.Decode(&event)
		if err != nil {
			break
		}
		if event.Action == "pass" && event.Test != "" {
			passed = true
		}
	}
	if !errors.Is(err, io.EOF) {
		// Дочитываем stdout перед Wait, даже если получен невалидный JSON.
		_, _ = io.Copy(os.Stdout, stdout)
	}
	if waitErr := cmd.Wait(); waitErr != nil {
		return commandStatus(waitErr)
	}
	if !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, "decode go test output:", err)
		return 1
	}
	if !passed {
		fmt.Fprintln(os.Stderr, candidate.name+": no passing test cases")
		return 2
	}
	return 0
}

func commandStatus(err error) int {
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return exit.ExitCode()
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}
