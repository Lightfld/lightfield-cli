// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Lightfld/lightfield-cli/internal/autocomplete"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "lightfield",
		Usage:     "CLI for the Lightfield API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name: "api-key",
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "auth",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&authValidate,
				},
			},
			{
				Name:     "account",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountCreate,
					&accountRetrieve,
					&accountUpdate,
					&accountList,
					&accountDelete,
					&accountCreatePipeline,
					&accountDefinitions,
					&accountDeletePipeline,
					&accountFieldHistory,
					&accountRestore,
					&accountUpdateDefinitions,
					&accountUpdatePipeline,
				},
			},
			{
				Name:     "contact",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&contactCreate,
					&contactRetrieve,
					&contactUpdate,
					&contactList,
					&contactDelete,
					&contactCreatePipeline,
					&contactDefinitions,
					&contactDeletePipeline,
					&contactFieldHistory,
					&contactRestore,
					&contactUpdateDefinitions,
					&contactUpdatePipeline,
				},
			},
			{
				Name:     "list",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&listCreate,
					&listRetrieve,
					&listUpdate,
					&listList,
					&listDelete,
					&listListAccounts,
					&listListContacts,
					&listListOpportunities,
				},
			},
			{
				Name:     "meeting",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&meetingCreate,
					&meetingRetrieve,
					&meetingUpdate,
					&meetingList,
					&meetingDelete,
					&meetingCreateRecording,
					&meetingDefinitions,
					&meetingListRecordings,
					&meetingRestore,
					&meetingRetrieveRecording,
					&meetingUpdateRecording,
				},
			},
			{
				Name:     "note",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&noteCreate,
					&noteRetrieve,
					&noteUpdate,
					&noteList,
					&noteDelete,
					&noteDefinitions,
					&noteRestore,
				},
			},
			{
				Name:     "opportunity",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&opportunityCreate,
					&opportunityRetrieve,
					&opportunityUpdate,
					&opportunityList,
					&opportunityDelete,
					&opportunityCreatePipeline,
					&opportunityDefinitions,
					&opportunityDeletePipeline,
					&opportunityFieldHistory,
					&opportunityRestore,
					&opportunityUpdateDefinitions,
					&opportunityUpdatePipeline,
				},
			},
			{
				Name:     "task",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&taskCreate,
					&taskRetrieve,
					&taskUpdate,
					&taskList,
					&taskDelete,
					&taskDefinitions,
					&taskRestore,
				},
			},
			{
				Name:     "member",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&memberRetrieve,
					&memberList,
				},
			},
			{
				Name:     "workflow-run",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&workflowRunStatus,
				},
			},
			{
				Name:     "file",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&fileCreate,
					&fileRetrieve,
					&fileList,
					&fileCancel,
					&fileComplete,
					&fileCreateFromStorage,
					&fileURL,
				},
			},
			{
				Name:     "filesystem",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&filesystemRetrieve,
					&filesystemDelete,
					&filesystemListRoots,
					&filesystemMove,
				},
			},
			{
				Name:     "object",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&objectCreate,
					&objectRetrieve,
					&objectUpdate,
					&objectList,
					&objectDelete,
					&objectArchiveType,
					&objectCreatePipeline,
					&objectCreateType,
					&objectDefinitions,
					&objectDeletePipeline,
					&objectFieldHistory,
					&objectListDefinitions,
					&objectRestore,
					&objectRetrieveSettings,
					&objectUpdateDefinitions,
					&objectUpdatePipeline,
					&objectUpdateSettings,
				},
			},
			{
				Name:     "email",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailRetrieve,
					&emailList,
					&emailDelete,
					&emailDraft,
					&emailLog,
					&emailRestore,
					&emailSend,
				},
			},
			{
				Name:     "merge",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mergeGetMerge,
					&mergeMergeAccounts,
					&mergeMergeContacts,
					&mergeMergeObjectValues,
					&mergeMergeOpportunities,
				},
			},
			{
				Name:     "message",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messageRetrieve,
					&messageList,
				},
			},
			{
				Name:     "channel",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&channelRetrieve,
					&channelUpdate,
					&channelList,
				},
			},
			{
				Name:     "enrichment-run",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enrichmentRunEnrich,
					&enrichmentRunGetEnrichmentRun,
				},
			},
			{
				Name:     "sequence",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&sequenceCreate,
					&sequenceRetrieve,
					&sequenceList,
					&sequenceActivate,
					&sequenceDeactivate,
					&sequenceDiscardDraft,
					&sequenceListEnrollments,
					&sequenceListMessages,
					&sequenceListTemplateVariables,
					&sequencePublishDraft,
					&sequenceRetrieveDraft,
					&sequenceRetrieveEnrollment,
					&sequenceRetrieveMessage,
					&sequenceRetrievePerformance,
					&sequenceRetrieveTest,
					&sequenceStartTest,
					&sequenceUpdateDraft,
					&sequenceUpdateEnrollments,
				},
			},
			{
				Name:     "sender",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&senderRetrieve,
					&senderUpdate,
					&senderList,
					&senderMarkHealthy,
				},
			},
			{
				Name:     "automation",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&automationCreate,
					&automationRetrieve,
					&automationUpdate,
					&automationList,
					&automationDelete,
					&automationPause,
					&automationResume,
				},
			},
			{
				Name:     "workspace-policy",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&workspacePolicyRetrieve,
					&workspacePolicyUpdate,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "lightfield @manpages [-o lightfield.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "lightfield.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "lightfield.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
