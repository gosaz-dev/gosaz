package generation

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/spf13/cobra"
)

// GenerateCommand creates the generate command
type GenerateCommand struct{}

// NewGenerateCommand creates a new instance of GenerateCommand
func NewGenerateCommand() *GenerateCommand {
	return &GenerateCommand{}
}

// Definition returns the cobra command definition
func (c *GenerateCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate [app | app.Model ...]",
		Short: "Generate code from schema definitions",
		Long:  "Parse schema definitions and generate type-safe models, managers, querysets, and REST APIs. With no arguments, generates all apps under the configured apps root (apps.dir, default ./app). Pass app names or app.Model arguments to filter.",
	}
	cmd.Flags().String("models", "", "Directory containing schema definitions (default: apps.dir from config, else ./app)")
	cmd.Flags().Bool("no-api", false, "Skip generating REST API ViewSets, Serializers, and routes")
	cmd.Flags().Bool("api", true, "Generate REST API ViewSets, Serializers, and routes (enabled by default)")
	_ = cmd.Flags().MarkHidden("api")
	cmd.Flags().Bool("strict", true, "Fail when model expressions cannot be evaluated during generation")
	cmd.Flags().Bool("check", false, "Check whether generated files are up to date without writing; exit non-zero if stale")
	cmd.Flags().Bool("dry-run", false, "List what would change without writing files")
	core.MustMarkDirFlags(cmd, "models")
	cmd.MarkFlagsMutuallyExclusive("check", "dry-run")
	cmd.MarkFlagsMutuallyExclusive("no-api", "api")
	return cmd
}

type discoveredApp struct {
	dir         string
	relName     string
	pkgName     string
	defs        []*codegen.ModelDefinition
	diagnostics []codegen.Diagnostic
}

// Execute runs the command logic
func (c *GenerateCommand) Execute(ctx *core.Context, args []string) error {
	if ctx == nil || ctx.Cmd == nil {
		return fmt.Errorf("missing command context")
	}
	if err := ctx.Cmd.ValidateFlagGroups(); err != nil {
		return err
	}

	out := ctx.Cmd.OutOrStdout()
	errOut := ctx.Cmd.ErrOrStderr()

	strict, err := ctx.Cmd.Flags().GetBool("strict")
	if err != nil {
		return fmt.Errorf("failed to get strict flag: %w", err)
	}
	noAPI, err := ctx.Cmd.Flags().GetBool("no-api")
	if err != nil {
		return fmt.Errorf("failed to get no-api flag: %w", err)
	}
	apiFlag, err := ctx.Cmd.Flags().GetBool("api")
	if err != nil {
		return fmt.Errorf("failed to get api flag: %w", err)
	}
	generateAPI := !noAPI && apiFlag

	checkMode, err := ctx.Cmd.Flags().GetBool("check")
	if err != nil {
		return fmt.Errorf("failed to get check flag: %w", err)
	}
	dryRun, err := ctx.Cmd.Flags().GetBool("dry-run")
	if err != nil {
		return fmt.Errorf("failed to get dry-run flag: %w", err)
	}
	dryRunMode := dryRun || checkMode

	rootDir := core.ModelsDir(ctx)
	rootInfo, statErr := os.Stat(rootDir)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return fmt.Errorf("models directory %q not found: create an app with 'saz add app <name>', or pass --models <dir> / set apps.dir in config.yaml", rootDir)
		}
		return fmt.Errorf("check models directory %q: %w", rootDir, statErr)
	}
	if !rootInfo.IsDir() {
		return fmt.Errorf("models path %q is not a directory", rootDir)
	}

	candidates, err := discoverCandidatePackageDirs(rootDir)
	if err != nil {
		return err
	}

	cleanRoot := filepath.Clean(rootDir)
	rootHasModels := false
	var discovered []discoveredApp
	for _, dir := range candidates {
		rel, relErr := filepath.Rel(cleanRoot, dir)
		if relErr != nil || rel == "." {
			rel = filepath.Base(filepath.Clean(dir))
		}
		relName := filepath.ToSlash(rel)

		parser := codegen.NewASTParser()
		defs, parseErr := parser.ParsePackageDir(dir)
		if parseErr != nil {
			return fmt.Errorf("generation failed for %s: %w", relName, parseErr)
		}
		diags := parser.Diagnostics()
		if len(defs) == 0 && len(diags) == 0 {
			continue
		}
		if filepath.Clean(dir) == cleanRoot {
			rootHasModels = true
		}
		pkgName := filepath.Base(dir)
		if len(defs) > 0 && defs[0].Package != "" {
			pkgName = defs[0].Package
		}
		discovered = append(discovered, discoveredApp{
			dir:         dir,
			relName:     relName,
			pkgName:     pkgName,
			defs:        defs,
			diagnostics: diags,
		})
	}
	multiApp := !rootHasModels

	selected, err := filterApps(discovered, args, rootDir, multiApp)
	if err != nil {
		return err
	}

	// Pre-flight 1: strict diagnostic check before touching any files.
	var allDiagnostics []codegen.Diagnostic
	for _, app := range selected {
		allDiagnostics = append(allDiagnostics, app.diagnostics...)
	}
	if err := reportDiagnostics(errOut, allDiagnostics, strict); err != nil {
		return err
	}

	// Pre-flight 2: validate API eligibility across all selected apps before writing.
	if generateAPI {
		for _, app := range selected {
			apiPath := filepath.Join(app.dir, "api.go")
			info, lstatErr := os.Lstat(apiPath)
			if lstatErr == nil {
				if info.IsDir() {
					return fmt.Errorf("generation failed for %s: destination %s is a directory", app.relName, apiPath)
				}
				if info.Mode()&os.ModeSymlink != 0 {
					if target, targetErr := os.Stat(apiPath); targetErr == nil && target.IsDir() {
						return fmt.Errorf("generation failed for %s: destination %s is a directory", app.relName, apiPath)
					}
				}
				continue
			}
			if !os.IsNotExist(lstatErr) {
				return fmt.Errorf("generation failed for %s: failed to inspect %s: %w", app.relName, apiPath, lstatErr)
			}
			if validateErr := codegen.ValidateAPIModels(app.defs); validateErr != nil {
				return fmt.Errorf("generation failed for %s: failed to generate API code: %w", app.relName, validateErr)
			}
		}
	}

	extraAPIDirs := make(map[string]bool)
	var staleFiles []string
	var changedCount int

	for _, app := range selected {
		gen := codegen.NewGenerator(app.dir, app.dir).
			SetNonRecursive(true).
			SetGenerateAPI(generateAPI)
		res, genErr := gen.GenerateWithOptions(codegen.GenerateOptions{DryRun: dryRunMode})
		if genErr != nil {
			return fmt.Errorf("generation failed for %s: %w", app.relName, genErr)
		}
		if res.HasAPIRoutes {
			extraAPIDirs[app.dir] = true
		}

		parts := make([]string, 0, len(res.Files))
		for _, f := range res.Files {
			parts = append(parts, fmt.Sprintf("%s %s", filepath.Base(f.Path), formatStatus(f.Status, dryRun)))
			if f.Status == codegen.FileCreated || f.Status == codegen.FileUpdated {
				staleFiles = append(staleFiles, f.Path)
				changedCount++
			}
		}
		if len(parts) > 0 {
			fmt.Fprintf(out, "%s: %s\n", app.relName, strings.Join(parts, ", "))
		}
	}

	// Sync <appsRoot>/routes_gen.go on full (unfiltered) multi-app runs with API enabled.
	if multiApp && len(args) == 0 && generateAPI {
		routesRes, routesErr := codegen.SyncAppRoutes(rootDir, extraAPIDirs, dryRunMode)
		if routesErr != nil {
			return fmt.Errorf("failed to sync routes_gen.go: %w", routesErr)
		}
		if routesRes.Path != "" {
			fmt.Fprintf(out, "%s: %s\n", filepath.ToSlash(routesRes.Path), formatStatus(routesRes.Status, dryRun))
			if routesRes.Status == codegen.FileCreated || routesRes.Status == codegen.FileUpdated {
				staleFiles = append(staleFiles, routesRes.Path)
				changedCount++
			}
		}
	}

	if checkMode {
		if len(staleFiles) > 0 {
			return fmt.Errorf("%d generated file(s) out of date (%s); run 'saz generate'", len(staleFiles), strings.Join(staleFiles, ", "))
		}
		fmt.Fprintln(out, "✓ Generated files are up to date")
		return nil
	}

	if dryRun {
		if changedCount == 0 {
			fmt.Fprintln(out, "✓ Dry run: no files would change")
		} else {
			fmt.Fprintf(out, "✓ Dry run: %d file(s) would change\n", changedCount)
		}
		return nil
	}

	if len(selected) == 0 {
		fmt.Fprintf(out, "✓ No models found under %s\n", rootDir)
		return nil
	}
	if changedCount == 0 {
		fmt.Fprintf(out, "✓ Generated code is up to date (%d %s)\n", len(selected), pluralApp(len(selected)))
		return nil
	}
	fmt.Fprintf(out, "✓ Generated code for %d %s\n", len(selected), pluralApp(len(selected)))
	return nil
}

func discoverCandidatePackageDirs(rootDir string) ([]string, error) {
	var dirs []string
	cleanRoot := filepath.Clean(rootDir)

	err := filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		if path != cleanRoot && shouldSkipAppDir(d.Name()) {
			return filepath.SkipDir
		}

		entries, readErr := os.ReadDir(path)
		if readErr != nil {
			return fmt.Errorf("failed to read directory %s: %w", path, readErr)
		}
		hasGoSource := false
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			if strings.HasSuffix(name, ".gen.go") || strings.HasSuffix(name, "gen.go") {
				continue
			}
			fullPath := filepath.Join(path, name)
			if _, statErr := os.Stat(fullPath); statErr != nil {
				return fmt.Errorf("failed to inspect %s: %w", fullPath, statErr)
			}
			hasGoSource = true
		}
		if hasGoSource {
			dirs = append(dirs, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(dirs)
	return dirs, nil
}

func shouldSkipAppDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "vendor", "node_modules", "testdata":
		return true
	}
	return false
}

func filterApps(discovered []discoveredApp, args []string, rootDir string, multiApp bool) ([]discoveredApp, error) {
	if len(args) == 0 {
		return discovered, nil
	}

	selected := make([]discoveredApp, 0, len(args))
	seen := make(map[string]bool, len(args))

	for _, rawArg := range args {
		arg := strings.TrimSpace(rawArg)
		if arg == "" {
			return nil, fmt.Errorf("invalid target %q: expected <app> or <app>.<Model>", rawArg)
		}
		appPart, modelPart, hasDot := strings.Cut(arg, ".")
		if hasDot && (appPart == "" || modelPart == "") {
			return nil, fmt.Errorf("invalid target %q: expected <app> or <app>.<Model>", rawArg)
		}

		// In single-package mode, allow a bare Model name as well as pkg or pkg.Model.
		if !multiApp && len(discovered) == 1 && !hasDot {
			only := discovered[0]
			if appMatchesExact(only, appPart) || hasModel(only.defs, appPart) {
				if !seen[only.dir] {
					seen[only.dir] = true
					selected = append(selected, only)
				}
				continue
			}
			return nil, fmt.Errorf("target %q not found in %s", rawArg, rootDir)
		}

		matched, err := matchApp(discovered, appPart, rootDir)
		if err != nil {
			return nil, err
		}
		if hasDot && !hasModel(matched.defs, modelPart) {
			available := make([]string, 0, len(matched.defs))
			for _, def := range matched.defs {
				available = append(available, def.Name)
			}
			return nil, fmt.Errorf("model %q not found in app %q (available: %s)", modelPart, matched.relName, strings.Join(available, ", "))
		}
		if !seen[matched.dir] {
			seen[matched.dir] = true
			selected = append(selected, matched)
		}
	}
	return selected, nil
}

func appMatchesExact(app discoveredApp, target string) bool {
	norm := filepath.ToSlash(strings.Trim(target, "/"))
	return app.relName == norm || app.pkgName == norm || filepath.Base(app.dir) == norm
}

func matchApp(discovered []discoveredApp, target, rootDir string) (discoveredApp, error) {
	norm := filepath.ToSlash(strings.Trim(target, "/"))

	// Prefer exact relative-path match (e.g. "shop/catalog" or "blog").
	for _, app := range discovered {
		if app.relName == norm {
			return app, nil
		}
	}

	// Fall back to leaf directory name or package name.
	var matches []discoveredApp
	for _, app := range discovered {
		if app.pkgName == norm || filepath.Base(app.dir) == norm {
			matches = append(matches, app)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		names := make([]string, 0, len(matches))
		for _, m := range matches {
			names = append(names, m.relName)
		}
		return discoveredApp{}, fmt.Errorf("ambiguous app %q matches multiple apps (%s); specify the relative path", target, strings.Join(names, ", "))
	}
	return discoveredApp{}, fmt.Errorf("app %q not found under %s", target, rootDir)
}

func hasModel(defs []*codegen.ModelDefinition, name string) bool {
	for _, def := range defs {
		if def != nil && def.Name == name {
			return true
		}
	}
	return false
}

func reportDiagnostics(errOut io.Writer, diagnostics []codegen.Diagnostic, strict bool) error {
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(errOut, "warning: %s\n", diagnostic)
	}
	if strict && len(diagnostics) > 0 {
		first := diagnostics[0]
		return fmt.Errorf("generation found %d model expressions that cannot be evaluated (first: %s.%s in %s:%d); see warnings", len(diagnostics), first.Model, first.Method, first.File, first.Line)
	}
	return nil
}

func formatStatus(status codegen.FileStatus, dryRun bool) string {
	if !dryRun {
		return string(status)
	}
	switch status {
	case codegen.FileCreated:
		return "would create"
	case codegen.FileUpdated:
		return "would update"
	default:
		return string(status)
	}
}

func pluralApp(n int) string {
	if n == 1 {
		return "app"
	}
	return "apps"
}
