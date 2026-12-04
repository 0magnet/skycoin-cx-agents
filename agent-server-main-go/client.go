package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// clientMain is the run client: the ++host-client-command and ++code-tool-command of a run.
// It holds no key and runs no tool. It sends the request to the server
// with the run token and prints the answer, as backendstore does.
//
//	agent-server client -server URL -run RUN -token-file F post -url U -body F
//	agent-server client ... head -url U
//	agent-server client ... listdir -root DIR
//	agent-server client ... tool -name NAME -input F
func clientMain(args []string) error {
	flags := flag.NewFlagSet("client", flag.ContinueOnError)
	server := flags.String("server", "", "server URL")
	run := flags.String("run", "", "run id")
	tokenFile := flags.String("token-file", "", "run token file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	rest := flags.Args()
	if len(rest) == 0 {
		return errors.New("want post, head, listdir or tool")
	}
	operation, operationArgs := rest[0], rest[1:]
	if operation == "listdir" {
		return clientListDir(operationArgs)
	}
	token, err := os.ReadFile(*tokenFile)
	if err != nil {
		return err
	}
	client := api.ClientMake(*server, strings.TrimSpace(string(token)))
	// The agents wait 300 s for a model post and 120 s for a tool run.
	client.HTTP = &http.Client{Timeout: 310 * time.Second}
	operationFlags := flag.NewFlagSet(operation, flag.ContinueOnError)
	switch operation {
	case "post":
		operationFlags.String("url", "", "backend URL, a name only")
		body := operationFlags.String("body", "", "file holding the request body")
		if err := operationFlags.Parse(operationArgs); err != nil {
			return err
		}
		request, err := os.ReadFile(*body)
		if err != nil {
			return err
		}
		answer, err := client.RunClientCall(api.RouteRunClientPost, *run, nil, bytes.NewReader(request))
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(answer)
		return err
	case "head":
		operationFlags.String("url", "", "URL, a name only")
		if err := operationFlags.Parse(operationArgs); err != nil {
			return err
		}
		answer, err := client.RunClientCall(api.RouteRunClientHead, *run, nil, nil)
		if err != nil {
			fmt.Println("error")
			return nil
		}
		_, err = os.Stdout.Write(answer)
		return err
	case "tool":
		name := operationFlags.String("name", "", "code tool")
		inputFile := operationFlags.String("input", "", "file holding the tool input")
		if err := operationFlags.Parse(operationArgs); err != nil {
			return err
		}
		input, err := os.ReadFile(*inputFile)
		if err != nil {
			return err
		}
		answer, err := client.RunClientCall(api.RouteRunClientTool, *run, url.Values{"name": {*name}}, bytes.NewReader(input))
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(answer)
		return err
	}
	return fmt.Errorf("unknown client operation %q", operation)
}

// clientListDir prints the regular files under root, recursively, as
// paths relative to root in byte order, as backendstore listdir does.
func clientListDir(args []string) error {
	flags := flag.NewFlagSet("listdir", flag.ContinueOnError)
	root := flags.String("root", "spiffs", "folder to list")
	if err := flags.Parse(args); err != nil {
		return err
	}
	listing, err := clientListDirText(*root)
	if err != nil {
		return err
	}
	_, err = io.WriteString(os.Stdout, listing)
	return err
}

// clientListDirText is what clientListDir prints for root.
func clientListDirText(root string) (string, error) {
	var names []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			names = append(names, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(names)
	var listing strings.Builder
	for _, name := range names {
		listing.WriteString(name + "\n")
	}
	return listing.String(), nil
}
