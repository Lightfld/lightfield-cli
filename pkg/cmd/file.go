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

var fileCreate = cli.Command{
	Name:    "create",
	Usage:   "Creates a new file upload session and returns an upload URL.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "filename",
			Usage:    "Original filename.",
			Required: true,
			BodyPath: "filename",
		},
		&requestflag.Flag[string]{
			Name:     "mime-type",
			Usage:    "MIME type of the file. Must be allowed for the given purpose (if specified).",
			Required: true,
			BodyPath: "mimeType",
		},
		&requestflag.Flag[int64]{
			Name:     "size-bytes",
			Usage:    "Expected file size in bytes. Maximum 512 MB.",
			Required: true,
			BodyPath: "sizeBytes",
		},
		&requestflag.Flag[string]{
			Name:     "path",
			Usage:    "Required with `purpose: \"filesystem\"`, and rejected with any other purpose: the file path to write, such as `knowledge/workspace/sales/pricing.md` or `skills/user/my-skill/SKILL.md`. Completing the upload replaces any file already there, which also requires the `filesystem:update` scope. Requires the `filesystem:create` scope.",
			BodyPath: "path",
		},
		&requestflag.Flag[string]{
			Name:     "purpose",
			Usage:    "Optional validation hint. When provided, the server enforces purpose-specific MIME type and file size constraints. Use `meeting_transcript` for files that will be attached to a meeting as its transcript. Use `meeting_recording` for the audio or video of an uploaded meeting recording (MP4, WebM, QuickTime, MP3, M4A, WAV or OGG). Use `knowledge_user` or `knowledge_workspace` to stage an upload for the authenticated user or workspace. Completing the upload does not add it to Knowledge; promote it separately through the agent or Knowledge workflow. Use `contact_avatar` for an image that will be set as a contact photo through the contact `$profilePhotoUrl` field. Use `filesystem` with `path` to place the file in Knowledge or Skills when the upload completes; API keys need the `filesystem:create` scope selected, which a full-access key or sandbox session does not have. Only the API key or MCP user that created the upload can complete or read it, and file lists omit it. Not returned in responses.",
			BodyPath: "purpose",
		},
	},
	Action:          handleFileCreate,
	HideHelpCommand: true,
}

var fileRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves a single file by its ID.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the file to retrieve.",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleFileRetrieve,
	HideHelpCommand: true,
}

var fileList = cli.Command{
	Name:    "list",
	Usage:   "Returns a paginated list of files in your workspace. Results are sorted by when\nthe record was created in Lightfield (`createdAt`), newest first. Use `offset`\nand `limit` to paginate through results. See\n<u>[List endpoints](/using-the-api/list-endpoints/)</u> for more information\nabout pagination.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "after",
			Usage:     "With `recordId` and no `parentId`, the file id of the last row on the previous page. The next page is the rows after that id in kind, title, id order.",
			QueryPath: "after",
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
			Name:      "parent-id",
			Usage:     "With `recordId`, the Drive folder whose children to list. Requires `recordId`.",
			QueryPath: "parentId",
		},
		&requestflag.Flag[string]{
			Name:      "record-id",
			Usage:     "Public id of an account, contact, opportunity, or custom object (`acc_`, `con_`, `opp_`, or `obj_`). When set, the list is that record’s Google Drive, OneDrive and SharePoint tree instead of the workspace file list.",
			QueryPath: "recordId",
		},
	},
	Action:          handleFileList,
	HideHelpCommand: true,
}

var fileCancel = cli.Command{
	Name:    "cancel",
	Usage:   "Cancels a pending upload by transitioning the file to `CANCELLED`. Only files in\n`PENDING` status can be cancelled. **[Required scope](/using-the-api/scopes/):**\n`files:create`",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the file to cancel.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "body",
			BodyRoot: true,
		},
	},
	Action:          handleFileCancel,
	HideHelpCommand: true,
}

var fileComplete = cli.Command{
	Name:    "complete",
	Usage:   "Finalizes an upload after the file bytes have been uploaded.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the file to complete.",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "md5",
			Usage:    "Optional MD5 hex digest of the uploaded file for checksum verification.",
			BodyPath: "md5",
		},
	},
	Action:          handleFileComplete,
	HideHelpCommand: true,
}

var fileCreateFromStorage = cli.Command{
	Name:    "create-from-storage",
	Usage:   "Copies a file from the caller’s connected Google Drive, OneDrive or SharePoint\ninto a new file, without sending its bytes through the caller. Use it for files\ntoo large to download and re-upload, such as meeting recordings, up to 512 MB.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "purpose",
			Usage:    "What the file is for. `meeting_recording` for the audio or video of a meeting recording (MP4, WebM, QuickTime, MP3, M4A, WAV or OGG). `meeting_transcript` for a plain text or markdown transcript.",
			Required: true,
			BodyPath: "purpose",
		},
		&requestflag.Flag[string]{
			Name:     "url",
			Usage:    "Link to the file in Google Drive, OneDrive or SharePoint, as the storage shows it or shares it.",
			Required: true,
			BodyPath: "url",
		},
	},
	Action:          handleFileCreateFromStorage,
	HideHelpCommand: true,
}

var fileURL = cli.Command{
	Name:    "url",
	Usage:   "Returns a temporary download URL for the file. Only available for files in\n`COMPLETED` status. Works for any retrievable file id, including files uploaded\nthrough the app.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Usage:     "Unique identifier of the file to download.",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleFileURL,
	HideHelpCommand: true,
}

func handleFileCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.FileNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.File.New(ctx, params, options...)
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
		Title:          "file create",
		Transform:      transform,
	})
}

func handleFileRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.File.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "file retrieve",
		Transform:      transform,
	})
}

func handleFileList(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.FileListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.File.List(ctx, params, options...)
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
		Title:          "file list",
		Transform:      transform,
	})
}

func handleFileCancel(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.FileCancelParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.File.Cancel(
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
		Title:          "file cancel",
		Transform:      transform,
	})
}

func handleFileComplete(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.FileCompleteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.File.Complete(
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
		Title:          "file complete",
		Transform:      transform,
	})
}

func handleFileCreateFromStorage(ctx context.Context, cmd *cli.Command) error {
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

	params := githubcomlightfldlightfieldgo.FileNewFromStorageParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.File.NewFromStorage(ctx, params, options...)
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
		Title:          "file create-from-storage",
		Transform:      transform,
	})
}

func handleFileURL(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.File.URL(ctx, cmd.Value("id").(string), options...)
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
		Title:          "file url",
		Transform:      transform,
	})
}
