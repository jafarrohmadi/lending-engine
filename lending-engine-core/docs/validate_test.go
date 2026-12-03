package docs_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Helper: resolve relative path regardless of where test is run from
func resolvePath(t *testing.T, relPath string) string {
	t.Helper()
	if _, err := os.Stat(relPath); err == nil {
		return relPath
	}
	if strings.HasPrefix(relPath, "docs/") {
		trimmed := strings.TrimPrefix(relPath, "docs/")
		if _, err := os.Stat(trimmed); err == nil {
			return trimmed
		}
	}
	goUp := filepath.Join("..", relPath)
	if _, err := os.Stat(goUp); err == nil {
		return goUp
	}
	t.Fatalf("Could not resolve path to file: %s", relPath)
	return ""
}

// Helper: read file content
func readFile(t *testing.T, path string) string {
	t.Helper()
	resolved := resolvePath(t, path)
	content, err := os.ReadFile(resolved)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", path, err)
	}
	return string(content)
}

// Helper: extract all fenced code blocks from markdown
func extractCodeBlocks(content string) []string {
	var blocks []string
	lines := strings.Split(content, "\n")
	inBlock := false
	var currentBlock []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			if inBlock {
				blocks = append(blocks, strings.Join(currentBlock, "\n"))
				currentBlock = nil
				inBlock = false
			} else {
				inBlock = true
			}
		} else if inBlock {
			currentBlock = append(currentBlock, line)
		}
	}
	return blocks
}

// Helper: parse all markdown tables in content
func parseMarkdownTables(content string) [][]string {
	var rows [][]string
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "|") || !strings.HasSuffix(trimmed, "|") {
			continue
		}
		// Skip divider rows e.g. |---|---| or |:---|
		isDivider := true
		for _, ch := range trimmed {
			if ch != '|' && ch != '-' && ch != ':' && ch != ' ' && ch != '\r' && ch != '\n' {
				isDivider = false
				break
			}
		}
		if isDivider {
			continue
		}
		parts := strings.Split(trimmed, "|")
		// Split on "|" leaves empty elements at index 0 and index len-1 due to outer pipes
		var row []string
		for i := 1; i < len(parts)-1; i++ {
			row = append(row, strings.TrimSpace(parts[i]))
		}
		rows = append(rows, row)
	}
	return rows
}

// Property 1: Every Product Guide Provides Curl Examples for All Required Operations
func TestProperty1_CurlExamplesInProductGuides(t *testing.T) {
	tests := []struct {
		guideFile string
		required  []struct {
			method string
			pathRe string
		}
	}{
		{
			guideFile: "docs/guides/kpr-mortgage.md",
			required: []struct {
				method string
				pathRe string
			}{
				{"POST", `/api/v1/products`},
				{"POST", `/api/v1/credit-accounts`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/disburse`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/payments`},
				{"GET", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/schedule`},
			},
		},
		{
			guideFile: "docs/guides/term-loan.md",
			required: []struct {
				method string
				pathRe string
			}{
				{"POST", `/api/v1/credit-accounts`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/disburse`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/payments`},
			},
		},
		{
			guideFile: "docs/guides/bnpl.md",
			required: []struct {
				method string
				pathRe string
			}{
				{"POST", `/api/v1/credit-accounts`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/disburse`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/payments`},
				{"POST", `/api/v1/payments/[a-zA-Z0-9_-]+/reverse`},
			},
		},
		{
			guideFile: "docs/guides/vcc.md",
			required: []struct {
				method string
				pathRe string
			}{
				{"POST", `/api/v1/credit-accounts`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/disburse`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/payments`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/drawdowns/authorize`},
				{"POST", `/api/v1/credit-accounts/[a-zA-Z0-9_-]+/drawdowns/[a-zA-Z0-9_-]+/settle`},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.guideFile, func(t *testing.T) {
			content := readFile(t, tt.guideFile)
			codeBlocks := extractCodeBlocks(content)

			for _, req := range tt.required {
				found := false
				re := regexp.MustCompile(req.pathRe)
				for _, block := range codeBlocks {
					// Check for method and regex path in the same code block
					if strings.Contains(block, req.method) && re.MatchString(block) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Property 1 Failed: Operation %s matching %s not found in fenced code blocks of %s", req.method, req.pathRe, tt.guideFile)
				}
			}
		})
	}
}

// Property 2: Webhook Catalog Covers All Required Event Types with Full Documentation
func TestProperty2_WebhookCatalogCompleteness(t *testing.T) {
	requiredEvents := []string{
		"ACCOUNT_ACTIVATED",
		"ACCOUNT_IN_ARREARS",
		"ACCOUNT_DEFAULT",
		"ACCOUNT_WRITTEN_OFF",
		"ACCOUNT_CLOSED",
		"PAYMENT_COMPLETED",
		"PAYMENT_REVERSED",
		"STATEMENT_ISSUED",
		"DRAWDOWN_SETTLED",
	}

	content := readFile(t, "docs/guides/webhook-events.md")

	sections := strings.Split(content, "### ")

	for _, event := range requiredEvents {
		t.Run(event, func(t *testing.T) {
			foundSection := false
			for _, sec := range sections {
				lines := strings.Split(sec, "\n")
				if len(lines) == 0 {
					continue
				}
				heading := strings.TrimSpace(lines[0])
				if heading == event {
					foundSection = true
					// Assert trigger description is present
					if !strings.Contains(strings.ToLower(sec), "trigger") {
						t.Errorf("Property 2 Failed: Event %s section does not describe trigger condition", event)
					}
					// Assert JSON code block containing { } is present
					codeBlocks := extractCodeBlocks(sec)
					foundJSON := false
					for _, block := range codeBlocks {
						if strings.Contains(block, "{") && strings.Contains(block, "}") {
							foundJSON = true
							break
						}
					}
					if !foundJSON {
						t.Errorf("Property 2 Failed: JSON payload schema block not found for event %s", event)
					}
					break
				}
			}
			if !foundSection {
				t.Errorf("Property 2 Failed: Event %s section not found in webhook-events.md", event)
			}
		})
	}
}

// Property 3: API Reference Uses Canonical Account Paths Throughout
func TestProperty3_ApiReferenceCanonicalPaths(t *testing.T) {
	content := readFile(t, "docs/api-reference/index.md")

	// 1. Assert no occurrences of stale /api/v1/accounts/
	if strings.Contains(content, "/api/v1/accounts/") {
		t.Errorf("Property 3 Failed: Stale path prefix '/api/v1/accounts/' found in docs/api-reference/index.md")
	}

	// 2. Parse all tables and assert all account-related rows begin with /api/v1/credit-accounts
	rows := parseMarkdownTables(content)
	for _, row := range rows {
		if len(row) >= 2 {
			path := strings.ReplaceAll(row[1], "`", "")
			path = strings.TrimSpace(path)
			if strings.Contains(path, "accounts") && !strings.HasPrefix(path, "/api/v1/credit-accounts") {
				t.Errorf("Property 3 Failed: Account path %s does not begin with /api/v1/credit-accounts", path)
			}
		}
	}
}

// Property 4: API Reference Completeness — Implemented Endpoints Present and Not in Known Gaps
func TestProperty4_ApiReferenceEndpointCompleteness(t *testing.T) {
	requiredEndpoints := []string{
		"GET /api/v1/credit-accounts/{id}",
		"GET /api/v1/credit-accounts/{id}/schedule",
		"GET /api/v1/credit-accounts/{id}/transactions",
		"GET /api/v1/credit-accounts/{id}/statements",
		"GET /api/v1/credit-accounts/{id}/early-settlement-quote",
		"POST /api/v1/credit-accounts/{id}/early-settle",
		"POST /api/v1/credit-accounts/{id}/restructure",
	}

	content := readFile(t, "docs/api-reference/index.md")

	parts := strings.Split(content, "Known Gaps")
	if len(parts) < 2 {
		t.Fatalf("Failed to locate 'Known Gaps' section in docs/api-reference/index.md")
	}
	mainContent := parts[0]
	gapsContent := parts[1]

	gapsRows := parseMarkdownTables(gapsContent)

	for _, ep := range requiredEndpoints {
		t.Run(ep, func(t *testing.T) {
			epParts := strings.SplitN(ep, " ", 2)
			method := epParts[0]
			path := epParts[1]

			// Verify presence in main tables
			if !strings.Contains(mainContent, method) || !strings.Contains(mainContent, path) {
				t.Errorf("Property 4 Failed: Endpoint %s not found in the main tables of API Reference index", ep)
			}

			// Verify absence in Known Gaps (exact match on path)
			for _, row := range gapsRows {
				if len(row) >= 2 {
					gapPath := strings.ReplaceAll(row[1], "`", "")
					gapPath = strings.TrimSpace(gapPath)
					if gapPath == path {
						t.Errorf("Property 4 Failed: Endpoint %s is incorrectly listed under Known Gaps", ep)
					}
				}
			}
		})
	}
}

// Property 5: Product Configuration Reference Contains Full Field Documentation
func TestProperty5_ProductConfigurationFieldTableCompleteness(t *testing.T) {
	content := readFile(t, "docs/reference/product-configuration.md")
	rows := parseMarkdownTables(content)

	fieldRowsChecked := 0
	for _, row := range rows {
		// Only check tables with 5 columns (the field reference tables)
		if len(row) == 5 {
			fieldRowsChecked++
			for colIdx, cell := range row {
				if cell == "" {
					t.Errorf("Property 5 Failed: Row %v contains empty cell at column index %d", row, colIdx)
				}
			}
		}
	}

	if fieldRowsChecked == 0 {
		t.Errorf("Property 5 Failed: Found no field rows of length 5 to validate in product-configuration.md")
	}
}

// Property 6: Product Configuration Reference Contains At Least Three Complete Examples
func TestProperty6_ProductConfigurationExamples(t *testing.T) {
	content := readFile(t, "docs/reference/product-configuration.md")
	codeBlocks := extractCodeBlocks(content)

	exampleCount := 0
	hasInstallment := false
	hasBullet := false
	hasStatement := false

	for _, block := range codeBlocks {
		if strings.Contains(block, "repayment_structure") {
			exampleCount++
			if strings.Contains(block, "INSTALLMENT_BASED") {
				hasInstallment = true
			}
			if strings.Contains(block, "BULLET_REPAYMENT") {
				hasBullet = true
			}
			if strings.Contains(block, "STATEMENT_BASED") {
				hasStatement = true
			}
		}
	}

	if exampleCount < 3 {
		t.Errorf("Property 6 Failed: Expected at least 3 examples with repayment_structure, found %d", exampleCount)
	}
	if !hasInstallment {
		t.Errorf("Property 6 Failed: Missing example for INSTALLMENT_BASED")
	}
	if !hasBullet {
		t.Errorf("Property 6 Failed: Missing example for BULLET_REPAYMENT")
	}
	if !hasStatement {
		t.Errorf("Property 6 Failed: Missing example for STATEMENT_BASED")
	}
}

// Property 7: Error Codes Reference Contains Full Documentation Per Error Code
func TestProperty7_ErrorCodesTableCompleteness(t *testing.T) {
	content := readFile(t, "docs/reference/error-codes.md")
	rows := parseMarkdownTables(content)

	errorRowsChecked := 0
	for _, row := range rows {
		// Only check tables with 4 columns (the error code tables)
		if len(row) == 4 {
			errorRowsChecked++
			for colIdx, cell := range row {
				if cell == "" {
					t.Errorf("Property 7 Failed: Row %v contains empty cell at column index %d", row, colIdx)
				}
			}
		}
	}

	if errorRowsChecked == 0 {
		t.Errorf("Property 7 Failed: Found no error code rows of length 4 to validate in error-codes.md")
	}
}

// Property 8: Error Codes Reference Covers All Required HTTP Status Codes
func TestProperty8_HttpStatusCodesCoverage(t *testing.T) {
	requiredStatuses := []string{"200", "201", "400", "401", "404", "409", "422", "500"}
	content := readFile(t, "docs/reference/error-codes.md")

	for _, status := range requiredStatuses {
		t.Run(status, func(t *testing.T) {
			if !strings.Contains(content, status) {
				t.Errorf("Property 8 Failed: HTTP Status %s not found in error-codes.md", status)
			}
		})
	}
}

// Property 9: GL Mapping Guide Covers All Seven Double-Entry Event Types with Full Column Data
func TestProperty9_GLMappingEventMatrixCompleteness(t *testing.T) {
	requiredEvents := []string{
		"Drawdown Settlement",
		"Payment Principal",
		"Payment Interest",
		"Daily Interest Accrual",
		"Payment Penalty",
		"Payment Fee",
		"Write-Off",
	}

	content := readFile(t, "docs/guides/gl-mapping.md")

	// 1. Assert each required event is present in the document
	for _, event := range requiredEvents {
		if !strings.Contains(content, event) {
			t.Errorf("Property 9 Failed: Event %s not found in gl-mapping.md", event)
		}
	}

	// 2. Parse the table and assert that for any row where column 0 matches one of our events, columns 1 and 2 are non-empty
	rows := parseMarkdownTables(content)
	matchedRows := 0

	for _, row := range rows {
		if len(row) >= 3 {
			eventName := row[0]
			matched := false
			for _, req := range requiredEvents {
				if strings.Contains(eventName, req) {
					matched = true
					break
				}
			}
			if matched {
				matchedRows++
				// assert Debit (col 1) and Credit (col 2) are non-empty
				if row[1] == "" {
					t.Errorf("Property 9 Failed: Debit column is empty for event row %v", row)
				}
				if row[2] == "" {
					t.Errorf("Property 9 Failed: Credit column is empty for event row %v", row)
				}
			}
		}
	}

	if matchedRows < len(requiredEvents) {
		t.Errorf("Property 9 Failed: Matched only %d event rows in gl-mapping.md table, expected at least %d", matchedRows, len(requiredEvents))
	}
}

// Property 10: Event Schemas and Examples Validation
func TestProperty10_EventSchemasAndExamples(t *testing.T) {
	events := []string{
		"payment_received",
		"account_in_arrears",
		"account_defaulted",
		"account_written_off",
		"account_restructured",
		"payment_reversed",
		"loan_closed",
		"statement_issued",
		"disbursement_success",
	}

	for _, event := range events {
		t.Run(event, func(t *testing.T) {
			schemaPath := filepath.Join("docs", "reference", "event-schemas", event+".schema.json")
			examplePath := filepath.Join("docs", "reference", "event-schemas", event+".example.json")

			schemaContent := readFile(t, schemaPath)
			exampleContent := readFile(t, examplePath)

			var schemaMap map[string]interface{}
			if err := json.Unmarshal([]byte(schemaContent), &schemaMap); err != nil {
				t.Fatalf("Failed to unmarshal schema for %s: %v", event, err)
			}

			var exampleMap map[string]interface{}
			if err := json.Unmarshal([]byte(exampleContent), &exampleMap); err != nil {
				t.Fatalf("Failed to unmarshal example for %s: %v", event, err)
			}

			// Validate envelope fields
			requiredEnvelopeFields, _ := schemaMap["required"].([]interface{})
			properties, _ := schemaMap["properties"].(map[string]interface{})
			for _, fieldNameVal := range requiredEnvelopeFields {
				fieldName := fieldNameVal.(string)
				val, exists := exampleMap[fieldName]
				if !exists {
					t.Errorf("Envelope field %s is required by schema but missing in example", fieldName)
					continue
				}
				propInfo, _ := properties[fieldName].(map[string]interface{})
				expectedType, _ := propInfo["type"].(string)
				if !validateJSONType(val, expectedType) {
					t.Errorf("Envelope field %s has type %T, but schema expects type %s", fieldName, val, expectedType)
				}
			}

			// Validate payload fields
			payloadProp, _ := properties["payload"].(map[string]interface{})
			requiredPayloadFields, _ := payloadProp["required"].([]interface{})
			payloadProperties, _ := payloadProp["properties"].(map[string]interface{})
			examplePayload, _ := exampleMap["payload"].(map[string]interface{})
			if examplePayload == nil {
				t.Fatalf("Example payload is missing or not an object")
			}

			for _, fieldNameVal := range requiredPayloadFields {
				fieldName := fieldNameVal.(string)
				val, exists := examplePayload[fieldName]
				if !exists {
					t.Errorf("Payload field %s is required by schema but missing in example", fieldName)
					continue
				}
				propInfo, _ := payloadProperties[fieldName].(map[string]interface{})
				expectedType, _ := propInfo["type"].(string)
				if !validateJSONType(val, expectedType) {
					t.Errorf("Payload field %s has type %T, but schema expects %s", fieldName, val, expectedType)
				}
			}
		})
	}
}

func validateJSONType(val interface{}, expected string) bool {
	switch expected {
	case "string":
		_, ok := val.(string)
		return ok
	case "integer":
		// in JSON numbers unmarshal as float64
		f, ok := val.(float64)
		if !ok {
			return false
		}
		return f == float64(int(f))
	case "number":
		_, ok := val.(float64)
		return ok
	case "object":
		_, ok := val.(map[string]interface{})
		return ok
	case "array":
		_, ok := val.([]interface{})
		return ok
	}
	return true
}
