package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/bryantjandra/friday/internal/agent"
	"github.com/bryantjandra/friday/internal/config"
	"github.com/bryantjandra/friday/internal/llm"
	"github.com/bryantjandra/friday/internal/store"
	"github.com/bryantjandra/friday/internal/tools"
)

/* Go forces main to take no parameters, and no return value. Thus, we use a seperate run() function to know what error was produced */
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return nil
	}

	switch os.Args[1] {
	case "version":
		fmt.Println("friday version")
		return nil
	case "tooltest":
		return runToolTest()
	case "storetest":
		return runStoreTest()
	default:
		/* Not a reserved subcommand, thus treat the whole string as the prompt */
		return runPrompt(os.Args[1])
	}
}

func runPrompt(prompt string) error {

	/* Step 1: Load the config values */
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	/* Step 2: Open the DB connection */
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}

	/*
		When we defer something, we ensure it always runs whenever this function (runPrompt) exits, no matter what.
		We ensure we close our DB when this function returns to ensure we don't waste resources.
	*/
	defer db.Close()

	/* Step 3: Run the schema */
	if err := store.Migrate(db); err != nil {
		return err
	}

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return err
	}

	registry := tools.NewRegistry()
	registry.RegisterTool(tools.NewCreateReminderTool(db))
	registry.RegisterTool(tools.NewListRemindersTool(db, loc))
	registry.RegisterTool(tools.NewCompleteReminderTool(db))
	registry.RegisterTool(tools.NewDeleteReminderTool(db))
	registry.RegisterTool(tools.NewUpdateReminderTool(db))
	client := llm.NewClient(cfg)

	ag := agent.NewAgent(client, registry, loc)
	result, err := ag.Run(context.Background(), prompt)

	/* Save every request and response of this run. A failed save only warns: logging must never break Friday. */
	if logErr := saveExchanges(client.Exchanges); logErr != nil {
		fmt.Fprintln(os.Stderr, "warning: exchanges not saved:", logErr)
	}

	if err != nil {
		return err
	}

	fmt.Println(result)
	return nil
}

/*
saveExchanges writes every request and response to internal/llm/testdata as one JSON file,
labelled request_1, response_1, request_2, ... with blank lines between them. Run Friday from the repo root.
*/
func saveExchanges(exchanges []llm.Exchange) error {
	var out bytes.Buffer
	out.WriteString("{\n")
	for i, ex := range exchanges {
		req, err := json.MarshalIndent(ex.Request, "  ", "  ")
		if err != nil {
			return err
		}
		resp, err := json.MarshalIndent(ex.Response, "  ", "  ")
		if err != nil {
			return err
		}
		if i > 0 {
			out.WriteString(",\n\n\n")
		}
		fmt.Fprintf(&out, "  \"request_%d\": %s,\n\n  \"response_%d\": %s", i+1, req, i+1, resp)
	}
	out.WriteString("\n}\n")

	path := "internal/llm/testdata/run_" + time.Now().Format("2006-01-02_150405") + ".json"
	return os.WriteFile(path, out.Bytes(), 0o644)
}

func runToolTest() error {
	/* Step 1: Load the config values */
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	/* Step 2: Open the DB connection */
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}

	/*
		When we defer something, we ensure it always runs whenever this function (runPrompt) exits, no matter what.
		We ensure we close our DB when this function returns to ensure we don't waste resources.
	*/
	defer db.Close()

	/* Step 3: Run the schema */
	if err := store.Migrate(db); err != nil {
		return err
	}

	/* Step 4: Build the registry and register the tool */
	registry := tools.NewRegistry()
	registry.RegisterTool(tools.NewCreateReminderTool(db))

	/* Step 5: look up the tool by name */
	tool, ok := registry.GetTool("create_reminder")
	if !ok {
		return fmt.Errorf("tool not found in registry")
	}

	// We use this RFC3339 format to reduce ambiguity (date format will always be year, month, day, followed by the time, and Z here means UTC).
	args := json.RawMessage(`{"title":"mikis birthday","due_at":"2026-10-05T00:00:00Z"}`)

	/*
		What a context is:
		A value passed down through function calls that carries a "stop" signal.
		Slow work (like the HTTP call to the model) watches it and gives up when the signal fires.

		What context.Background() is:
		The empty starting context. It never cancels and has no deadline, and nothing can ever cancel it.

		To get a context that CAN stop, make a new child context from Background():
			- context.WithTimeout(context.Background(), 30*time.Second) → stops by itself after 30 seconds
			- context.WithCancel(context.Background())                  → stops when you call the cancel function it returns
		Cancelling a child stops that child (and anything made from it), never its parent.

		We use Background() here because this is a quick manual test with nothing to cancel.
	*/

	result, err := tool.Execute(context.Background(), args)

	if err != nil {
		return err
	}

	fmt.Printf("Result: IsError=%v, Content=%q\n", result.IsError, result.Content)
	return nil
}

func runStoreTest() error {
	/* Step 1: Load the config values */
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	/* Step 2: Open the DB connection */
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}

	defer db.Close()
	if err := store.Migrate(db); err != nil {
		return err
	}

	/* Step 3: Test the db function you want to test */
	err = store.UpdateReminder(db, 2, "bryans bday", time.Time{})
	if err != nil {
		return err
	} else {
		fmt.Printf("Done!")
	}

	return nil
}
