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

var accountCreate = cli.Command{
	Name:    "create",
	Usage:   "Creates a new account record. The `$name` field is required.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field values for the new account. System fields use a `$` prefix (e.g. `$name`, `$website`); custom attributes use their bare slug (e.g. `tier`, `renewalDate`). Required: `$name` (string). `$website` and `$industry` take a list of strings, even for one value: URLs for `$website` (`[\"https://acme.com\"]`, not `\"https://acme.com\"`), option IDs or labels for `$industry`. `$primaryAddress` is an object `{ street, city, state, postalCode, country, … }`, not a plain string. Fields of type `SINGLE_SELECT` or `MULTI_SELECT` accept either an option ID or label from the field's `typeConfiguration.options` — call the <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> to discover available fields and options. See <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for value type details.\n\nRead definitions for the object type’s configured `$pipeline` and `$stage` fields and options. See <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u> for write rules.",
			Required: true,
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationships to set on the new account. System relationships use a `$` prefix (e.g. `$owner`, `$contact`); custom relationships use their bare slug. Each value is a single entity ID or an array of IDs. Call the <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> to list available relationship keys.",
			BodyPath: "relationships",
		},
		&requestflag.Flag[bool]{
			Name:     "skip-enrichment",
			Usage:    "Skip background data enrichment and the AI account summary generated at creation. Linking contacts to the account still refreshes its summary. Defaults to false. Enrichment is a metered event, so when bulk-loading 50 or more records that do not require additional enrichment, we recommend `true`.",
			BodyPath: "skipEnrichment",
		},
	},
	Action:          handleAccountCreate,
	HideHelpCommand: true,
}

var accountRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves a single account by its ID. A record you may see by name only is\nreturned as `{ id, restricted: { name, reason } }`, with no `fields` or\n`relationships`; check for `restricted` before reading them.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the account to retrieve.",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleAccountRetrieve,
	HideHelpCommand: true,
}

var accountUpdate = cli.Command{
	Name:    "update",
	Usage:   "Updates an existing account by ID. Only included fields and relationships are\nmodified.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the account to update.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "fields",
			Usage:    "Field values to update — only provided fields are modified; omitted fields are left unchanged. System fields use a `$` prefix (e.g. `$name`); custom attributes use their bare slug. `$website` and `$industry` take a list of strings, even for one value: URLs for `$website` (`[\"https://acme.com\"]`, not `\"https://acme.com\"`), option IDs or labels for `$industry`. `$primaryAddress` is an object `{ street, city, state, postalCode, country, … }`, not a plain string. `SINGLE_SELECT` and `MULTI_SELECT` fields accept an option ID or label — call the <u>[definitions endpoint](/api/resources/account/methods/definitions)</u> for available options. See <u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for value type details.\n\nRead definitions for the object type’s configured `$pipeline` and `$stage` fields and options. See <u>[Pipelines and stages](/using-the-api/fields-and-relationships/#pipelines-and-stages)</u> for write rules.",
			BodyPath: "fields",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "relationships",
			Usage:    "Relationship operations to apply. System relationships use a `$` prefix (e.g. `$owner`, `$contact`). Each value is an operation object with `add`, `remove`, or `replace`.",
			BodyPath: "relationships",
		},
	},
	Action:          handleAccountUpdate,
	HideHelpCommand: true,
}

var accountList = cli.Command{
	Name:    "list",
	Usage:   "Returns a paginated list of accounts. Results are sorted by when the record was\ncreated in Lightfield (`createdAt`), newest first, unless you set `sort`; sort\nby `$updatedAt` to poll for changes. Filter with `field[operator]=value`\nparameters, which must all match, or with a JSON `filter` for `or` logic and\nnested groups. Use `fields` to return only the fields you need, which makes\nlarge pulls much smaller. Each page holds only the records you can currently\nread, so a page can contain fewer records than `limit`, or none, while more\nremain, and `totalCount` can include records you can no longer read. To read\nevery record, keep advancing `offset` by `limit` until it reaches `totalCount`;\ndo not stop at a short or empty page. Use `offset` and `limit` to paginate\nthrough results, and `$field` query parameters to filter. Pass `status=trashed`\nto list accounts currently in the trash instead of live records. Listing trashed\nrecords additionally requires the `accounts:restore` scope. See\n<u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information\nabout <u>[pagination](/using-the-api/list-endpoints/#pagination)</u> and\n<u>[filtering](/using-the-api/list-endpoints/#filtering)</u>.",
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
	Action:          handleAccountList,
	HideHelpCommand: true,
}

var accountDelete = cli.Command{
	Name:    "delete",
	Usage:   "Moves an account to the trash. The account is soft-deleted and may be restored\nfrom the Lightfield UI. Associated contacts, tasks, and notes are not deleted;\nmanage their lifecycle via their own endpoints.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the account to delete.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleAccountDelete,
	HideHelpCommand: true,
}

var accountCreatePipeline = requestflag.WithInnerFlags(cli.Command{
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
	Action:          handleAccountCreatePipeline,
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

var accountDefinitions = cli.Command{
	Name:    "definitions",
	Usage:   "Returns the schema for all field and relationship definitions available on\naccounts, including both system-defined and custom fields. Useful for\nunderstanding the shape of account data before creating or updating records. See\n<u>[Fields and relationships](/using-the-api/fields-and-relationships/)</u> for\nmore details.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:      "include-archived",
			Usage:     "Include archived field and relationship definitions, and those of an archived custom object type or whose other end is one. Defaults to false.",
			Default:   false,
			QueryPath: "includeArchived",
		},
	},
	Action:          handleAccountDefinitions,
	HideHelpCommand: true,
}

var accountDeletePipeline = cli.Command{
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
	Action:          handleAccountDeletePipeline,
	HideHelpCommand: true,
}

var accountFieldHistory = cli.Command{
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
	Action:          handleAccountFieldHistory,
	HideHelpCommand: true,
}

var accountRestore = cli.Command{
	Name:    "restore",
	Usage:   "Restores a trashed account, bringing it back to active. Find trashed accounts\nvia `GET /v1/accounts?status=trashed`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the account to restore.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleAccountRestore,
	HideHelpCommand: true,
}

var accountUpdateDefinitions = cli.Command{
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
	Action:          handleAccountUpdateDefinitions,
	HideHelpCommand: true,
}

var accountUpdatePipeline = requestflag.WithInnerFlags(cli.Command{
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
	Action:          handleAccountUpdatePipeline,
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

func handleAccountCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.New(ctx, params, options...)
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
		Title:          "account create",
		Transform:      transform,
	})
}

func handleAccountRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Account.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "account retrieve",
		Transform:      transform,
	})
}

func handleAccountUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.Update(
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
		Title:          "account update",
		Transform:      transform,
	})
}

func handleAccountList(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.List(ctx, params, options...)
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
		Title:          "account list",
		Transform:      transform,
	})
}

func handleAccountDelete(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.Delete(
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
		Title:          "account delete",
		Transform:      transform,
	})
}

func handleAccountCreatePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountNewPipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.NewPipeline(ctx, params, options...)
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
		Title:          "account create-pipeline",
		Transform:      transform,
	})
}

func handleAccountDefinitions(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.Definitions(ctx, params, options...)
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
		Title:          "account definitions",
		Transform:      transform,
	})
}

func handleAccountDeletePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountDeletePipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.DeletePipeline(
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
		Title:          "account delete-pipeline",
		Transform:      transform,
	})
}

func handleAccountFieldHistory(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountFieldHistoryParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.FieldHistory(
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
		Title:          "account field-history",
		Transform:      transform,
	})
}

func handleAccountRestore(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountRestoreParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.Restore(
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
		Title:          "account restore",
		Transform:      transform,
	})
}

func handleAccountUpdateDefinitions(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountUpdateDefinitionsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.UpdateDefinitions(ctx, params, options...)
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
		Title:          "account update-definitions",
		Transform:      transform,
	})
}

func handleAccountUpdatePipeline(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.AccountUpdatePipelineParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Account.UpdatePipeline(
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
		Title:          "account update-pipeline",
		Transform:      transform,
	})
}
