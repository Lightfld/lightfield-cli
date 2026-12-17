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

var opportunityCreate = cli.Command{
	Name:    "create",
	Usage:   "Creates a new opportunity record. The `$name` field and the `$account`\nrelationship are required.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field values for the new opportunity. System fields use a `$` prefix (e.g. `$name`, `$stage`); custom attributes use their bare slug. Required: `$name` (string). `$stage` accepts an option ID or label when provided. Fields of type `SINGLE_SELECT` or `MULTI_SELECT` accept either an option ID or label from the field's `typeConfiguration.options` — call the <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u> to discover available fields and options. See <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for value type details.\n\nRead definitions for the object type’s configured `$pipeline` and `$stage` fields and options. See <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u> for write rules.",
			Required: true,
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationships to set on the new opportunity. System relationships use a `$` prefix (e.g. `$account`, `$owner`); custom relationships use their bare slug. `$account` is required. Each value is a single entity ID or an array of IDs. Call the <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u> to list available relationship keys.",
			Required: true,
			BodyPath: "relationships",
		},
	},
	Action:          handleOpportunityCreate,
	HideHelpCommand: true,
}

var opportunityRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves a single opportunity by its ID. A record you may see by name only is\nreturned as `{ id, restricted: { name, reason } }`, with no `fields` or\n`relationships`; check for `restricted` before reading them.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the opportunity to retrieve.",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleOpportunityRetrieve,
	HideHelpCommand: true,
}

var opportunityUpdate = cli.Command{
	Name:    "update",
	Usage:   "Updates an existing opportunity by ID. Only included fields and relationships\nare modified.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the opportunity to update.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field values to update — only provided fields are modified; omitted fields are left unchanged. System fields use a `$` prefix (e.g. `$name`, `$stage`); custom attributes use their bare slug. `SINGLE_SELECT` and `MULTI_SELECT` fields accept an option ID or label — call the <u>[definitions endpoint](/api/resources/opportunity/methods/definitions)</u> for available options. See <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for value type details.\n\nRead definitions for the object type’s configured `$pipeline` and `$stage` fields and options. See <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u> for write rules.",
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationship operations to apply. System relationships use a `$` prefix (e.g. `$owner`, `$champion`). Each value is an operation object with `add`, `remove`, or `replace`.",
			BodyPath: "relationships",
		},
	},
	Action:          handleOpportunityUpdate,
	HideHelpCommand: true,
}

var opportunityList = cli.Command{
	Name:    "list",
	Usage:   "Returns a paginated list of opportunities. Results are sorted by when the record\nwas created in Lightfield (`createdAt`), newest first, unless you set `sort`;\nsort by `$updatedAt` to poll for changes. Filter with `field[operator]=value`\nparameters, which must all match, or with a JSON `filter` for `or` logic and\nnested groups. Use `fields` to return only the fields you need, which makes\nlarge pulls much smaller. Each page holds only the records you can currently\nread, so a page can contain fewer records than `limit`, or none, while more\nremain, and `totalCount` can include records you can no longer read. To read\nevery record, keep advancing `offset` by `limit` until it reaches `totalCount`;\ndo not stop at a short or empty page. Use `offset` and `limit` to paginate\nthrough results, and `$field` query parameters to filter. To list the\nopportunities on a given account, filter by the `$account` relationship — e.g.\n`?$account=acc_123` (`?$account[-equal]=acc_123` excludes them instead).",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityList,
	HideHelpCommand: true,
}

var opportunityDelete = cli.Command{
	Name:    "delete",
	Usage:   "Moves an opportunity to the trash. The opportunity is soft-deleted and may be\nrestored from the Lightfield UI. Associated tasks, notes, and meetings are not\ndeleted.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the opportunity to delete.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleOpportunityDelete,
	HideHelpCommand: true,
}

var opportunityCreatePipeline = requestflag.WithInnerFlags(cli.Command{
	Name:    "create-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityCreatePipeline,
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

var opportunityDefinitions = cli.Command{
	Name:    "definitions",
	Usage:   "Returns the schema for all field and relationship definitions available on\nopportunities, including both system-defined and custom fields. Useful for\nunderstanding the shape of opportunity data before creating or updating records.\nSee <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u>\nfor more details.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Include archived field and relationship definitions, and those of an archived custom object type or whose other end is one. Defaults to false.",
			Default:   false,
			QueryPath: "includeArchived",
		},
	},
	Action:          handleOpportunityDefinitions,
	HideHelpCommand: true,
}

var opportunityDeletePipeline = cli.Command{
	Name:    "delete-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityDeletePipeline,
	HideHelpCommand: true,
}

var opportunityFieldHistory = cli.Command{
	Name:    "field-history",
	Usage:   "Returns the value-change history for a single field on a record, newest first.\nConsecutive identical values are collapsed. History is cursor-paginated: pass\n`nextCursor` from the previous response as `after` to page through older values.\nOnly attribute-backed fields (custom attributes and attribute-backed system\nfields) have history — column-backed system fields return an error. A record you\nmay see by name only has no visible history and returns 404, like a record that\ndoes not exist.",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityFieldHistory,
	HideHelpCommand: true,
}

var opportunityRestore = cli.Command{
	Name:    "restore",
	Usage:   "Restores a trashed opportunity, bringing it back to active. Find trashed\nopportunities via `GET /v1/opportunities?status=trashed`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the opportunity to restore.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleOpportunityRestore,
	HideHelpCommand: true,
}

var opportunityUpdateDefinitions = cli.Command{
	Name:    "update-definitions",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityUpdateDefinitions,
	HideHelpCommand: true,
}

var opportunityUpdatePipeline = requestflag.WithInnerFlags(cli.Command{
	Name:    "update-pipeline",
	Usage:   "> [!WARNING] This endpoint is in Preview. Its parameters and response schemas\n> may change, including breaking changes, as we incorporate feedback.",
	Suggest: true,
	Flags: []cli.Flag{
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
	Action:          handleOpportunityUpdatePipeline,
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

func handleOpportunityCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.New(ctx, params, options...)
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
		Title:          "opportunity create",
		Transform:      transform,
	})
}

func handleOpportunityRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "opportunity retrieve",
		Transform:      transform,
	})
}

func handleOpportunityUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.Update(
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
		Title:          "opportunity update",
		Transform:      transform,
	})
}

func handleOpportunityList(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.List(ctx, params, options...)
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
		Title:          "opportunity list",
		Transform:      transform,
	})
}

func handleOpportunityDelete(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.Delete(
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
		Title:          "opportunity delete",
		Transform:      transform,
	})
}

func handleOpportunityCreatePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityNewPipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.NewPipeline(ctx, params, options...)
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
		Title:          "opportunity create-pipeline",
		Transform:      transform,
	})
}

func handleOpportunityDefinitions(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.Definitions(ctx, params, options...)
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
		Title:          "opportunity definitions",
		Transform:      transform,
	})
}

func handleOpportunityDeletePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityDeletePipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.DeletePipeline(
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
		Title:          "opportunity delete-pipeline",
		Transform:      transform,
	})
}

func handleOpportunityFieldHistory(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityFieldHistoryParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.FieldHistory(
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
		Title:          "opportunity field-history",
		Transform:      transform,
	})
}

func handleOpportunityRestore(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityRestoreParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.Restore(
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
		Title:          "opportunity restore",
		Transform:      transform,
	})
}

func handleOpportunityUpdateDefinitions(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityUpdateDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.UpdateDefinitions(ctx, params, options...)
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
		Title:          "opportunity update-definitions",
		Transform:      transform,
	})
}

func handleOpportunityUpdatePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.OpportunityUpdatePipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Opportunity.UpdatePipeline(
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
		Title:          "opportunity update-pipeline",
		Transform:      transform,
	})
}
