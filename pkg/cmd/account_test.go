// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestAccountCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "create",
			"--fields", "{$name: $name, $facebook: $facebook, $headcount: $headcount, $industry: [string], $instagram: $instagram, $lastFundingType: $lastFundingType, $linkedIn: $linkedIn, $primaryAddress: {city: city, country: country, latitude: 0, longitude: 0, postalCode: postalCode, state: state, street: street, street2: street2}, $twitter: $twitter, $website: [string]}",
			"--relationships", "{$account-slack-channel: string, $contact: string, $files: string, $owner: string}",
			"--skip-enrichment=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $name: $name\n" +
			"  $facebook: $facebook\n" +
			"  $headcount: $headcount\n" +
			"  $industry:\n" +
			"    - string\n" +
			"  $instagram: $instagram\n" +
			"  $lastFundingType: $lastFundingType\n" +
			"  $linkedIn: $linkedIn\n" +
			"  $primaryAddress:\n" +
			"    city: city\n" +
			"    country: country\n" +
			"    latitude: 0\n" +
			"    longitude: 0\n" +
			"    postalCode: postalCode\n" +
			"    state: state\n" +
			"    street: street\n" +
			"    street2: street2\n" +
			"  $twitter: $twitter\n" +
			"  $website:\n" +
			"    - string\n" +
			"relationships:\n" +
			"  $account-slack-channel: string\n" +
			"  $contact: string\n" +
			"  $files: string\n" +
			"  $owner: string\n" +
			"skipEnrichment: true\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"account", "create",
		)
	})
}

func TestAccountRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "retrieve",
			"--id", "id",
		)
	})
}

func TestAccountUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "update",
			"--id", "id",
			"--fields", "{$facebook: $facebook, $headcount: $headcount, $industry: [string], $instagram: $instagram, $lastFundingType: $lastFundingType, $linkedIn: $linkedIn, $name: $name, $primaryAddress: {city: city, country: country, latitude: 0, longitude: 0, postalCode: postalCode, state: state, street: street, street2: street2}, $twitter: $twitter, $website: [string]}",
			"--relationships", "{$account-slack-channel: {add: string, remove: string, replace: replace}, $contact: {add: string, remove: string, replace: replace}, $files: {add: string, remove: string}, $owner: {add: string, remove: string, replace: replace}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  $facebook: $facebook\n" +
			"  $headcount: $headcount\n" +
			"  $industry:\n" +
			"    - string\n" +
			"  $instagram: $instagram\n" +
			"  $lastFundingType: $lastFundingType\n" +
			"  $linkedIn: $linkedIn\n" +
			"  $name: $name\n" +
			"  $primaryAddress:\n" +
			"    city: city\n" +
			"    country: country\n" +
			"    latitude: 0\n" +
			"    longitude: 0\n" +
			"    postalCode: postalCode\n" +
			"    state: state\n" +
			"    street: street\n" +
			"    street2: street2\n" +
			"  $twitter: $twitter\n" +
			"  $website:\n" +
			"    - string\n" +
			"relationships:\n" +
			"  $account-slack-channel:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $contact:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n" +
			"  $files:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"  $owner:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"account", "update",
			"--id", "id",
		)
	})
}

func TestAccountList(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "list",
			"--fields", "fields",
			"--filter", `{"field": "$name", "value": "name"}`,
			"--limit", "1",
			"--offset", "0",
			"--sort", "$createdAt",
			"--status", "active",
		)
	})
}

func TestAccountDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "delete",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(accountDelete)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "delete",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"account", "delete",
			"--id", "id",
		)
	})
}

func TestAccountCreatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "create-pipeline",
			"--name", "name",
			"--description", "description",
			"--forecast-enabled=true",
			"--slug", "slug",
			"--stage", "{category: ACTIVE, color: RED, icon: BACKLOG, label: x, id: id, description: description, forecastPercentage: 0}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(accountCreatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "create-pipeline",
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
			"account", "create-pipeline",
		)
	})
}

func TestAccountDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "definitions",
			"--include-archived=true",
		)
	})
}

func TestAccountDeletePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "delete-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(accountDeletePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "delete-pipeline",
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
			"account", "delete-pipeline",
			"--id", "id",
			"--dry-run=true",
		)
	})
}

func TestAccountFieldHistory(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "field-history",
			"--id", "id",
			"--field-key", "fieldKey",
			"--after", "after",
			"--limit", "1",
		)
	})
}

func TestAccountRestore(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "restore",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(accountRestore)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "restore",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"account", "restore",
			"--id", "id",
		)
	})
}

func TestAccountUpdateDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "update-definitions",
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
			"account", "update-definitions",
		)
	})
}

func TestAccountUpdatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "update-pipeline",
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
		requestflag.CheckInnerFlags(accountUpdatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"account", "update-pipeline",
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
			"account", "update-pipeline",
			"--id", "id",
			"--dry-run=true",
			"--force=true",
		)
	})
}
