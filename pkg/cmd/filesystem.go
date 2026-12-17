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

var filesystemRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "A file returns its entry with a temporary download `url` and `expiresAt`. A\nfolder lists its direct children, folders first, then by name; going deeper\ntakes another request per folder. A path without a trailing `/` resolves to a\nfile first, then a folder.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filesystem-path",
			Usage:     "Path below `/v1/filesystem/`, such as `knowledge/workspace/sales/pricing.md`. End it with `/` to name a folder.",
			Required:  true,
			PathParam: "filesystemPath",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Folder listings only. `nextCursor` from the previous page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Folder listings only. Defaults to 100, maximum 1000.",
			QueryPath: "limit",
		},
	},
	Action:          handleFilesystemRetrieve,
	HideHelpCommand: true,
}

var filesystemDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes the file, or the folder and everything below it. A folder path must end\nin `/`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filesystem-path",
			Usage:     "Path below `/v1/filesystem/`, such as `knowledge/workspace/sales/pricing.md`. End it with `/` to name a folder.",
			Required:  true,
			PathParam: "filesystemPath",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleFilesystemDelete,
	HideHelpCommand: true,
}

var filesystemListRoots = cli.Command{
	Name:            "list-roots",
	Usage:           "Lists the fixed roots, `knowledge/` and `skills/`.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleFilesystemListRoots,
	HideHelpCommand: true,
}

var filesystemMove = cli.Command{
	Name:    "move",
	Usage:   "Moves the file or folder to `path`. A folder moves its whole subtree, and its\npath must end in `/`. Not atomic: each file is copied, then deleted, and files\nthat failed are listed in `failed`. A destination file or folder that already\nexists returns `409`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filesystem-path",
			Usage:     "Path below `/v1/filesystem/`, such as `knowledge/workspace/sales/pricing.md`. End it with `/` to name a folder.",
			Required:  true,
			PathParam: "filesystemPath",
		},
		&requestflag.Flag[string]{
			Name:     "path",
			Usage:    "The new path, such as `knowledge/workspace/2027/pricing.md`.",
			Required: true,
			BodyPath: "path",
		},
	},
	Action:          handleFilesystemMove,
	HideHelpCommand: true,
}

func handleFilesystemRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("filesystem-path") && len(unusedArgs) > 0 {
		cmd.Set("filesystem-path", unusedArgs[0])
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

	params := githubcomlightfldlightfieldgo.FilesystemGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Filesystem.Get(
		ctx,
		cmd.Value("filesystem-path").(string),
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
		Title:          "filesystem retrieve",
		Transform:      transform,
	})
}

func handleFilesystemDelete(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("filesystem-path") && len(unusedArgs) > 0 {
		cmd.Set("filesystem-path", unusedArgs[0])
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

	params := githubcomlightfldlightfieldgo.FilesystemDeleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Filesystem.Delete(
		ctx,
		cmd.Value("filesystem-path").(string),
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
		Title:          "filesystem delete",
		Transform:      transform,
	})
}

func handleFilesystemListRoots(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Filesystem.ListRoots(ctx, options...)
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
		Title:          "filesystem list-roots",
		Transform:      transform,
	})
}

func handleFilesystemMove(ctx context.Context, cmd *cli.Command) error {
	client := githubcomlightfldlightfieldgo.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("filesystem-path") && len(unusedArgs) > 0 {
		cmd.Set("filesystem-path", unusedArgs[0])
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

	params := githubcomlightfldlightfieldgo.FilesystemMoveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Filesystem.Move(
		ctx,
		cmd.Value("filesystem-path").(string),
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
		Title:          "filesystem move",
		Transform:      transform,
	})
}
