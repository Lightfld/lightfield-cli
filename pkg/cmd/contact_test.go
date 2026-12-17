// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestContactCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "create",
			"--fields", "{$email: [string], $name: {firstName: firstName, lastName: lastName}, $phone: [string], $profilePhotoUrl: $profilePhotoUrl}",
			"--relationships", "{$account: string, $files: string}",
			"--skip-enrichment=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $email:\n" +
			"    - string\n" +
			"  $name:\n" +
			"    firstName: firstName\n" +
			"    lastName: lastName\n" +
			"  $phone:\n" +
			"    - string\n" +
			"  $profilePhotoUrl: $profilePhotoUrl\n" +
			"relationships:\n" +
			"  $account: string\n" +
			"  $files: string\n" +
			"skipEnrichment: true\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "create",
		)
	})
}

func TestContactRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "retrieve",
			"--id", "id",
		)
	})
}

func TestContactUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "update",
			"--id", "id",
			"--fields", "{$email: [string], $name: {firstName: firstName, lastName: lastName}, $phone: [string], $profilePhotoUrl: $profilePhotoUrl}",
			"--relationships", "{$account: {add: string, remove: string, replace: replace}, $files: {add: string, remove: string}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $email:\n" +
			"    - string\n" +
			"  $name:\n" +
			"    firstName: firstName\n" +
			"    lastName: lastName\n" +
			"  $phone:\n" +
			"    - string\n" +
			"  $profilePhotoUrl: $profilePhotoUrl\n" +
			"relationships:\n" +
			"  $account:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $files:\n" +
			"    add: string\n" +
			"    remove: string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "update",
			"--id", "id",
		)
	})
}

func TestContactList(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "list",
			"--fields", "fields",
			"--filter", `{"field": "$name", "value": "name"}`,
			"--limit", "1",
			"--offset", "0",
			"--sort", "$createdAt",
			"--status", "active",
		)
	})
}

func TestContactDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "delete",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(contactDelete)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "delete",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "delete",
			"--id", "id",
		)
	})
}

func TestContactCreatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "create-pipeline",
			"--name", "name",
			"--description", "description",
			"--forecast-enabled=true",
			"--slug", "slug",
			"--stage", "{category: ACTIVE, color: RED, icon: BACKLOG, label: x, id: id, description: description, forecastPercentage: 0}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(contactCreatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "create-pipeline",
			"--name", "name",
			"--description", "description",
			"--forecast-enabled=true",
			"--slug", "slug",
			"--stage.category", "ACTIVE",
			"--stage.color", "RED",
			"--stage.icon", "BACKLOG",
			"--stage.label", "x",
			"--stage.id", "id",
			"--stage.description", "description",
			"--stage.forecast-percentage", "0",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: name\n" +
			"description: description\n" +
			"forecastEnabled: true\n" +
			"slug: slug\n" +
			"stages:\n" +
			"  - category: ACTIVE\n" +
			"    color: RED\n" +
			"    icon: BACKLOG\n" +
			"    label: x\n" +
			"    id: id\n" +
			"    description: description\n" +
			"    forecastPercentage: 0\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "create-pipeline",
		)
	})
}

func TestContactDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "definitions",
			"--include-archived=true",
		)
	})
}

func TestContactDeletePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "delete-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(contactDeletePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "delete-pipeline",
			"--id", "id",
			"--dry-run=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "delete-pipeline",
			"--id", "id",
			"--dry-run=true",
		)
	})
}

func TestContactFieldHistory(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "field-history",
			"--id", "id",
			"--field-key", "fieldKey",
			"--after", "after",
			"--limit", "1",
		)
	})
}

func TestContactRestore(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "restore",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(contactRestore)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "restore",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "restore",
			"--id", "id",
		)
	})
}

func TestContactUpdateDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "update-definitions",
			"--field-definitions", "{foo: {aiFillable: 'ON', aiFillablePrompt: aiFillablePrompt, archived: true, description: description, formula: formula, label: label, required: true, typeConfiguration: {currency: currency, decimalPlaces: -9007199254740991, handleService: TWITTER, multipleValues: true, options: [{id: id, label: label, color: RED, description: description}], parentFieldKey: parentFieldKey}, valueType: ADDRESS}}",
			"--relationship-definitions", "{foo: {archived: true, cardinality: HAS_ONE, description: description, forwardSyncedActivity: true, groupKey: groupKey, inverse: {cardinality: HAS_ONE, label: label}, label: label, objectType: objectType}}",
			"--relationship-group-definitions", "{foo: {archived: true, inverse: {label: label}, label: label, objectType: objectType}}",
			"--validation-rules", "{foo: {name: name, require: [{expression: expression, id: id}], when: when}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fieldDefinitions:\n" +
			"  foo:\n" +
			"    aiFillable: 'ON'\n" +
			"    aiFillablePrompt: aiFillablePrompt\n" +
			"    archived: true\n" +
			"    description: description\n" +
			"    formula: formula\n" +
			"    label: label\n" +
			"    required: true\n" +
			"    typeConfiguration:\n" +
			"      currency: currency\n" +
			"      decimalPlaces: -9007199254740991\n" +
			"      handleService: TWITTER\n" +
			"      multipleValues: true\n" +
			"      options:\n" +
			"        - id: id\n" +
			"          label: label\n" +
			"          color: RED\n" +
			"          description: description\n" +
			"      parentFieldKey: parentFieldKey\n" +
			"    valueType: ADDRESS\n" +
			"relationshipDefinitions:\n" +
			"  foo:\n" +
			"    archived: true\n" +
			"    cardinality: HAS_ONE\n" +
			"    description: description\n" +
			"    forwardSyncedActivity: true\n" +
			"    groupKey: groupKey\n" +
			"    inverse:\n" +
			"      cardinality: HAS_ONE\n" +
			"      label: label\n" +
			"    label: label\n" +
			"    objectType: objectType\n" +
			"relationshipGroupDefinitions:\n" +
			"  foo:\n" +
			"    archived: true\n" +
			"    inverse:\n" +
			"      label: label\n" +
			"    label: label\n" +
			"    objectType: objectType\n" +
			"validationRules:\n" +
			"  foo:\n" +
			"    name: name\n" +
			"    require:\n" +
			"      - expression: expression\n" +
			"        id: id\n" +
			"    when: when\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "update-definitions",
		)
	})
}

func TestContactUpdatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "update-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--force=true",
			"--description", "description",
			"--forecast-enabled=true",
			"--name", "name",
			"--stage", "{id: id, category: ACTIVE, color: RED, description: description, forecastPercentage: 0, icon: BACKLOG, label: x}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(contactUpdatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"contact", "update-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--force=true",
			"--description", "description",
			"--forecast-enabled=true",
			"--name", "name",
			"--stage.id", "id",
			"--stage.category", "ACTIVE",
			"--stage.color", "RED",
			"--stage.description", "description",
			"--stage.forecast-percentage", "0",
			"--stage.icon", "BACKLOG",
			"--stage.label", "x",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"forecastEnabled: true\n" +
			"name: name\n" +
			"stages:\n" +
			"  - id: id\n" +
			"    category: ACTIVE\n" +
			"    color: RED\n" +
			"    description: description\n" +
			"    forecastPercentage: 0\n" +
			"    icon: BACKLOG\n" +
			"    label: x\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"contact", "update-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--force=true",
		)
	})
}
