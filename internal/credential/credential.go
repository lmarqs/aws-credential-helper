// Package credential holds the rules: which entry an address belongs to, and what is needed from AWS.
package credential

import "time"

// Secret hides itself when printed. Convert it to a string to use it.
type Secret string

func (Secret) String() string   { return "***" }
func (Secret) GoString() string { return "***" }

type Credential struct {
	Username string
	Secret   Secret
	Expires  time.Time // Zero when unknown.
}
