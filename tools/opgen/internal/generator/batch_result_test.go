package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A batch Create adopts the resource that an ALREADY_EXISTS-like status names, and a batch Update
// fails when its response does not list the resource. Both are lifecycle steps of the generated
// controller, so a regression here syncs a CR whose remote resource is not in the state it states.
func TestBatchAdoptAndUpdateResult(t *testing.T) {
	t.Parallel()
	root, input := syntheticRoot(t)
	if err := generateFromInput(input, root, root); err != nil {
		t.Fatal(err)
	}
	controller := readGenerated(t, root, controllerDir+"/memberthing_controller.go")
	for _, want := range []string{
		"status != memberthingsservice.CREATEMEMBERTHINGSTATUS_CREATE_MEMBER_THING_STATUS_ALREADY_EXISTS {",
		`log.Info("Remote MemberThing exists already: adopting it", "id", id)`,
		"for i := range resp.Members {",
		"if resp.Members[i].MemberId == id {",
		`the update response of MemberThing %s does not list it`,
	} {
		if !strings.Contains(controller, want) {
			t.Errorf("the controller lacks %q", want)
		}
	}
	// The message of a result is never copied into an error, also for an adopted status.
	if strings.Contains(controller, "created.Message") {
		t.Error("the controller must not copy the message of a result")
	}
}

func TestBatchAdoptAndUpdateResultAreChecked(t *testing.T) {
	t.Parallel()
	overrides := "tools/opgen/kinds/memberthing/behavior-overrides.yaml"
	for name, change := range map[string][3]string{
		"a created status cannot be adopted":         {"adoptStatuses: [CREATE_MEMBER_THING_STATUS_ALREADY_EXISTS]", "adoptStatuses: [CREATE_MEMBER_THING_STATUS_CREATED]", "RENDERER_SHAPE_UNSUPPORTED"},
		"an unknown status cannot be adopted":        {"adoptStatuses: [CREATE_MEMBER_THING_STATUS_ALREADY_EXISTS]", "adoptStatuses: [CREATE_MEMBER_THING_STATUS_NOPE]", "SDK_SYMBOL_MISSING"},
		"the update response must have the property": {"updateResultItems: members", "updateResultItems: nobody", "SDK_SYMBOL_MISSING"},
	} {
		t.Run(name, func(t *testing.T) {
			root, input := syntheticRoot(t)
			path := filepath.Join(root, overrides)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), change[0]) {
				t.Fatalf("the fixture lacks %q", change[0])
			}
			if err := os.WriteFile(path, []byte(strings.Replace(string(data), change[0], change[1], 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			err = generateFromInput(input, root, root)
			if err == nil || !strings.Contains(err.Error(), change[2]) {
				t.Fatalf("want %s, got: %v", change[2], err)
			}
		})
	}
}
