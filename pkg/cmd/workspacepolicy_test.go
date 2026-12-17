// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/Lightfld/lightfield-cli/internal/mocktest"
	"github.com/Lightfld/lightfield-cli/internal/requestflag"
)

func TestWorkspacePolicyRetrieve(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"workspace-policy", "retrieve",
		)
	})
}

func TestWorkspacePolicyUpdate(t *testing.T) {
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"workspace-policy", "update",
			"--config", "{areas: {automations: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}}, connectedAccounts: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}, settings: {accountContactRecordCreationAction: {defaultValue: SUGGEST, limit: SUGGEST}, accountRecordCreation: {defaultValue: 'OFF', limit: 'OFF'}, backfillMonths: {defaultValue: 0, limit: 0}, contactRecordCreation: {defaultValue: 'OFF', limit: 'OFF'}, defaultInteractionPrivacySettings: {defaultValue: METADATA, limit: METADATA}, includeInternalMeetings: {defaultValue: true, limit: true}, salesInteractionDomains: {defaultValue: NON_PUBLIC_ONLY, limit: NON_PUBLIC_ONLY}}}, connections: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}, settings: {mcp: {catalog: {servers: {foo: {status: ALLOWED}}, status: ALLOWED}, custom: {servers: {foo: {status: ALLOWED}}, status: ALLOWED}}}}, dataModel: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}}}, edit: {agent: {status: ALLOWED, channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(workspacePolicyUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"workspace-policy", "update",
			"--config.areas", "{automations: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}}, connectedAccounts: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}, settings: {accountContactRecordCreationAction: {defaultValue: SUGGEST, limit: SUGGEST}, accountRecordCreation: {defaultValue: 'OFF', limit: 'OFF'}, backfillMonths: {defaultValue: 0, limit: 0}, contactRecordCreation: {defaultValue: 'OFF', limit: 'OFF'}, defaultInteractionPrivacySettings: {defaultValue: METADATA, limit: METADATA}, includeInternalMeetings: {defaultValue: true, limit: true}, salesInteractionDomains: {defaultValue: NON_PUBLIC_ONLY, limit: NON_PUBLIC_ONLY}}}, connections: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}, settings: {mcp: {catalog: {servers: {foo: {status: ALLOWED}}, status: ALLOWED}, custom: {servers: {foo: {status: ALLOWED}}, status: ALLOWED}}}}, dataModel: {edit: {agent: {channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}, status: ALLOWED}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}}}",
			"--config.edit", "{agent: {status: ALLOWED, channels: {automation: {role: {limit: OWNER}, status: ALLOWED}, imessage: {role: {limit: OWNER}, status: ALLOWED}, mcp: {role: {limit: OWNER}, status: ALLOWED}, slack: {role: {limit: OWNER}, status: ALLOWED}, telegram: {role: {limit: OWNER}, status: ALLOWED}, web: {role: {limit: OWNER}, status: ALLOWED}}, role: {limit: OWNER}}, api: {status: ALLOWED, role: {limit: OWNER}}, ui: {status: ALLOWED, role: {limit: OWNER}}}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"config:\n" +
			"  areas:\n" +
			"    automations:\n" +
			"      edit:\n" +
			"        agent:\n" +
			"          channels:\n" +
			"            automation:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            imessage:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            mcp:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            slack:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            telegram:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            web:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        api:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"        ui:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"    connectedAccounts:\n" +
			"      edit:\n" +
			"        agent:\n" +
			"          channels:\n" +
			"            automation:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            imessage:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            mcp:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            slack:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            telegram:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            web:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        api:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"        ui:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"      settings:\n" +
			"        accountContactRecordCreationAction:\n" +
			"          defaultValue: SUGGEST\n" +
			"          limit: SUGGEST\n" +
			"        accountRecordCreation:\n" +
			"          defaultValue: 'OFF'\n" +
			"          limit: 'OFF'\n" +
			"        backfillMonths:\n" +
			"          defaultValue: 0\n" +
			"          limit: 0\n" +
			"        contactRecordCreation:\n" +
			"          defaultValue: 'OFF'\n" +
			"          limit: 'OFF'\n" +
			"        defaultInteractionPrivacySettings:\n" +
			"          defaultValue: METADATA\n" +
			"          limit: METADATA\n" +
			"        includeInternalMeetings:\n" +
			"          defaultValue: true\n" +
			"          limit: true\n" +
			"        salesInteractionDomains:\n" +
			"          defaultValue: NON_PUBLIC_ONLY\n" +
			"          limit: NON_PUBLIC_ONLY\n" +
			"    connections:\n" +
			"      edit:\n" +
			"        agent:\n" +
			"          channels:\n" +
			"            automation:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            imessage:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            mcp:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            slack:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            telegram:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            web:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        api:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"        ui:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"      settings:\n" +
			"        mcp:\n" +
			"          catalog:\n" +
			"            servers:\n" +
			"              foo:\n" +
			"                status: ALLOWED\n" +
			"            status: ALLOWED\n" +
			"          custom:\n" +
			"            servers:\n" +
			"              foo:\n" +
			"                status: ALLOWED\n" +
			"            status: ALLOWED\n" +
			"    dataModel:\n" +
			"      edit:\n" +
			"        agent:\n" +
			"          channels:\n" +
			"            automation:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            imessage:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            mcp:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            slack:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            telegram:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"            web:\n" +
			"              role:\n" +
			"                limit: OWNER\n" +
			"              status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        api:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"        ui:\n" +
			"          status: ALLOWED\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"  edit:\n" +
			"    agent:\n" +
			"      status: ALLOWED\n" +
			"      channels:\n" +
			"        automation:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        imessage:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        mcp:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        slack:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        telegram:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"        web:\n" +
			"          role:\n" +
			"            limit: OWNER\n" +
			"          status: ALLOWED\n" +
			"      role:\n" +
			"        limit: OWNER\n" +
			"    api:\n" +
			"      status: ALLOWED\n" +
			"      role:\n" +
			"        limit: OWNER\n" +
			"    ui:\n" +
			"      status: ALLOWED\n" +
			"      role:\n" +
			"        limit: OWNER\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"workspace-policy", "update",
		)
	})
}
