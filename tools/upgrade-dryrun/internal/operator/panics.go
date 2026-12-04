package operator

import (
	"bufio"
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
)

// operatorFrame is a function of the operator in a stack trace, such as
// "github.com/coralogix/coralogix-operator/v2/api/coralogix/v1beta1.expandLogsUniqueCount", a
// method, "...v1beta1.(*AlertReconciler).Reconcile", or a closure, "...Reconcile.func1". The name
// ends the line (the stack of the logger) or comes before the arguments (runtime.Stack).
var operatorFrame = regexp.MustCompile(`(?m)github\.com/coralogix/coralogix-operator(?:/v\d+)?/([\w./-]*\w(?:\.\(\*?\w+\))?(?:\.\w+)*)(?:\(|$)`)

// panicFrame is a runtime frame where a panic starts. The frames below the last of them are the
// code that panicked; the frames above it are the deferred functions that recover.
var panicFrame = regexp.MustCompile(`(?m)^(?:panic\(|runtime\.gopanic\b|runtime\.sigpanic\b)`)

// Panics reads an operator log and returns, for each object whose reconcile panicked, the first
// operator function of the stack, such as "panic in v1beta1.expandLogsUniqueCount". The key is
// PanicKey of the kind of the controller and the object: two kinds can have objects of one name.
// Only the code location is kept: never the panic value, which can hold data. A log line that is
// not JSON is skipped.
func Panics(logFile string) (map[string]string, error) {
	f, err := os.Open(logFile)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	out := map[string]string{}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for scanner.Scan() {
		var line struct {
			Msg        string `json:"msg"`
			Kind       string `json:"controllerKind"`
			Namespace  string `json:"namespace"`
			Name       string `json:"name"`
			Stacktrace string `json:"stacktrace"`
		}
		if json.Unmarshal(scanner.Bytes(), &line) != nil || line.Msg != "Observed a panic" || line.Name == "" {
			continue
		}
		key := PanicKey(line.Kind, line.Namespace, line.Name)
		if _, found := out[key]; found {
			continue
		}
		out[key] = "panic"
		if m := operatorFrame.FindStringSubmatch(panicSite(line.Stacktrace)); m != nil {
			out[key] = "panic in " + shortFunc(m[1])
		}
	}
	return out, scanner.Err()
}

// PanicKey is the key of Panics: "Alert/namespace/name".
func PanicKey(kind, namespace, name string) string {
	return kind + "/" + namespace + "/" + name
}

// panicSite returns the part of a stack trace below the frame where the panic started, or the
// whole trace when it has no such frame.
func panicSite(stack string) string {
	frames := panicFrame.FindAllStringIndex(stack, -1)
	if len(frames) == 0 {
		return stack
	}
	return stack[frames[len(frames)-1][0]:]
}

// shortFunc keeps the last package and the function: "api/coralogix/v1beta1.expand" -> "v1beta1.expand".
func shortFunc(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// deniedCall is the text of the API server when RBAC denies a call, such as
// `secrets is forbidden: User "operator-new" cannot list resource "secrets" in API group "" at
// the cluster scope`.
var deniedCall = regexp.MustCompile(`cannot (\w+) resource \\?"([^"\\]+)\\?" in API group \\?"([^"\\]*)\\?"`)

// Denials reads an operator log and returns each call that RBAC denied, once, as "list secrets"
// or "get alerts.coralogix.com". An operator that needs a rule that its ClusterRole lacks fails in
// a real cluster too.
func Denials(logFile string) ([]string, error) {
	data, err := os.ReadFile(logFile)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, m := range deniedCall.FindAllStringSubmatch(string(data), -1) {
		resource := m[2]
		if m[3] != "" {
			resource += "." + m[3]
		}
		call := m[1] + " " + resource
		if !seen[call] {
			seen[call] = true
			out = append(out, call)
		}
	}
	sort.Strings(out)
	return out, nil
}
