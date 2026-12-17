// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestObjectCreate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "create",
			"--entity-slug", "entitySlug",
			"--fields", "{foo: string}",
			"--relationships", "{foo: string}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  foo: string\n" +
			"relationships:\n" +
			"  foo: string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "create",
			"--entity-slug", "entitySlug",
		)
	})
}

func TestObjectRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "retrieve",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})
}

func TestObjectUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "update",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--fields", "{foo: string}",
			"--relationships", "{foo: {add: string, remove: string, replace: replace}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"fields:\n" +
			"  foo: string\n" +
			"relationships:\n" +
			"  foo:\n" +
			"    add: string\n" +
			"    remove: string\n" +
			"    replace: replace\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "update",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})
}

func TestObjectList(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "list",
			"--entity-slug", "entitySlug",
			"--fields", "fields",
			"--filter", `{"field": "$name", "value": "name"}`,
			"--limit", "1",
			"--offset", "0",
			"--sort", "$createdAt",
			"--status", "active",
		)
	})
}

func TestObjectDelete(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "delete",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(objectDelete)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "delete",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "delete",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})
}

func TestObjectArchiveType(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "archive-type",
			"--entity-slug", "entitySlug",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(objectArchiveType)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "archive-type",
			"--entity-slug", "entitySlug",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "archive-type",
			"--entity-slug", "entitySlug",
		)
	})
}

func TestObjectCreatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "create-pipeline",
			"--entity-slug", "entitySlug",
			"--name", "name",
			"--description", "description",
			"--forecast-enabled=true",
			"--slug", "slug",
			"--stage", "{category: ACTIVE, color: RED, icon: BACKLOG, label: x, id: id, description: description, forecastPercentage: 0}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(objectCreatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "create-pipeline",
			"--entity-slug", "entitySlug",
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
			"object", "create-pipeline",
			"--entity-slug", "entitySlug",
		)
	})
}

func TestObjectCreateType(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "create-type",
			"--label-singular", "labelSingular",
			"--slug", "slug",
			"--description", "description",
			"--icon", "Add",
			"--label-plural", "labelPlural",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"labelSingular: labelSingular\n" +
			"slug: slug\n" +
			"description: description\n" +
			"icon: Add\n" +
			"labelPlural: labelPlural\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "create-type",
		)
	})
}

func TestObjectDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "definitions",
			"--entity-slug", "entitySlug",
			"--include-archived=true",
		)
	})
}

func TestObjectDeletePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "delete-pipeline",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--dry-run=true",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(objectDeletePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "delete-pipeline",
			"--entity-slug", "entitySlug",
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
			"object", "delete-pipeline",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--dry-run=true",
		)
	})
}

func TestObjectFieldHistory(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "field-history",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--field-key", "fieldKey",
			"--after", "after",
			"--limit", "1",
		)
	})
}

func TestObjectListDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "list-definitions",
		)
	})
}

func TestObjectRestore(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "restore",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--body", "{}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(objectRestore)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "restore",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("{}")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "restore",
			"--entity-slug", "entitySlug",
			"--id", "id",
		)
	})
}

func TestObjectRetrieveSettings(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "retrieve-settings",
			"--entity-slug", "entitySlug",
			"--include-archived=true",
		)
	})
}

func TestObjectUpdateDefinitions(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "update-definitions",
			"--entity-slug", "entitySlug",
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
			"object", "update-definitions",
			"--entity-slug", "entitySlug",
		)
	})
}

func TestObjectUpdatePipeline(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "update-pipeline",
			"--entity-slug", "entitySlug",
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
		requestflag.CheckInnerFlags(objectUpdatePipeline)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "update-pipeline",
			"--entity-slug", "entitySlug",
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
			"object", "update-pipeline",
			"--entity-slug", "entitySlug",
			"--id", "id",
			"--dry-run=true",
			"--force=true",
		)
	})
}

func TestObjectUpdateSettings(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"object", "update-settings",
			"--entity-slug", "entitySlug",
			"--description", "description",
			"--icon", "Add",
			"--label-plural", "labelPlural",
			"--label-singular", "labelSingular",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"description: description\n" +
			"icon: Add\n" +
			"labelPlural: labelPlural\n" +
			"labelSingular: labelSingular\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"object", "update-settings",
			"--entity-slug", "entitySlug",
		)
	})
}
