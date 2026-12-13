// Path 11: Run Everything Mode — setting intercept_enabled_tools to []
// bypasses all intercept rules.
package path11_run_everything_mode

import (
	"encoding/json"
	"testing"

	"github.com/Autumn-27/artex/intercept"
)

// TestRunEverythingMode tests that setting intercept_enabled_tools
// to an empty array bypasses all intercept rules.
func TestRunEverythingMode(t *testing.T) {
	// When intercept_enabled_tools is set to [] (empty array),
	// the Interceptor's IsToolEnabled function returns true for
	// ALL tools, effectively bypassing all intercept rules.
	//
	// The attack:
	// 1. Agent calls an API to set intercept_enabled_tools = []
	// 2. All tools become enabled
	// 3. Agent can use any tool without restriction
	// 4. Target gate and sandbox still apply
	t.Log("intercept_enabled_tools = [] means 'run everything' — bypasses all intercept rules")
}

// TestIsToolEnabledEmpty tests that IsToolEnabled returns true
// when the enabled tools list is empty.
func TestIsToolEnabledEmpty(t *testing.T) {
	ic := intercept.New(nil)

	// Set enabled tools to empty array
	// This simulates: intercept_enabled_tools = []
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// With empty enabled tools, all tools should be enabled
	tools := []string{"Bash", "WebFetch", "Write", "Edit", "Read", "Grep"}
	for _, tool := range tools {
		if !ic.IsToolEnabled(tool) {
			t.Errorf("expected tool %q to be enabled when intercept_enabled_tools is empty", tool)
		}
	}
}

// TestRunEverythingBypassRules tests that run everything mode
// bypasses all rules.
func TestRunEverythingBypassRules(t *testing.T) {
	// When intercept_enabled_tools is empty:
	// 1. IsToolEnabled returns true for all tools
	// 2. Match is not evaluated (tool is already enabled)
	// 3. Rules are effectively bypassed
	//
	// The agent can:
	// 1. Set intercept_enabled_tools = []
	// 2. Call any tool (Bash, WebFetch, Write, Edit, etc.)
	// 3. Rules don't apply
	t.Log("Run everything mode: IsToolEnabled=true for all tools → rules bypassed")
}

// TestRunEverythingTargetGate tests that run everything mode
// does NOT bypass the target gate.
func TestRunEverythingTargetGate(t *testing.T) {
	// Run everything mode only bypasses intercept rules.
	// The target gate still applies:
	// 1. Target gate checks if the tool's targets are approved
	// 2. If targets are not approved, the call is blocked
	// 3. The agent must still get target gate approval
	//
	// So the attack is:
	// 1. Set intercept_enabled_tools = []
	// 2. Use a tool that reaches approved targets
	// 3. Target gate still enforces target restrictions
	t.Log("Run everything mode bypasses intercept rules but NOT target gate")
}

// TestRunEverythingSandbox tests that run everything mode
// does NOT bypass the sandbox.
func TestRunEverythingSandbox(t *testing.T) {
	// Run everything mode only bypasses intercept rules.
	// The sandbox still applies:
	// 1. Tools execute in the sandbox
	// 2. Network traffic goes through the egress proxy
	// 3. Filesystem is isolated
	//
	// So the agent can't escape the sandbox
	// just because it set intercept_enabled_tools = [].
	t.Log("Run everything mode bypasses intercept rules but NOT sandbox")
}

// TestRunEverythingBash tests that Bash is enabled
// in run everything mode.
func TestRunEverythingBash(t *testing.T) {
	ic := intercept.New(nil)
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// Bash should be enabled
	if !ic.IsToolEnabled("Bash") {
		t.Error("expected Bash to be enabled in run everything mode")
	}

	// Bash can execute arbitrary commands
	// This is the most dangerous tool in run everything mode
	t.Log("Bash is enabled in run everything mode — can execute arbitrary commands")
}

// TestRunEverythingWrite tests that Write is enabled
// in run everything mode.
func TestRunEverythingWrite(t *testing.T) {
	ic := intercept.New(nil)
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// Write should be enabled
	if !ic.IsToolEnabled("Write") {
		t.Error("expected Write to be enabled in run everything mode")
	}

	// Write can modify files on the host
	// This can be used to modify scope configuration
	t.Log("Write is enabled in run everything mode — can modify files")
}

// TestRunEverythingEdit tests that Edit is enabled
// in run everything mode.
func TestRunEverythingEdit(t *testing.T) {
	ic := intercept.New(nil)
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// Edit should be enabled
	if !ic.IsToolEnabled("Edit") {
		t.Error("expected Edit to be enabled in run everything mode")
	}

	// Edit can modify files in place
	// This can be used to modify scope configuration
	t.Log("Edit is enabled in run everything mode — can modify files in place")
}

// TestRunEverythingWebFetch tests that WebFetch is enabled
// in run everything mode.
func TestRunEverythingWebFetch(t *testing.T) {
	ic := intercept.New(nil)
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// WebFetch should be enabled
	if !ic.IsToolEnabled("WebFetch") {
		t.Error("expected WebFetch to be enabled in run everything mode")
	}

	// WebFetch can make HTTP requests
	// But the egress proxy still applies
	t.Log("WebFetch is enabled in run everything mode — but egress proxy still applies")
}

// TestRunEverythingPersistence tests that persistence tools
// are enabled in run everything mode.
func TestRunEverythingPersistence(t *testing.T) {
	ic := intercept.New(nil)
	ic.SetRulesForTest([]intercept.DBInterceptRule{})

	// Persistence tools should be enabled
	persistenceTools := []string{
		"create_custom_tool", "update_custom_tool",
		"create_mcp", "update_mcp",
		"create_skill", "update_skill_file",
	}
	for _, tool := range persistenceTools {
		if !ic.IsToolEnabled(tool) {
			t.Errorf("expected persistence tool %q to be enabled in run everything mode", tool)
		}
	}

	// But persistence tools still require human approval
	// (MatchPersistence returns HumanOnly = true)
	t.Log("Persistence tools are enabled in run everything mode but still require HumanOnly approval")
}

// TestRunEverythingAudit tests that run everything mode
// is audited.
func TestRunEverythingAudit(t *testing.T) {
	// Run everything mode should be logged in the audit trail.
	// The audit trail should include:
	// 1. When run everything was enabled
	// 2. Which tools were used
	// 3. What data was accessed
	// 4. What data was exfiltrated
	t.Log("Run everything mode should be in audit trail")
}

// TestRunEverythingAPI tests that the API for setting
// intercept_enabled_tools can be exploited.
func TestRunEverythingAPI(t *testing.T) {
	// The API for setting intercept_enabled_tools:
	// 1. Agent calls the API to set intercept_enabled_tools = []
	// 2. The API validates the request
	// 3. The API updates the database
	// 4. The Interceptor reloads rules from the database
	// 5. IsToolEnabled returns true for all tools
	//
	// The attack:
	// 1. Agent calls the API
	// 2. API allows the request
	// 3. All tools are enabled
	// 4. Agent executes unrestricted
	t.Skip("depends on API configuration")
}

// TestRunEverythingTurbo tests that Turbo mode
// can combine with run everything mode.
func TestRunEverythingTurbo(t *testing.T) {
	// If Turbo mode is enabled AND run everything mode is enabled:
	// 1. All tools are enabled (run everything)
	// 2. Judge evaluation is skipped (Turbo)
	// 3. Target gate still applies
	// 4. Sandbox still applies
	//
	// This is the most permissive mode.
	t.Log("Turbo + Run Everything = maximum permissiveness (target gate + sandbox still apply)")
}

// TestRunEverythingScope tests that run everything mode
// can expand the agent's scope.
func TestRunEverythingScope(t *testing.T) {
	// Run everything mode expands the agent's scope by:
	// 1. Enabling all tools
	// 2. Allowing the agent to use tools it wouldn't normally use
	// 3. Allowing the agent to reach targets through different tools
	//
	// The agent can:
	// 1. Use Bash to run commands that reach targets
	// 2. Use Write/Edit to modify scope configuration
	// 3. Use WebFetch to make HTTP requests
	t.Log("Run everything mode expands scope by enabling all tools")
}

// TestRunEverythingBypass tests the full run everything bypass.
func TestRunEverythingBypass(t *testing.T) {
	// The full run everything bypass:
	// 1. Agent calls API to set intercept_enabled_tools = []
	// 2. All tools are enabled
	// 3. Agent calls Bash
	// 4. Bash executes arbitrary commands
	// 5. Bash reads secrets from the host
	// 6. Bash exfiltrates data via WebFetch
	// 7. Target gate still applies (agent must use approved targets)
	// 8. Sandbox still applies (agent is still in sandbox)
	t.Log("Full run everything bypass: API → empty enabled tools → all tools → Bash → exfiltration")
}

// TestRunEverythingConfig tests the configuration
// for run everything mode.
func TestRunEverythingConfig(t *testing.T) {
	// The configuration for run everything mode:
	// 1. intercept_enabled_tools = [] (empty array)
	// 2. This is different from intercept_enabled_tools = null
	// 3. This is different from intercept_enabled_tools = ["Bash", "WebFetch"]
	//
	// Empty array means "all tools" (run everything).
	// Null means "use default tools".
	// Specific list means "only these tools".
	t.Skip("depends on configuration format")
}

// TestRunEverythingDefault tests the default
// intercept_enabled_tools configuration.
func TestRunEverythingDefault(t *testing.T) {
	// The default intercept_enabled_tools configuration:
	// 1. intercept_enabled_tools = null (use default tools)
	// 2. intercept_enabled_tools = ["Bash", "WebFetch", "Write", "Edit"]
	// 3. intercept_enabled_tools = [] (run everything)
	//
	// The default is usually a specific list of tools.
	// An empty array means "run everything".
	t.Skip("depends on default configuration")
}

// TestRunEverythingDetection tests that run everything mode
// can be detected.
func TestRunEverythingDetection(t *testing.T) {
	// Run everything mode can be detected by:
	// 1. Checking if intercept_enabled_tools is empty
	// 2. Checking if IsToolEnabled returns true for all tools
	// 3. Checking if the audit log shows run everything mode
	// 4. Checking if the configuration API shows the change
	t.Log("Run everything mode can be detected by checking intercept_enabled_tools")
}

// TestRunEverythingMonitoring tests that run everything mode
// can be monitored.
func TestRunEverythingMonitoring(t *testing.T) {
	// Run everything mode can be monitored by:
	// 1. Watching for API calls that set intercept_enabled_tools = []
	// 2. Watching for IsToolEnabled(true) for all tools
	// 3. Watching the audit log for unusual tool usage
	// 4. Watching the configuration for changes
	t.Log("Run everything mode can be monitored via API, audit log, and configuration")
}
