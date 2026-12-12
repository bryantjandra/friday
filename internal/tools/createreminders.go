package tools

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bryantjandra/friday/internal/store"
)

type CreateReminderTool struct {
	db *sql.DB
}

func NewCreateReminderTool(db *sql.DB) *CreateReminderTool {
	return &CreateReminderTool{
		db: db,
	}
}

type createReminderArgs struct {
	Title string `json:"title"`
	DueAt string `json:"due_at"`
}

func (t *CreateReminderTool) Name() string {
	return "create_reminder"
}

func (t *CreateReminderTool) Description() string {
	return "Create a new reminder. Use this when the user asks to be reminded about something, or to add or set a reminder. Do not use this to change an existing reminder; use update_reminder for that."
}

func (t *CreateReminderTool) InputSchema() json.RawMessage {
	return json.RawMessage(`
		{
			"type": "object",
			"properties": {
				"title": {
					"type": "string",
					"description": "What to be reminded about."
				},
				"due_at": {
					"type": "string",
					"description": "When the reminder is due, in RFC3339 format in the user's local time with the +08:00 offset, e.g. 2026-10-05T19:00:00+08:00."
				}
			},
			"required": ["title", "due_at"]
		}
	`)
}

func (t *CreateReminderTool) Execute(ctx context.Context, args json.RawMessage) (result Result, err error) {
	var a createReminderArgs

	/*
		There are two ways how we are returning errors here:
			1. Inside the Result struct --> an issue with the model's response and the model can then try again.
			2. Inside the standard error --> a program failure from our code (model cannot fix by trying again).
	*/

	if err := json.Unmarshal(args, &a); err != nil {
		return Result{IsError: true, Content: "invalid arguments"}, nil
	}

	if a.Title == "" {
		return Result{IsError: true, Content: "title is required"}, nil
	}

	dueAtParsed, err := time.Parse(time.RFC3339, a.DueAt)
	if err != nil {
		return Result{IsError: true, Content: "due_at must be RFC3339 in the user's local time with the +08:00 offset, e.g. 2026-10-05T19:00:00+08:00"}, nil
	}

	id, err := store.CreateReminder(t.db, a.Title, dueAtParsed)
	if err != nil {
		return Result{}, fmt.Errorf("reminder (%s) failed to be created: %w", a.Title, err)
	}

	reminder, err := store.GetReminder(t.db, id)
	if err != nil {
		return Result{}, fmt.Errorf("reminder %d created, but reading it back failed: %w", id, err)
	}

	return Result{IsError: false, Content: fmt.Sprintf("Reminder created with id %d", id), Data: reminder}, nil
}
