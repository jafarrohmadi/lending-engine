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
	workspace := `c:/Users/Jafar Rohmadi/Project/lending-engine-core`
	moduleDir := filepath.Join(workspace, "internal", "pkg", "module")

	err := filepath.Walk(moduleDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}

		data, err := ioutil.ReadFile(path)
		if err != nil {
			return err
		}

		content := string(data)
		lines := strings.Split(content, "\n")
		var newLines []string
		removed := false

		targetToRemove := `"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"`

		for _, line := range lines {
			if strings.Contains(line, targetToRemove) {
				fmt.Printf("Removing %s from %s\n", targetToRemove, path)
				removed = true
				continue
			}
			newLines = append(newLines, line)
		}

		if removed {
			newContent := strings.Join(newLines, "\n")
			err = ioutil.WriteFile(path, []byte(newContent), info.Mode())
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error walking: %v\n", err)
	}
}
