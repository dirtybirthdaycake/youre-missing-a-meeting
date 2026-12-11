// Command gen refreshes ../services.json from the apprise-go version in
// go.mod: it runs apprise-go's own command with --schema, converts the output
// and writes one service per line so diffs stay readable.
//
// Run it with "go generate ./internal/apprise_catalog/..." after bumping
// github.com/unraid/apprise-go. Pass -schema file.json to convert a saved
// schema instead of running the command.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/dirtybirthdaycake/youre-missing-a-meeting/internal/apprise_catalog/apprise_go"
)

func main() {
	schema_file := flag.String("schema", "", "read the schema JSON from this file instead of running apprise-go")
	out_file := flag.String("out", "services.json", "file to write")
	flag.Parse()
	if err := run(*schema_file, *out_file); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

func run(schema_file, out_file string) error {
	var data []byte
	var err error
	if schema_file != "" {
		data, err = os.ReadFile(schema_file)
	} else {
		cmd := exec.CommandContext(context.Background(), "go", "run", "github.com/unraid/apprise-go/cmd/apprise", "--schema")
		cmd.Stderr = os.Stderr
		data, err = cmd.Output()
	}
	if err != nil {
		return err
	}
	services, err := apprise_go.Convert(data)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("[\n")
	for i, svc := range services {
		line, err := json.Marshal(svc)
		if err != nil {
			return err
		}
		buf.Write(line)
		if i < len(services)-1 {
			buf.WriteString(",")
		}
		buf.WriteString("\n")
	}
	buf.WriteString("]\n")
	return os.WriteFile(out_file, buf.Bytes(), 0o644) //nolint:gosec // G306: a generated source file, readable like the rest of the tree
}
