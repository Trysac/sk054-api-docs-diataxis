// Package apidocsdiataxis is a small, dependency-free Go library: Structure API docs into Diataxis quadrants (tutorial, how-to, reference, explanation) and check that every example matches the OpenAPI spec or code. File-only, no network
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package apidocsdiataxis
