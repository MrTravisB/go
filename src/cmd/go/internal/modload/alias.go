// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package modload

import (
	"errors"
	"strings"
)

// ImportAlias is the character used to represent the current module path
// in import statements. For example, "@/pkg/foo" expands to "mymodule/pkg/foo"
// where "mymodule" is the module path from go.mod.
const ImportAlias = "@"

// importAliasPrefix is the full prefix to match when checking for aliased
// imports. It combines ImportAlias with the path separator.
const importAliasPrefix = ImportAlias + "/"

// ErrImportAliasNoModule is returned when an @/ import alias is used
// outside of a module context (no go.mod found).
var ErrImportAliasNoModule = errors.New(ImportAlias + " import requires a module (no go.mod found)")

// HasImportAlias reports whether path starts with the import alias prefix (@/).
func HasImportAlias(path string) bool {
	return strings.HasPrefix(path, importAliasPrefix)
}

// ExpandImportAlias expands the @/ prefix in path to the current module path.
// If path doesn't start with @/, it returns the path unchanged with a nil error.
// If no main module is available, it returns the original path and ErrImportAliasNoModule.
// Otherwise, it returns the expanded path (e.g., "@/foo" -> "mymod/foo").
func ExpandImportAlias(loaderstate *State, path string) (string, error) {
	if !HasImportAlias(path) {
		return path, nil
	}

	if loaderstate.MainModules == nil || loaderstate.MainModules.Len() == 0 {
		return path, ErrImportAliasNoModule
	}

	// Use the module containing the current working directory,
	// or fall back to the first main module.
	mainMod := loaderstate.MainModules.ModContainingCWD()
	if mainMod.Path == "" {
		mainMod = loaderstate.MainModules.Versions()[0]
	}

	// "@/foo" -> "mymod/foo" (strip "@", keep "/")
	return mainMod.Path + path[len(ImportAlias):], nil
}
