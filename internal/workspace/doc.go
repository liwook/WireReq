// Package workspace holds the persisted model of a WireReq workspace.
//
// The types in this package are plain data. They do not depend on the UI or on
// the HTTP engine, and can be encoded to JSON and stored on disk without
// writing secrets into the file. Sensitive fields use SensitiveValue or hold a
// secret reference instead of the secret itself.
package workspace
