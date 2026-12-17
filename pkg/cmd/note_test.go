// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestNoteCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "create",
			"--fields", "{$title: $title, $content: $content}",
			"--relationships", "{$account: string, $contact: string, $meeting: string, $opportunity: string}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(noteCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "create",
			"--fields.title", "$title",
			"--fields.content", "$content",
			"--relationships", "{$account: string, $contact: string, $meeting: string, $opportunity: string}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $title: $title\n" +
			"  $content: $content\n" +
			"relationships:\n" +
			"  $account: string\n" +
			"  $contact: string\n" +
			"  $meeting: string\n" +
			"  $opportunity: string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"note", "create",
		)
	})
}

func TestNoteRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "retrieve",
			"--id", "id",
		)
	})
}

func TestNoteUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "update",
			"--id", "id",
			"--fields", "{$content: $content, $title: $title}",
			"--relationships", "{$account: {add: string, remove: string, replace: replace}, $contact: {add: string, remove: string, replace: replace}, $meeting: {add: string, remove: string, replace: replace}, $opportunity: {add: string, remove: string, replace: replace}}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(noteUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "update",
			"--id", "id",
			"--fields.content", "$content",
			"--fields.title", "$title",
			"--relationships", "{$account: {add: string, remove: string, replace: replace}, $contact: {add: string, remove: string, replace: replace}, $meeting: {add: string, remove: string, replace: replace}, $opportunity: {add: string, remove: string, replace: replace}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $content: $content\n" +
			"  $title: $title\n" +
			"relationships:\n" +
			"  $account:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $contact:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $meeting:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $opportunity:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"note", "update",
			"--id", "id",
		)
	})
}

func TestNoteList(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "list",
			"--fields", "fields",
			"--filter", `{"field": "$name", "value": "name"}`,
			"--limit", "1",
			"--offset", "0",
			"--sort", "$createdAt",
			"--status", "active",
		)
	})
}

func TestNoteDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "delete",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(noteDelete)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "delete",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"note", "delete",
			"--id", "id",
		)
	})
}

func TestNoteDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "definitions",
			"--include-archived=true",
		)
	})
}

func TestNoteRestore(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "restore",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(noteRestore)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"note", "restore",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"note", "restore",
			"--id", "id",
		)
	})
}
