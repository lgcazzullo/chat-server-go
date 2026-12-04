package arch

import "testing"

// Pins each rule with a known-good and known-bad import, so the rules stay
// meaningful even while few features exist in the codebase.
func TestViolationRules(t *testing.T) {
	const in = module + "/internal/"
	cases := []struct {
		name, pkg, imp string
		wantViolation  bool
	}{
		{"feature imports another feature", in + "messaging/app", in + "friendship/app", true},
		{"feature imports another feature's domain", in + "friendship/domain", in + "identity/domain", true},
		{"feature imports shared", in + "messaging/app", in + "shared", false},
		{"feature app imports own domain", in + "identity/app", in + "identity/domain", false},
		{"feature adapters import own app", in + "identity/adapters/http", in + "identity/app", false},
		{"domain imports own app", in + "identity/domain", in + "identity/app", true},
		{"domain imports own adapters", in + "identity/domain", in + "identity/adapters/pg", true},
		{"domain imports platform", in + "identity/domain", in + "platform/db", true},
		{"adapters import platform", in + "identity/adapters/pg", in + "platform/db", false},
		{"feature imports bootstrap", in + "identity/app", in + "bootstrap", true},
		{"bootstrap imports features", in + "bootstrap", in + "identity/adapters/http", false},
		{"shared imports platform", in + "shared", in + "platform/db", true},
		{"external import", in + "identity/app", "github.com/gin-gonic/gin", false},
		{"domain imports pgx", in + "identity/domain", "github.com/jackc/pgx/v5", true},
		{"domain imports gin", in + "identity/domain", "github.com/gin-gonic/gin", true},
		{"domain imports goose", in + "identity/domain", "github.com/pressly/goose/v3", true},
		{"domain imports stdlib", in + "identity/domain", "errors", false},
		{"adapters import pgx", in + "identity/adapters/pg", "github.com/jackc/pgx/v5/pgxpool", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := violation(tc.pkg, tc.imp) != ""
			if got != tc.wantViolation {
				t.Fatalf("violation(%s -> %s) = %v, want %v", tc.pkg, tc.imp, got, tc.wantViolation)
			}
		})
	}
}
