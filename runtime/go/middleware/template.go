// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package middleware

import (
	"fmt"
	"html/template"

	verba "github.com/MiloCasagrande/verba/runtime/go"
)

// FuncMap returns template helper functions bound to the provided Verba catalog.
func FuncMap(cat *verba.Catalog) template.FuncMap {
	return template.FuncMap{
		"dict": Dict,
		"t": func(id string, options ...any) string {
			if cat == nil {
				return id
			}
			opts := extractTemplateOptions(options)
			return cat.T(id, opts...)
		},
		"tctx": func(context, id string, options ...any) string {
			if cat == nil {
				return id
			}
			opts := []any{verba.Context(context)}
			opts = append(opts, extractTemplateOptions(options)...)
			return cat.T(id, opts...)
		},
	}
}

// Dict creates a map[string]any from alternating key-value arguments for template interpolation.
func Dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict requires an even number of key-value arguments, got %d", len(values))
	}
	dict := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings, got %T at index %d", values[i], i)
		}
		dict[key] = values[i+1]
	}
	return dict, nil
}

func extractTemplateOptions(options []any) []any {
	var opts []any
	mergedArgs := make(verba.Args)

	for _, opt := range options {
		switch o := opt.(type) {
		case map[string]any:
			// Check if map contains explicit "context" key
			if ctxVal, hasCtx := o["context"]; hasCtx {
				if ctxStr, ok := ctxVal.(string); ok && ctxStr != "" {
					opts = append(opts, verba.Context(ctxStr))
				}
			}
			for k, v := range o {
				if k != "context" {
					mergedArgs[k] = v
				}
			}
		case verba.Args:
			for k, v := range o {
				mergedArgs[k] = v
			}
		case verba.Option:
			opts = append(opts, o)
		}
	}

	if len(mergedArgs) > 0 {
		opts = append(opts, mergedArgs)
	}
	return opts
}
