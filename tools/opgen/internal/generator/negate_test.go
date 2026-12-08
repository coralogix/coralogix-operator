package generator

import (
	"strings"
	"testing"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// negate states that the request sends the opposite of a boolean that a read holds. It states
// released behavior, so it needs a released kind, and it needs the request name of the field.
func TestNegateLineRules(t *testing.T) {
	t.Parallel()
	const head = "resource: ThingPolicies\nvalidators: {inferred: true}\ntypes:\n  ThingPolicy:\n    fields:\n      enabled: "
	for name, c := range map[string]struct {
		mode, line, want string
	}{
		"released kind with a request name": {"mode: existing\n", "{name: disabled, requestAs: disabled, negate: true}", ""},
		"new kind":                          {"mode: new\n", "{requestAs: disabled, negate: true}", "a new kind follows the contract"},
		"no request name":                   {"mode: existing\n", "{name: disabled, negate: true}", "name the request field with requestAs"},
		"with a reference":                  {"mode: existing\n", "{requestAs: disabled, negate: true, ref: {kind: Thing}}", "the line cannot set"},
		"with joinedBy":                     {"mode: existing\n", "{requestAs: disabled, negate: true, joinedBy: ','}", "negate: the line cannot set"},
		"with skip":                         {"mode: existing\n", "{negate: true, skip: true}", "skip"},
	} {
		_, err := overrides.Parse([]byte(c.mode + head + c.line + "\n"))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: want %q, got %v", name, c.want, err)
		}
	}
}
