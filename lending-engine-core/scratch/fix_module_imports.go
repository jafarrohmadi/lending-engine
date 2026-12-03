//go:build ignore

package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	filesToFix := []string{
		`internal/pkg/module/repository/collection_repository.go`,
		`internal/pkg/module/repository/company_repository.go`,
		`internal/pkg/module/repository/outbox_repository.go`,
		`internal/pkg/module/repository/product_repository.go`,
		`internal/pkg/module/repository/webhook_repository.go`,
		`internal/pkg/module/model/response/collection_action_response.go`,
		`internal/pkg/module/model/response/collection_case_response.go`,
		`internal/pkg/module/model/response/company_response.go`,
		`internal/pkg/module/model/response/product_response.go`,
		`internal/pkg/module/model/response/webhook_response.go`,
	}

	workspace := `c:/Users/Jafar Rohmadi/Project/lending-engine-core`

	for _, relPath := range filesToFix {
		fullPath := filepath.Join(workspace, filepath.FromSlash(relPath))
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			fmt.Printf("File not found: %s\n", fullPath)
			continue
		}

		data, err := ioutil.ReadFile(fullPath)
		if err != nil {
			fmt.Printf("Error reading file %s: %v\n", fullPath, err)
			continue
		}

		content := string(data)
		lines := strings.Split(content, "\n")
		var newLines []string

		targetToRemove := `"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"`
		if strings.Contains(relPath, "product_response.go") {
			targetToRemove = `"github.com/crediq/core/internal/pkg/module/model/aggregate"`
		}

		removed := false
		for _, line := range lines {
			if strings.Contains(line, targetToRemove) {
				fmt.Printf("Removing %s from %s\n", targetToRemove, relPath)
				removed = true
				continue
			}
			newLines = append(newLines, line)
		}

		if removed {
			newContent := strings.Join(newLines, "\n")
			err = ioutil.WriteFile(fullPath, []byte(newContent), 0644)
			if err != nil {
				fmt.Printf("Error writing file %s: %v\n", fullPath, err)
			}
		}
	}
}
