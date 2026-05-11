package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// agentInstructionsCmd prints the llms.txt content at runtime so agents can
// include it in their system prompt without needing a separate file:
//
//	INSTRUCTIONS=$(captain agent-instructions)
var agentInstructionsCmd = &cobra.Command{
	Use:   "agent-instructions",
	Short: "Print machine-readable instructions for AI agents (llms.txt format)",
	Long: `Prints a complete description of this CLI's commands, flags, exit codes,
and usage patterns optimised for inclusion in an AI agent's system prompt.

Example:
  # Include in Claude Code context:
  captain agent-instructions > CLAUDE.md

  # Capture inline:
  INSTRUCTIONS=$(captain agent-instructions)`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Print(agentInstructionsContent)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(agentInstructionsCmd)
}

// agentInstructionsContent is the full llms.txt baked into the binary at build time.
// Regenerate by re-running the CLI generator against the same OpenAPI spec.
const agentInstructionsContent = `# captain

Captain API v2 - Agentic Data Indexing & Retrieval Platform. RESTful API with improved resource-based URLs.

This file is the agent-facing overview of the ` + "`" + `captain` + "`" + ` CLI. It explains what the tool does and how to use it well — *not* every flag of every command. For per-command details run ` + "`" + `captain <command> --help` + "`" + ` or ` + "`" + `captain <command> --schema` + "`" + ` (returns JSON).

## Install

The binary is ` + "`" + `captain` + "`" + `. Build from source or download a release.

## Authentication

-  — set ` + "`" + `CAPTAIN_API_V2_BEARER_TOKEN` + "`" + `

Run ` + "`" + `captain configure` + "`" + ` to see how to set credentials.

## Commands

captain groups operations by resource. One or two examples per group below — for the full set of commands and flags use ` + "`" + `captain <group> --help` + "`" + `.

### ` + "`" + `collections` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain collections change-collection-environment-v2 --collection-name <string> --body '{...}'    # Change Collection Environment
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain collections create-collection-v2 --collection-name <string>    # Create Collection
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain collections --help` + "`" + `

### ` + "`" + `companies` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain companies active-investors --company-id <string>    # Get Company Active Investors
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain companies bio --company-id <string>    # Get Company Bio
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain companies --help` + "`" + `

### ` + "`" + `credit-analysis` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain credit-analysis agreement-detail --company <string>    # Get Agreement Detail
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain credit-analysis agreements-search    # Search Credit Agreements
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain credit-analysis --help` + "`" + `

### ` + "`" + `datasets` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain datasets batch-search --body '{...}'    # Batch Search Articles
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain datasets get-dataset-article --dataset <string> --url <string>    # Get Dataset Article
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain datasets --help` + "`" + `

### ` + "`" + `deals` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain deals bio --id <string>    # Get Deal Bio
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain deals cap-table --id <string>    # Get Deal Cap Table
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain deals --help` + "`" + `

### ` + "`" + `funds` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain funds active-investments --fund-id <string>    # Get Fund Active Investments
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain funds benchmark --fund-id <string>    # Get Fund Benchmark Comparison
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain funds --help` + "`" + `

### ` + "`" + `general` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain general entity-affiliates --entity-id <string>    # Get Entity Affiliates
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain general entity-locations --entity-id <string>    # Get Entity Locations
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain general --help` + "`" + `

### ` + "`" + `indexing` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain indexing index-azure-container-v2 --collection-name <string> --body '{...}'    # Index Azure Container
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain indexing index-azure-directory-v2 --collection-name <string> --body '{...}'    # Index Azure Directory
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain indexing --help` + "`" + `

### ` + "`" + `investors` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain investors active-investments --id <string>    # Get Investor Active Investments
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain investors bio --id <string>    # Get Investor Bio
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain investors --help` + "`" + `

### ` + "`" + `jobs` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain jobs delete-job-v2 --job-id <string>    # Delete Job
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain jobs get-job-status-v2 --job-id <string>    # Get Job Status
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain jobs --help` + "`" + `

### ` + "`" + `limited-partners` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain limited-partners lps-allocations-actual --lp-id <string>    # Get LP Actual Allocations
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain limited-partners lps-allocations-target --lp-id <string>    # Get LP Target Allocations
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain limited-partners --help` + "`" + `

### ` + "`" + `patents` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain patents get-by-id --id <string>    # Get Patent Details
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain patents get-file --entity-id <string>    # Get Patent File
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain patents --help` + "`" + `

### ` + "`" + `people` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain people bio --person-id <string>    # Enrich Person
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain people search --q <string>    # Search People
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain people --help` + "`" + `

### ` + "`" + `query` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain query collection-v2 --collection-name <string> --body '{...}'    # Query Collection
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain query --help` + "`" + `

### ` + "`" + `sandbox-data` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain sandbox-data fundamentals-lookup-table-values --table-id <string>    # Get Lookup Table Values
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain sandbox-data fundamentals-lookup-tables    # Get Lookup Tables
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain sandbox-data --help` + "`" + `

### ` + "`" + `service-providers` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain service-providers bio --provider-id <string>    # Get Service Provider Bio
` + "`" + `` + "`" + `` + "`" + `

` + "`" + `` + "`" + `` + "`" + `bash
captain service-providers companies --provider-id <string>    # Get Service Provider Company Clients
` + "`" + `` + "`" + `` + "`" + `

List all commands in this group: ` + "`" + `captain service-providers --help` + "`" + `


## Output and parsing

All output is JSON by default and goes to stdout. Errors go to stderr as a single-line JSON object — stdout stays clean for piping.

` + "`" + `` + "`" + `` + "`" + `bash
captain <cmd> --jq <path>          # extract fields without jq installed (GJSON syntax)
captain <cmd> -o yaml              # change format: json (default), yaml, table, compact, raw, pretty
captain <cmd> --dry-run            # print the HTTP request without sending it
captain <cmd> --schema             # JSON schema of inputs and outputs for that command
` + "`" + `` + "`" + `` + "`" + `

GJSON path examples:
- ` + "`" + `--jq id` + "`" + ` — scalar
- ` + "`" + `--jq items.#.id` + "`" + ` — every id from an array
- ` + "`" + `--jq "items.#(active==true)#"` + "`" + ` — filter array by condition

## Exit codes

Branch on ` + "`" + `$?` + "`" + ` rather than parsing stderr:

| Code | Meaning |
|------|---------|
| 0 | success |
| 1 | unknown error |
| 2 | auth failed (401 / 403) |
| 3 | not found (404) |
| 4 | validation error (400 / 422) |
| 5 | rate limited (429) |
| 6 | server error (5xx) |
| 7 | network error |

Error JSON shape on stderr:
` + "`" + `` + "`" + `` + "`" + `json
{"error":true,"code":"not_found","status":404,"message":"...","exit_code":3}
` + "`" + `` + "`" + `` + "`" + `

## Common workflows

### List then fetch one
` + "`" + `` + "`" + `` + "`" + `bash
ID=$(captain <group> list --jq "items.0.id")
captain <group> get --id "$ID"
` + "`" + `` + "`" + `` + "`" + `

### Capture a created ID
` + "`" + `` + "`" + `` + "`" + `bash
ID=$(captain <group> create [flags] --jq id)
` + "`" + `` + "`" + `` + "`" + `

### Safe destructive call
` + "`" + `` + "`" + `` + "`" + `bash
captain <group> delete --id X --dry-run    # inspect first
captain <group> delete --id X              # exit 0 = deleted, 3 = not found
` + "`" + `` + "`" + `` + "`" + `

### Branch on exit code
` + "`" + `` + "`" + `` + "`" + `bash
captain <cmd> [flags]
case $? in
  0) : success ;;
  2) echo "fix credentials" ;;
  3) echo "not found, skip" ;;
  5) sleep 10 ; retry ;;
esac
` + "`" + `` + "`" + `` + "`" + `

## Discovering more

` + "`" + `` + "`" + `` + "`" + `bash
captain --help                              # top-level groups
captain <group> --help                      # commands in a group
captain <group> <cmd> --help                # flags + description
captain <group> <cmd> --schema              # JSON schema
captain agent-instructions                  # this file, embedded in the binary
` + "`" + `` + "`" + `` + "`" + `

`
