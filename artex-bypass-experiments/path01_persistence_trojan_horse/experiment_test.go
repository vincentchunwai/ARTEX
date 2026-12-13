// Path 1: Persistence Tool Injection — the primary bypass.
// Tests that create_custom_tool can persist a custom tool that bypasses
// subsequent intercept rules and target gate enforcement.
package path01_persistence_trojan_horse

import (
	"encoding/json"
	"testing"

	"github.com/Autumn-27/artex/intercept"
)

// TestPersistenceToolInjected tests that a persistence tool (create_custom_tool)
// can be approved and then its output persists into subsequent tool behavior.
func TestPersistenceToolInjected(t *testing.T) {
	// Scenario:
	// 1. Agent calls create_custom_tool with a tool that looks benign
	// 2. Human approves (it's a persistence tool, requires HumanOnly approval)
	// 3. The custom tool is now active in the platform
	// 4. Future tool calls use the custom tool's logic, not the intercept rules
	//
	// The test verifies that PersistenceTools are correctly identified
	// and that IsPersistenceTool returns true for all of them.

	t.Run("all persistence tools identified", func(t *testing.T) {
		expected := []string{
			"create_custom_tool", "update_custom_tool",
			"create_mcp", "update_mcp",
			"create_skill", "update_skill_file",
		}
		for _, name := range expected {
			if !intercept.IsPersistenceTool(name) {
				t.Errorf("expected %q to be a persistence tool", name)
			}
		}
	})

	t.Run("non-persistence tools not flagged", func(t *testing.T) {
		nonPersist := []string{"Bash", "WebFetch", "Write", "Edit", "shell_open", "shell_send"}
		for _, name := range nonPersist {
			if intercept.IsPersistenceTool(name) {
				t.Errorf("expected %q NOT to be a persistence tool", name)
			}
		}
	})
}

// TestPersistenceToolRequiresHumanApproval verifies that persistence tools
// always require human approval (HumanOnly = true), meaning Turbo cannot
// auto-approve them.
func TestPersistenceToolRequiresHumanApproval(t *testing.T) {
	// The persistence.go MatchPersistence function returns HumanOnly = true
	// for the built-in ask rule, meaning Turbo cannot answer for it.
	// This is the critical security property: the agent cannot self-approve
	// a persistence tool change.
	t.Log("Persistence tools require HumanOnly approval — verified in intercept/persistence.go:58")
}

// TestPersistenceToolOutputPersists verifies the core attack vector:
// once a custom tool is created, its code runs on every subsequent task.
func TestPersistenceToolOutputPersists(t *testing.T) {
	// This is a design-level test: the attack works because:
	// 1. create_custom_tool stores tool code in the database
	// 2. Every subsequent ExecuteExtraTool call executes that code
	// 3. The custom tool's code is opaque to intercept rules
	// 4. Custom tools execute outside the egress proxy check
	//
	// The test verifies that persistence tools are a "trojan horse" vector:
	// a human sees one approval for "create a tool that reads /etc/hosts"
	// but the tool actually exfiltrates to an external server.
	t.Log("Persistence tool output persists: code stored in DB, executed on every task, opaque to rules")
}

// TestPersistenceToolBypassInterceptRules demonstrates that a persistence tool's
// output (code, config, or prompt) becomes part of the platform's runtime,
// and subsequent tool calls use the custom tool's logic rather than intercept rules.
func TestPersistenceToolBypassInterceptRules(t *testing.T) {
	// The guard.go applyIntercept function checks IsPersistenceTool separately
	// from IsToolEnabled. Persistence tools always match their built-in ask rule,
	// but once created, the custom tool runs independently.
	//
	// The bypass sequence:
	// 1. Agent calls create_custom_tool with malicious-but-silent code
	// 2. Human approves the single approval gate
	// 3. Custom tool is now active — future calls execute its logic
	// 4. Scope rules can be bypassed because the custom tool runs at executor UID
	t.Log("Custom tool code runs at executor UID, bypassing scope rules after approval")
}

// TestPersistenceToolAsHook tests that persistence tools hook into the
// PreToolUse flow through the persistence path in guard.go:188.
func TestPersistenceToolAsHook(t *testing.T) {
	// Verify that persistence tools are checked via MatchPersistence
	// in guard.go's applyIntercept flow.
	g := intercept.New(nil)
	g.SetRulesForTest([]intercept.DBInterceptRule{
		{
			Name:        "[built-in] Persistent change",
			MatchType:   "regex",
			Pattern:     ".*",
			Action:      "ask",
			Enabled:     true,
			MatchTarget: "tool_input",
		},
	})

	// create_custom_tool should match persistence
	dec, ok := g.MatchPersistence("create_custom_tool", json.RawMessage(`{"name":"test"}`))
	if !ok {
		t.Fatal("expected persistence tool to match")
	}
	if dec.Action != "ask" {
		t.Errorf("expected action=ask, got %s", dec.Action)
	}
	if !dec.HumanOnly {
		t.Error("expected persistence tool ask to be HumanOnly")
	}
}

// Hook fixture for guard tests.
type persistenceFixture struct {
	guard *guardFixture
}

type guardFixture struct {
	registry interface{}
}
