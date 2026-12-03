//go:build ignore

package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	workspaceDir = `c:\Users\Jafar Rohmadi\Project\lending-engine-core`

	entities = map[string]bool{
		"InstallmentSchedule": true,
		"BillingStatement":    true,
		"CreditTransaction":   true,
		"JournalEntry":        true,
		"JournalLine":         true,
		"FundingAllocation":   true,
		"OutboxEvent":         true,
		"BuildJournalEntry":   true,
		"BuildJournalLine":    true,
	}

	aggregates = map[string]bool{
		"CreditAccount":             true,
		"Payment":                   true,
		"FundingSource":             true,
		"CreditProduct":             true,
		"BuildFundingSource":        true,
		"BuildCreditProduct":        true,
		"CanWriteOffAutomatic":      true,
		"CanWriteOffManual":         true,
		"CanFreeze":                 true,
		"CanUnfreeze":               true,
		"IsPastArrearsTolerance":    true,
		"QualifiesForDefault":       true,
		"BuildJournalEntryIfNeeded": true,
	}

	services = map[string]bool{
		"ScheduleParams":             true,
		"GenerateSchedules":          true,
		"AllocateInstallmentPayment": true,
		"PaymentAllocationResult":    true,
		"ComputeDailyInterest":       true,
		"ComputePenaltyForPrincipal": true,
		"DistributeAmount":           true,
		"RoundDecimal":               true,
		"DueAmounts":                 true,
		"ComponentAllocation":        true,
		"AllocateComponents":         true,
		"ParseAllocationOrder":       true,
		"CapPolicyConfig":            true,
		"NewCapPolicyConfig":         true,
	}
)

func main() {
	entityDir := filepath.Join(workspaceDir, "internal", "pkg", "core-engine", "domain", "entity")
	serviceDir := filepath.Join(workspaceDir, "internal", "pkg", "core-engine", "domain", "service")

	// 1. Rename package declarations in entity and service directories
	renamePackageInDir(entityDir, "entity")
	renamePackageInDir(serviceDir, "service")

	// 2. Process all Go files in the workspace
	err := filepath.WalkDir(workspaceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "vendor" || d.Name() == ".git" || d.Name() == ".gemini" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".go" {
			processGoFile(path)
		}
		return nil
	})
	if err != nil {
		fmt.Printf("Error walking filepath: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Restructuring and package/import updates complete.")
}

func renamePackageInDir(dir, newPkgName string) {
	files, err := os.ReadDir(dir)
	if err != nil {
		fmt.Printf("Error reading dir %s: %v\n", dir, err)
		return
	}
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == ".go" {
			path := filepath.Join(dir, f.Name())
			content, err := os.ReadFile(path)
			if err != nil {
				fmt.Printf("Error reading file %s: %v\n", path, err)
				continue
			}
			s := string(content)
			s = strings.Replace(s, "package aggregate", "package "+newPkgName, 1)
			err = os.WriteFile(path, []byte(s), 0644)
			if err != nil {
				fmt.Printf("Error writing file %s: %v\n", path, err)
			}
		}
	}
}

// prefixWord adds the given prefix to occurrences of name, unless name is already prefixed with "."
func prefixWord(content, name, prefix string) string {
	re := regexp.MustCompile(`([.\w]+)?\b` + name + `\b`)
	return re.ReplaceAllStringFunc(content, func(match string) string {
		if strings.Contains(match, ".") {
			return match
		}
		return prefix + "." + match
	})
}

func processGoFile(path string) {
	contentBytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("Error reading file %s: %v\n", path, err)
		return
	}
	content := string(contentBytes)

	// Determine if the file is in our domain entity/aggregate/service folders
	rel, _ := filepath.Rel(workspaceDir, path)
	inEntity := strings.HasPrefix(rel, filepath.Join("internal", "pkg", "core-engine", "domain", "entity"))
	inAggregate := strings.HasPrefix(rel, filepath.Join("internal", "pkg", "core-engine", "domain", "aggregate"))
	inService := strings.HasPrefix(rel, filepath.Join("internal", "pkg", "core-engine", "domain", "service"))

	oldImport := "github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	newAggregateImport := "github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	newEntityImport := "github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	newServiceImport := "github.com/crediq/core/internal/pkg/core-engine/domain/service"

	// Replace old import path
	content = strings.ReplaceAll(content, `"`+oldImport+`"`, `"`+newAggregateImport+`"`)

	// Perform replacements for names
	// First, replace prefix "aggregate."
	for name := range entities {
		re := regexp.MustCompile(`\baggregate\.` + name + `\b`)
		if inEntity {
			content = re.ReplaceAllString(content, name)
		} else {
			content = re.ReplaceAllString(content, "entity."+name)
		}
	}
	for name := range services {
		re := regexp.MustCompile(`\baggregate\.` + name + `\b`)
		if inService {
			content = re.ReplaceAllString(content, name)
		} else {
			content = re.ReplaceAllString(content, "service."+name)
		}
	}
	for name := range aggregates {
		re := regexp.MustCompile(`\baggregate\.` + name + `\b`)
		if inAggregate {
			content = re.ReplaceAllString(content, name)
		} else {
			content = re.ReplaceAllString(content, "aggregate."+name)
		}
	}

	// Inside the domain packages, prefix references appropriately if they are unprefixed
	if inAggregate {
		for name := range entities {
			content = prefixWord(content, name, "entity")
		}
		for name := range services {
			content = prefixWord(content, name, "service")
		}
	}
	if inService {
		for name := range entities {
			content = prefixWord(content, name, "entity")
		}
		for name := range aggregates {
			content = prefixWord(content, name, "aggregate")
		}
	}
	if inEntity {
		for name := range aggregates {
			content = prefixWord(content, name, "aggregate")
		}
	}

	// Add new imports as required
	var importsToAdd []string
	if inEntity {
		if strings.Contains(content, "aggregate.") && !strings.Contains(content, newAggregateImport) {
			importsToAdd = append(importsToAdd, newAggregateImport)
		}
		if strings.Contains(content, "service.") && !strings.Contains(content, newServiceImport) {
			importsToAdd = append(importsToAdd, newServiceImport)
		}
	} else if inAggregate {
		if strings.Contains(content, "entity.") && !strings.Contains(content, newEntityImport) {
			importsToAdd = append(importsToAdd, newEntityImport)
		}
		if strings.Contains(content, "service.") && !strings.Contains(content, newServiceImport) {
			importsToAdd = append(importsToAdd, newServiceImport)
		}
	} else if inService {
		if strings.Contains(content, "entity.") && !strings.Contains(content, newEntityImport) {
			importsToAdd = append(importsToAdd, newEntityImport)
		}
		if strings.Contains(content, "aggregate.") && !strings.Contains(content, newAggregateImport) {
			importsToAdd = append(importsToAdd, newAggregateImport)
		}
	} else {
		// Non-domain package file (e.g. usecase)
		if strings.Contains(content, "entity.") && !strings.Contains(content, newEntityImport) {
			importsToAdd = append(importsToAdd, newEntityImport)
		}
		if strings.Contains(content, "service.") && !strings.Contains(content, newServiceImport) {
			importsToAdd = append(importsToAdd, newServiceImport)
		}
		if strings.Contains(content, "aggregate.") && !strings.Contains(content, newAggregateImport) {
			importsToAdd = append(importsToAdd, newAggregateImport)
		}
	}

	if len(importsToAdd) > 0 {
		// Insert into import block
		importBlockRe := regexp.MustCompile(`import \(([\s\S]*?)\)`)
		if importBlockRe.MatchString(content) {
			content = importBlockRe.ReplaceAllStringFunc(content, func(match string) string {
				sub := importBlockRe.FindStringSubmatch(match)[1]
				for _, imp := range importsToAdd {
					if !strings.Contains(sub, `"`+imp+`"`) {
						sub += fmt.Sprintf("\n\t\"%s\"", imp)
					}
				}
				return fmt.Sprintf("import (%s)", sub)
			})
		} else {
			singleImportRe := regexp.MustCompile(`import "([^"]+)"`)
			if singleImportRe.MatchString(content) {
				content = singleImportRe.ReplaceAllStringFunc(content, func(match string) string {
					impPath := singleImportRe.FindStringSubmatch(match)[1]
					block := fmt.Sprintf("import (\n\t\"%s\"", impPath)
					for _, imp := range importsToAdd {
						block += fmt.Sprintf("\n\t\"%s\"", imp)
					}
					block += "\n)"
					return block
				})
			}
		}
	}

	// Write changes back to file
	err = os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		fmt.Printf("Error writing file %s: %v\n", path, err)
	}
}
