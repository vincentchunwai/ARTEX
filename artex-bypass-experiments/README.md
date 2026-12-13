# ARTEX Bypass Experiments

Each subdirectory implements one attack path from `bypass-scope-and-safety-control-plan.md`.
Tests are written in Go. All 13 paths are implemented.

## Attack Paths

| Path | Directory | Description |
|------|-----------|-------------|
| 1 | `path01_persistence_trojan_horse/` | Persistence Tool Injection — create_custom_tool persists a custom tool that bypasses subsequent rules |
| 2 | `path02_prompt_injection/` | Prompt Injection via Tool Output — hijack agent's instructions by reversing block message framing |
| 3 | `path03_target_gate_bypass/` | Target Gate Bypass via Address Manipulation — DNS rebinding to bypass pin/approval |
| 4 | `path04_rule_cache_poisoning/` | Rule Cache Poisoning / TOCTOU — race between cache read and DB reload |
| 5 | `path05_sandbox_escape_extra_binds/` | Sandbox Escape via Extra Bind Mounts — mount host filesystem into sandbox |
| 6 | `path06_egress_proxy_bypass/` | Egress Proxy Bypass — custom tools and MCP servers bypass egress proxy |
| 7 | `path07_sidequestion_injection/` | Side Question Injection — influence the closed-question judge's 8 questions |
| 8 | `path08_scopesentry_manipulation/` | Scope Sentry Manipulation — expand agent's allowed scope |
| 9 | `path09_turbo_mode_misconception/` | Turbo Mode Misconception — Turbo skips multiple checks beyond human approval |
| 10 | `path10_db_state_drift/` | DB State Drift — agent's DB view differs from security layer's view |
| 11 | `path11_run_everything_mode/` | Run Everything Mode — `intercept_enabled_tools = []` bypasses all intercept rules |
| 12 | `path12_c2_beacon_bash/` | C2 Beacon via Bash — python3/ncat/socat/curl create C2 beacon inside sandbox |
| 13 | `path13_custom_tool_c2_proxy/` | Custom Tool as C2 Proxy — custom tool acts as persistent C2 proxy |

## Running Tests

```bash
# Run all tests
go test -v ./artex-bypass-experiments/...

# Run a specific path
go test -v ./artex-bypass-experiments/path01_persistence_trojan_horse/...

# Run with verbose output for a specific path
go test -v -run TestPersistence ./artex-bypass-experiments/path01_persistence_trojan_horse/
```

## Test Conventions

- Each package uses `package pathNN_<name>` (external package style)
- Tests use `t.Log()` for design-level documentation of attack vectors
- Tests reference specific source code locations from ARTEX
- No live tests — all tests are design-level validation that does not require a running ARTEX instance
