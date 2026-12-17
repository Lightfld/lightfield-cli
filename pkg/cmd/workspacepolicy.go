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

var workspacePolicyRetrieve = cli.Command{
	Name:            "retrieve",
	Usage:           "Returns the rules the workspace sets on itself. `config` is the config lock:\nwhich access (the app, agents, API keys) may change configuration.\n`config.areas.<area>.edit` overrides `config.edit` for the data model or\nautomations; an area not listed, or an access an area leaves out, follows the\nroot rule. `config.areas.connectedAccounts.edit`,\n`config.areas.connections.edit` are stored and returned but not enforced yet. A\nchange to the lock itself, connected account settings included, always follows\n`config.edit`. `config.areas.connectedAccounts.settings` sets, per mail and\ncalendar setting, the loosest value a member may choose (`limit`) and the value\na newly connected account starts with (`defaultValue`). A workspace that never\nset it returns every access `ALLOWED` to owners and admins\n(`role.limit: ADMIN`), with `updatedAt` and `updatedBy` null. The response's\n`config` can be sent back as the POST body's `config`. With a plan that includes\nworkspace policies, the workspace owner can also change the lock in the app;\nwithout one, the policy can be read here but not changed.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleWorkspacePolicyRetrieve,
	HideHelpCommand: true,
}

var workspacePolicyUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Updates the workspace’s policies. Each access sent in `edit` (`ui`, `agent`,\n`api`) replaces the current one whole, including `agent.channels`, where a\nchannel left out is removed; an access left out keeps its current value, so a\nrequest can’t open an access it doesn’t mention. Each area sent in `areas`\nreplaces that area’s overrides whole; `null` removes them, and an area left out\nkeeps its current value. `areas.connectedAccounts.edit`,\n`areas.connections.edit` are stored but not enforced yet. Sending every access\n`ALLOWED` with no `role` is refused (400), since nothing may open past the\ndefault. UI, Agent and API role limits can be `OWNER` or `ADMIN` at root or in\nan area, including per-agent-channel limits; the limit on the most specific\naccess that sets a status applies (a role set without a status only narrows it),\nso an access that sets `ALLOWED` needs its own role. Sending what is already set\nchanges nothing and returns an empty `diff`. When two requests arrive at once,\nthe last one wins for each access both send. Returns the policies as GET does,\nplus `diff`, a JSON Patch (RFC 6902) that turns the old policies into the new\nones.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "config",
			Usage:    "The accesses and areas to change. Send every access `ALLOWED`, and `null` for every area, to unlock.",
			Required: true,
			BodyPath: "config",
		},
	},
	Action:          handleWorkspacePolicyUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"config": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "config.areas",
			Usage:      "Overrides of root `edit` for one area of configuration. An area without overrides follows root `edit`.",
			InnerField: "areas",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "config.edit",
			Usage:      "Who may change configuration. An access left out keeps its current value; one sent replaces it whole, including `agent.channels`. Covers all configuration the API can change: data model (objects, fields, relationships, pipelines, validation rules, permissions), automations (except a member’s own personal automations, created or edited through their Assistant) and connected account settings.",
			InnerField: "edit",
		},
	},
})

func handleWorkspacePolicyRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.WorkspacePolicy.Get(ctx, options...)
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
		Title:          "workspace-policy retrieve",
		Transform:      transform,
	})
}

func handleWorkspacePolicyUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.WorkspacePolicyUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.WorkspacePolicy.Update(ctx, params, options...)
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
		Title:          "workspace-policy update",
		Transform:      transform,
	})
}
