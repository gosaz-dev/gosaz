package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const gosazServerImport = `"github.com/gosaz-dev/gosaz/server"`

// serverMainPath returns the server entry point created by every project template.
func serverMainPath(projectRoot string) string {
	return filepath.Join(projectRoot, "cmd", "server", "main.go")
}

// projectModulePath returns the module directive declared by the project.
func projectModulePath(projectRoot string) (string, error) {
	moduleBytes, err := os.ReadFile(filepath.Clean(filepath.Join(projectRoot, "go.mod")))
	if err != nil {
		return "", fmt.Errorf("failed to read go.mod: %w", err)
	}
	for _, line := range strings.Split(string(moduleBytes), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("go.mod has no module directive")
}

// checkAppWiring validates whether appName can be imported by the server entry
// point without changing any files. A missing server entry point is allowed so
// apps can still be scaffolded in projects with custom layouts.
func checkAppWiring(projectRoot, appName string) (mainPath, modulePath, content string, mainExists, alreadyWired bool, err error) {
	mainPath = serverMainPath(projectRoot)
	mainBytes, readErr := os.ReadFile(filepath.Clean(mainPath))
	if os.IsNotExist(readErr) {
		return mainPath, "", "", false, false, nil
	}
	if readErr != nil {
		return "", "", "", false, false, fmt.Errorf("failed to read cmd/server/main.go: %w", readErr)
	}

	modulePath, err = projectModulePath(projectRoot)
	if err != nil {
		return "", "", "", false, false, fmt.Errorf("failed to wire app: %w", err)
	}
	content = string(mainBytes)
	appImport := fmt.Sprintf("%q", modulePath+"/app/"+appName)
	if strings.Contains(content, appImport) {
		return mainPath, modulePath, content, true, true, nil
	}
	if !strings.Contains(content, gosazServerImport) {
		return "", "", "", false, false, fmt.Errorf("failed to wire app: server import not found in cmd/server/main.go")
	}
	return mainPath, modulePath, content, true, false, nil
}

func validateAppWiring(projectRoot, appName string) error {
	_, _, _, _, _, err := checkAppWiring(projectRoot, appName)
	return err
}

// wireApp adds appName as a blank import to the scaffolded server entry point.
// It returns false only when the project has no generated server entry point.
func wireApp(projectRoot, appName string) (bool, error) {
	mainPath, modulePath, content, mainExists, alreadyWired, err := checkAppWiring(projectRoot, appName)
	if err != nil || !mainExists || alreadyWired {
		return mainExists, err
	}
	content = strings.Replace(content, gosazServerImport, fmt.Sprintf("_ %q\n\t%s", modulePath+"/app/"+appName, gosazServerImport), 1)
	if err := writeFormattedGoFile(mainPath, []byte(content), 0600); err != nil {
		return false, fmt.Errorf("failed to update cmd/server/main.go: %w", err)
	}
	return true, nil
}
