// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/Lightfld/lightfield-cli/internal/apiquery"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
	"github.com/Lightfld/lightfield-go"
	"github.com/Lightfld/lightfield-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var objectCreate = cli.Command{
	Name:    "create",
	Usage:   "Creates a new record for the specified custom object type.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field names to values for the new record.",
			Required: true,
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationship names to entity ID(s) to associate.",
			BodyPath: "relationships",
		},
	},
	Action:          handleObjectCreate,
	HideHelpCommand: true,
}

var objectRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves a single record by ID for the specified custom object type. A record\nyou may see by name only is returned as `{ id, restricted: { name, reason } }`,\nwith no `fields` or `relationships`; check for `restricted` before reading them.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The ID of the record to retrieve.",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleObjectRetrieve,
	HideHelpCommand: true,
}

var objectUpdate = cli.Command{
	Name:    "update",
	Usage:   "Updates an existing record by ID for the specified custom object type. Only\nincluded fields and relationships are modified.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The ID of the record to update.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field names to values. Only provided fields are modified.",
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationship names to operations (`add`, `remove`, or `replace`).",
			BodyPath: "relationships",
		},
	},
	Action:          handleObjectUpdate,
	HideHelpCommand: true,
}

var objectList = cli.Command{
	Name:    "list",
	Usage:   "Returns a paginated list of records for the specified custom object type.\nResults are sorted by when the record was created in Lightfield (`createdAt`),\nnewest first, unless you set `sort`; sort by `$updatedAt` to poll for changes.\nFilter with `field[operator]=value` parameters, which must all match, or with a\nJSON `filter` for `or` logic and nested groups. Use `fields` to return only the\nfields you need, which makes large pulls much smaller. Each page holds only the\nrecords you can currently read, so a page can contain fewer records than\n`limit`, or none, while more remain, and `totalCount` can include records you\ncan no longer read. To read every record, keep advancing `offset` by `limit`\nuntil it reaches `totalCount`; do not stop at a short or empty page. Use\n`offset` and `limit` to paginate through results, and `$field` query parameters\nto filter. Pass `status=trashed` to list trashed records instead (requires\n`custom_objects:restore`). See\n<u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information\nabout <u>[pagination](/using-the-api/list-endpoints/#pagination)</u> and\n<u>[filtering](/using-the-api/list-endpoints/#filtering)</u>.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "fields",
			Usage:     "Comma-separated field and relationship keys to return, keyed as in the record (`$name,$stage,region`). Each record then holds only these in `fields` and `relationships`; `id`, timestamps and `httpLink` are always returned. Omit to return every field. Selecting fewer fields makes large pulls much smaller.",
			QueryPath: "fields",
		},
		&requestflag.Flag[string]{
			Name:      "filter",
			Usage:     "A JSON filter tree, for `or` logic or nested groups: one condition `{\"field\": \"$stage\", \"operator\": \"equal\", \"value\": \"Proposal\"}`, or an `and` / `or` group whose items are conditions or one more level of groups, e.g. `{\"or\": [{\"field\": \"$stage\", \"value\": \"Proposal\"}, {\"field\": \"$stage\", \"value\": \"Negotiation\"}]}`. `operator` defaults to `equal`, or `contains` for a field that holds several values; prefix it with `-` to negate. At most 25 conditions. URL-encode the JSON. It is ANDed with any `field[operator]=value` parameters.",
			QueryPath: "filter",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of records to return. Defaults to 25, maximum 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "offset",
			Usage:     "Number of records to skip for pagination. Defaults to 0.",
			QueryPath: "offset",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Result order: `$createdAt` or `$updatedAt`, oldest first, or prefixed with `-` for newest first. Defaults to `-$createdAt`. Use `$updatedAt` to process changes oldest first.",
			QueryPath: "sort",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Which records to return by trash state. Defaults to \"active\". Use \"trashed\" to list records currently in the trash; this additionally requires this resource's `restore` scope.",
			QueryPath: "status",
		},
	},
	Action:          handleObjectList,
	HideHelpCommand: true,
}

var objectDelete = cli.Command{
	Name:    "delete",
	Usage:   "Moves a custom object record to the trash. The record is soft-deleted and may be\nrestored with `POST /v1/objects/{entitySlug}/values/{id}/restore`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The ID of the record to delete.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleObjectDelete,
	HideHelpCommand: true,
}

var objectArchiveType = cli.Command{
	Name:    "archive-type",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "Slug of the custom object definition to archive.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleObjectArchiveType,
	HideHelpCommand: true,
}

var objectCreatePipeline = requestflag.WithInnerFlags(cli.Command{
	Name:    "create-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Display name of the pipeline, unique among pipelines on the object type.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description of the pipeline. Send null to clear it; an empty or whitespace-only string returns 422.",
			BodyPath: "description",
		},
		&requestflag.Flag[bool]{
			Name:     "forecast-enabled",
			Usage:    "Whether stages carry a forecast. Defaults to false.",
			BodyPath: "forecastEnabled",
		},
		&requestflag.Flag[string]{
			Name:     "slug",
			Usage:    "Key of the pipeline, fixed once created. A slug another pipeline on the object type already has is refused with 409 `crm.pipeline.slug_taken`, so a create sent again after a lost response is recognized. Derived from `name` when left out.",
			BodyPath: "slug",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "stage",
			Usage:    "Stages in display order. Defaults to none.",
			BodyPath: "stages",
		},
	},
	Action:          handleObjectCreatePipeline,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"stage": {
		&requestflag.InnerFlag[string]{
			Name:       "stage.category",
			Usage:      "Lifecycle group of the stage, in-progress (`ACTIVE`) or done (`COMPLETED`).",
			InnerField: "category",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.color",
			Usage:      "Color the stage is displayed in.",
			InnerField: "color",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.icon",
			Usage:      "Icon the stage is displayed with.",
			InnerField: "icon",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.label",
			Usage:      "Display name of the stage.",
			InnerField: "label",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.id",
			Usage:      "Omit the ID to create a new stage with a random UUIDv4. To keep or edit a stage, send its published ID. A caller-chosen ID starts with `opt_` followed by either a UUID in any letter case or groups of lowercase letters and digits separated by single hyphens or underscores. The ID must be unique on the object type, ignoring case, hyphens, and underscores.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "stage.description",
			Usage:      "Description of the stage. Null clears it.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[*float64]{
			Name:       "stage.forecast-percentage",
			Usage:      "Forecast weighting from 0 to 100. Only allowed when `forecastEnabled`. Null clears it.",
			InnerField: "forecastPercentage",
		},
	},
})

var objectCreateType = cli.Command{
	Name:    "create-type",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "label-singular",
			Usage:    "Singular display label.",
			Required: true,
			BodyPath: "labelSingular",
		},
		&requestflag.Flag[string]{
			Name:     "slug",
			Usage:    "Unique custom object slug within the workspace. Immutable after creation.",
			Required: true,
			BodyPath: "slug",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description of the custom object type, or null.",
			BodyPath: "description",
		},
		&requestflag.Flag[*string]{
			Name:     "icon",
			Usage:    "Display icon, or null to use the default.",
			BodyPath: "icon",
		},
		&requestflag.Flag[*string]{
			Name:     "label-plural",
			Usage:    "Plural label. Defaults to the pluralized singular label when omitted or null.",
			BodyPath: "labelPlural",
		},
	},
	Action:          handleObjectCreateType,
	HideHelpCommand: true,
}

var objectDefinitions = cli.Command{
	Name:    "definitions",
	Usage:   "Returns field and relationship definitions for the specified custom object type.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Include archived field and relationship definitions, and those of an archived custom object type or whose other end is one. Defaults to false.",
			Default:   false,
			QueryPath: "includeArchived",
		},
	},
	Action:          handleObjectDefinitions,
	HideHelpCommand: true,
}

var objectDeletePipeline = cli.Command{
	Name:    "delete-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The pipeline, by its `id` (`pd_…`) or its `slug` (e.g. `$default-pipeline`).",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[bool]{
			Name:      "dry-run",
			Usage:     "Check the request and count the records it would clear, without changing anything. Defaults to false.",
			Default:   false,
			QueryPath: "dryRun",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleObjectDeletePipeline,
	HideHelpCommand: true,
}

var objectFieldHistory = cli.Command{
	Name:    "field-history",
	Usage:   "Returns the value-change history for a single field on a record, newest first.\nConsecutive identical values are collapsed. History is cursor-paginated: pass\n`nextCursor` from the previous response as `after` to page through older values.\nOnly attribute-backed fields (custom attributes and attribute-backed system\nfields) have history — column-backed system fields return an error. A record you\nmay see by name only has no visible history and returns 404, like a record that\ndoes not exist.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the record.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "field-key",
			Usage:     "Field key whose value history to return. System fields use a `$` prefix (e.g. `$status`); custom attributes use their bare slug.",
			Required:  true,
			PathParam: "fieldKey",
		},
		&requestflag.Flag[string]{
			Name:      "after",
			Usage:     "Cursor from a previous response’s `nextCursor` to fetch the next page.",
			QueryPath: "after",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of history entries to return. Defaults to 20, maximum 100.",
			QueryPath: "limit",
		},
	},
	Action:          handleObjectFieldHistory,
	HideHelpCommand: true,
}

var objectListDefinitions = cli.Command{
	Name:            "list-definitions",
	Usage:           "Returns all custom object types available to the caller, sorted alphabetically\nby `objectType`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleObjectListDefinitions,
	HideHelpCommand: true,
}

var objectRestore = cli.Command{
	Name:    "restore",
	Usage:   "Restores a trashed custom object record, bringing it back to active.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The ID of the record to restore.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleObjectRestore,
	HideHelpCommand: true,
}

var objectRetrieveSettings = cli.Command{
	Name:    "retrieve-settings",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Include archived definitions. Defaults to false.",
			QueryPath: "includeArchived",
		},
	},
	Action:          handleObjectRetrieveSettings,
	HideHelpCommand: true,
}

var objectUpdateDefinitions = cli.Command{
	Name:    "update-definitions",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "field-definitions",
			Usage:    "Field definitions to create or change, keyed by field key. A key that names no field creates one with that key, and needs `label` and `valueType`. `filter`, `fields` and `sort` can't be new keys, since list endpoints use them as query params. A key that names a field changes only the properties sent. `archived` archives or restores it. At most 10 definitions per request.",
			BodyPath: "fieldDefinitions",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationship-definitions",
			Usage:    "Relationship definitions to create or change, keyed by relationship key. Creating one needs `label`, `cardinality`, `objectType` and `inverse.cardinality`.",
			BodyPath: "relationshipDefinitions",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationship-group-definitions",
			Usage:    "Relationship group definitions to create or change, keyed by group key. Creating one needs `label` and `objectType`. Groups are written before relationships, so a relationship in the same request can name a new group.",
			BodyPath: "relationshipGroupDefinitions",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "validation-rules",
			Usage:    "Validation rules to create, replace or delete, keyed by rule key. A key that names no rule creates one. A rule sent replaces the stored one whole; null deletes it. Rules not sent are kept. Required fields are set with `required` on the field instead. All rule and `required` changes in a request are saved together, after the field and relationship writes, so a rule can use a field the same request creates.",
			BodyPath: "validationRules",
		},
	},
	Action:          handleObjectUpdateDefinitions,
	HideHelpCommand: true,
}

var objectUpdatePipeline = requestflag.WithInnerFlags(cli.Command{
	Name:    "update-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "The slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "The pipeline, by its `id` (`pd_…`) or its `slug` (e.g. `$default-pipeline`).",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[bool]{
			Name:      "dry-run",
			Usage:     "Check the request and count the records it would clear, without changing anything. Defaults to false.",
			Default:   false,
			QueryPath: "dryRun",
		},
		&requestflag.Flag[bool]{
			Name:      "force",
			Usage:     "Confirm deletion of existing stages omitted from the stage list. Not needed with `dryRun=true`.",
			Default:   false,
			QueryPath: "force",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description of the pipeline. Send null to clear it; an empty or whitespace-only string returns 422.",
			BodyPath: "description",
		},
		&requestflag.Flag[bool]{
			Name:     "forecast-enabled",
			Usage:    "Whether stages carry a forecast. Turning it off clears every stage forecast.",
			BodyPath: "forecastEnabled",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			BodyPath: "name",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "stage",
			Usage:    "The full stage list, in display order. Stages are matched by `id`. Omitted properties on a retained stage are preserved. Omitting an existing stage requires `force=true` to delete it and clear it from records.",
			BodyPath: "stages",
		},
	},
	Action:          handleObjectUpdatePipeline,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"stage": {
		&requestflag.InnerFlag[string]{
			Name:       "stage.id",
			Usage:      "Omit the ID to create a new stage with a random UUIDv4. To keep or edit a stage, send its published ID. A caller-chosen ID starts with `opt_` followed by either a UUID in any letter case or groups of lowercase letters and digits separated by single hyphens or underscores. The ID must be unique on the object type, ignoring case, hyphens, and underscores.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.category",
			Usage:      "Lifecycle group of the stage, in-progress (`ACTIVE`) or done (`COMPLETED`).",
			InnerField: "category",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.color",
			Usage:      "Color the stage is displayed in.",
			InnerField: "color",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "stage.description",
			Usage:      "Description of the stage. Null clears it.",
			InnerField: "description",
		},
		&requestflag.InnerFlag[*float64]{
			Name:       "stage.forecast-percentage",
			Usage:      "Forecast weighting from 0 to 100. Only allowed when `forecastEnabled`. Null clears it.",
			InnerField: "forecastPercentage",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.icon",
			Usage:      "Icon the stage is displayed with.",
			InnerField: "icon",
		},
		&requestflag.InnerFlag[string]{
			Name:       "stage.label",
			Usage:      "Display name of the stage.",
			InnerField: "label",
		},
	},
})

var objectUpdateSettings = cli.Command{
	Name:    "update-settings",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "entity-slug",
			Usage:     "Slug of the custom object type.",
			Required:  true,
			PathParam: "entitySlug",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "Description of the custom object type, or null.",
			BodyPath: "description",
		},
		&requestflag.Flag[*string]{
			Name:     "icon",
			Usage:    "Display icon, or null to use the default.",
			BodyPath: "icon",
		},
		&requestflag.Flag[*string]{
			Name:     "label-plural",
			Usage:    "Plural display label, or null.",
			BodyPath: "labelPlural",
		},
		&requestflag.Flag[string]{
			Name:     "label-singular",
			Usage:    "Singular display label.",
			BodyPath: "labelSingular",
		},
	},
	Action:          handleObjectUpdateSettings,
	HideHelpCommand: true,
}

func handleObjectCreate(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.New(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object create",
		Transform:      transform,
	})
}

func handleObjectRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectGetParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.Get(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object retrieve",
		Transform:      transform,
	})
}

func handleObjectUpdate(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectUpdateParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.Update(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object update",
		Transform:      transform,
	})
}

func handleObjectList(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.List(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object list",
		Transform:      transform,
	})
}

func handleObjectDelete(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectDeleteParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.Delete(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object delete",
		Transform:      transform,
	})
}

func handleObjectArchiveType(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectArchiveTypeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.ArchiveType(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object archive-type",
		Transform:      transform,
	})
}

func handleObjectCreatePipeline(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectNewPipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.NewPipeline(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object create-pipeline",
		Transform:      transform,
	})
}

func handleObjectCreateType(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectNewTypeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.NewType(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object create-type",
		Transform:      transform,
	})
}

func handleObjectDefinitions(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.Definitions(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object definitions",
		Transform:      transform,
	})
}

func handleObjectDeletePipeline(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectDeletePipelineParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.DeletePipeline(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object delete-pipeline",
		Transform:      transform,
	})
}

func handleObjectFieldHistory(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("field-key") && len(unusedArgs) > 0 {
		cmd.Set("field-key", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectFieldHistoryParams{
		EntitySlug: cmd.Value("entity-slug").(string),
		ID:         cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.FieldHistory(
		ctx,
		cmd.Value("field-key").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object field-history",
		Transform:      transform,
	})
}

func handleObjectListDefinitions(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.ListDefinitions(ctx, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object list-definitions",
		Transform:      transform,
	})
}

func handleObjectRestore(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectRestoreParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.Restore(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object restore",
		Transform:      transform,
	})
}

func handleObjectRetrieveSettings(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectGetSettingsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.GetSettings(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object retrieve-settings",
		Transform:      transform,
	})
}

func handleObjectUpdateDefinitions(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectUpdateDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.UpdateDefinitions(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object update-definitions",
		Transform:      transform,
	})
}

func handleObjectUpdatePipeline(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectUpdatePipelineParams{
		EntitySlug: cmd.Value("entity-slug").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.UpdatePipeline(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object update-pipeline",
		Transform:      transform,
	})
}

func handleObjectUpdateSettings(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-slug") && len(unusedArgs) > 0 {
		cmd.Set("entity-slug", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := githubcomlightfldlightfieldgo.ObjectUpdateSettingsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Object.UpdateSettings(
		ctx,
		cmd.Value("entity-slug").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "object update-settings",
		Transform:      transform,
	})
}
