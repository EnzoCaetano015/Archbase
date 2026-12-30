package app

import (
	"context"
	"fmt"
	"time"

	"github.com/EnzoCaetano015/Archbase/internal/registry"
	archrules "github.com/EnzoCaetano015/Archbase/internal/rules"
	"github.com/EnzoCaetano015/Archbase/internal/workspace"
)

type Action string

const (
	ListPatterns   Action = "patterns"
	ListRules      Action = "rules"
	InspectPattern Action = "inspect"
	InspectRule    Action = "rules inspect"
	ResolvePath    Action = "resolve"
	AddPattern     Action = "add"
	CreatePattern  Action = "create"
	ExportRule     Action = "rules add"
	RemoveRule     Action = "remove"
)

type Options struct {
	ProjectRoot  string
	URL          string
	Ref          string
	Subdirectory string
	CacheRoot    string
	TTL          time.Duration
}

type Dependencies struct {
	FileSystem          workspace.FileSystem
	RuleFileSystem      archrules.ExportFileSystem
	ResolverFactory     func(context.Context, Options) (*registry.Resolver, error)
	RuleResolverFactory func(context.Context, Options, *registry.Resolver) (*archrules.Resolver, error)
}

type Request struct {
	Action                 Action
	ID, Path, From, Format string
	Overwrite, Merge, All  bool
	WithNames              bool
}

func (r Request) Writes() bool {
	return r.Action == AddPattern || r.Action == CreatePattern || r.Action == ExportRule || r.Action == RemoveRule
}

// Result is shared by the shell and the interactive application.
// Neither presentation parses text or launches the CLI as a subprocess.
type Result struct {
	Action     Action
	Patterns   []registry.Entry
	Rules      []archrules.Entry
	Pattern    *registry.Pattern
	Rule       *archrules.Rule
	Resolution *workspace.Resolution
	Installed  *workspace.Installed
	Exported   *archrules.ExportResult
	Removed    *archrules.RemoveResult
	ID         string
	Warnings   []error
	Names      map[string]string
}

type Operations struct {
	dependencies Dependencies
	options      Options
}

func New(dependencies Dependencies, options Options) Operations {
	return Operations{dependencies: dependencies, options: options}
}

func (o Operations) Options() Options { return o.options }

func (o Operations) WithOptions(options Options) Operations {
	o.options = options
	return o
}

func (o Operations) WithProjectRoot(root string) Operations {
	o.options.ProjectRoot = root
	return o
}

func (o Operations) Run(ctx context.Context, r Request) (Result, error) {
	result := Result{Action: r.Action, ID: r.ID}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	// Removal needs only local export ownership, never a registry connection.
	if r.Action == RemoveRule {
		exporter, err := archrules.NewExporter(o.dependencies.RuleFileSystem)
		if err != nil {
			return result, err
		}
		removed, err := exporter.RemoveContext(ctx, r.ID, archrules.RemoveOptions{Destination: r.Path, All: r.All})
		result.Removed = &removed
		return result, err
	}
	var format archrules.Format
	if r.Action == ExportRule {
		var err error
		format, err = archrules.ParseFormat(r.Format)
		if err != nil {
			return result, err
		}
	}
	ws, patterns, err := NewWorkspace(ctx, o.dependencies, o.options)
	if err != nil {
		return result, err
	}
	switch r.Action {
	case ListPatterns:
		listed, err := patterns.List(ctx)
		result.Patterns, result.Warnings = listed.Entries, listed.Warnings
		if err == nil && r.WithNames {
			result.Names = make(map[string]string, len(listed.Entries))
			for _, entry := range listed.Entries {
				if err := ctx.Err(); err != nil {
					return result, err
				}
				resolved, err := patterns.ResolveManifest(ctx, entry.ID.String())
				if err != nil {
					return result, err
				}
				result.Names[entry.ID.String()] = resolved.Manifest.Name
			}
		}
		return result, err
	case InspectPattern:
		if _, parseErr := registry.ParsePatternID(r.ID); parseErr == nil {
			resolved, err := patterns.Resolve(ctx, r.ID)
			result.Pattern, result.Warnings = &resolved.Pattern, resolved.Warnings
			return result, err
		}
		resolved, err := ws.Resolve(ctx, r.ID)
		result.Resolution, result.Pattern, result.Warnings = &resolved, &resolved.Pattern, resolved.Warnings
		return result, err
	case ResolvePath:
		resolved, err := ws.Resolve(ctx, r.Path)
		result.Resolution, result.Warnings = &resolved, resolved.Warnings
		return result, err
	case AddPattern, CreatePattern:
		var installed workspace.Installed
		if r.Action == AddPattern {
			installed, err = ws.Add(ctx, r.ID, r.Path)
		} else {
			installed, err = ws.Create(ctx, r.ID, r.Path, r.From)
		}
		result.Installed, result.Warnings = &installed, installed.Warnings
		return result, err
	case ListRules, InspectRule, ExportRule:
		rules, err := o.dependencies.RuleResolverFactory(ctx, o.options, patterns)
		if err != nil {
			return result, err
		}
		if r.Action == ListRules {
			listed, err := rules.List(ctx)
			result.Rules, result.Warnings = listed.Entries, listed.Warnings
			if err == nil && r.WithNames {
				result.Names = make(map[string]string, len(listed.Entries))
				for _, entry := range listed.Entries {
					if err := ctx.Err(); err != nil {
						return result, err
					}
					resolved, err := rules.Resolve(ctx, entry.ID.String())
					if err != nil {
						return result, err
					}
					result.Names[entry.ID.String()] = resolved.Rule.Definition.Name
				}
			}
			return result, err
		}
		resolved, err := rules.Resolve(ctx, r.ID)
		if err != nil {
			return result, err
		}
		result.Rule, result.Warnings = &resolved.Rule, resolved.Warnings
		if r.Action == InspectRule {
			return result, nil
		}
		exporter, err := archrules.NewExporter(o.dependencies.RuleFileSystem)
		if err != nil {
			return result, err
		}
		exported, err := exporter.ExportContext(ctx, resolved.Rule, format, archrules.ExportOptions{Destination: r.Path, Overwrite: r.Overwrite, Merge: r.Merge})
		result.Exported = &exported
		return result, err
	default:
		return result, fmt.Errorf("unknown action %q", r.Action)
	}
}

func NewWorkspace(ctx context.Context, dependencies Dependencies, options Options) (*workspace.Service, *registry.Resolver, error) {
	resolver, err := dependencies.ResolverFactory(ctx, options)
	if err != nil {
		return nil, nil, err
	}
	workspaceService, err := workspace.NewService(dependencies.FileSystem, resolver)
	if err == nil && options.ProjectRoot != "" {
		workspaceService = workspaceService.WithProjectRoot(options.ProjectRoot)
	}
	return workspaceService, resolver, err
}
