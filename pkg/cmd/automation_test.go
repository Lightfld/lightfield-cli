// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestAutomationCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "create",
			"--name", "x",
			"--step", "{name: x, prompt: x, type: AGENT, permissions: [{name: x, type: TOOL, reason: reason}]}",
			"--trigger", "{type: MANUAL}",
			"--description", "description",
			"--model", "auto",
			"--run-as", "{type: WORKSPACE}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: x\n" +
			"steps:\n" +
			"  - name: x\n" +
			"    prompt: x\n" +
			"    type: AGENT\n" +
			"    permissions:\n" +
			"      - name: x\n" +
			"        type: TOOL\n" +
			"        reason: reason\n" +
			"triggers:\n" +
			"  - type: MANUAL\n" +
			"description: description\n" +
			"model: auto\n" +
			"runAs:\n" +
			"  type: WORKSPACE\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"automation", "create",
		)
	})
}

func TestAutomationRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "retrieve",
			"--id", "id",
		)
	})
}

func TestAutomationUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "update",
			"--id", "id",
			"--description", "description",
			"--model", "auto",
			"--name", "x",
			"--run-as", "{type: WORKSPACE}",
			"--step", "{name: x, prompt: x, type: AGENT, permissions: [{name: x, type: TOOL, reason: reason}]}",
			"--trigger", "{type: MANUAL}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"model: auto\n" +
			"name: x\n" +
			"runAs:\n" +
			"  type: WORKSPACE\n" +
			"steps:\n" +
			"  - name: x\n" +
			"    prompt: x\n" +
			"    type: AGENT\n" +
			"    permissions:\n" +
			"      - name: x\n" +
			"        type: TOOL\n" +
			"        reason: reason\n" +
			"triggers:\n" +
			"  - type: MANUAL\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"automation", "update",
			"--id", "id",
		)
	})
}

func TestAutomationList(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "list",
			"--limit", "1",
			"--offset", "0",
		)
	})
}

func TestAutomationDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "delete",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(automationDelete)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "delete",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"automation", "delete",
			"--id", "id",
		)
	})
}

func TestAutomationPause(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "pause",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(automationPause)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "pause",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"automation", "pause",
			"--id", "id",
		)
	})
}

func TestAutomationResume(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "resume",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(automationResume)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"automation", "resume",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"automation", "resume",
			"--id", "id",
		)
	})
}
