// Package shared holds the minimal vocabulary every feature may depend on:
// identifiers, time and the events features publish to each other. It must never import a feature or platform package.
package shared

import "time"

// Clock is the only source of "now" in the system, so time-dependent rules
// (token expirations, ticket TTLs) can be exercised in tests without sleeping.
type Clock interface {
	Now() time.Time
}

// SystemClock reads the real wall clock in UTC.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }
