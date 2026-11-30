// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package bulkcollection

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/require"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/coralogix/coralogix-operator/v2/internal/config"
)

// testSet is a custom resource of the shape that the engine reconciles: keys in the spec and one
// status entry per key. Its status entry has a field that the engine does not know.
type testSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              testSetSpec   `json:"spec"`
	Status            testSetStatus `json:"status,omitempty"`
}

type testSetSpec struct {
	Keys []string `json:"keys"`
}

type testSetStatus struct {
	Items           []testSetItem      `json:"items,omitempty"`
	Conditions      []metav1.Condition `json:"conditions,omitempty"`
	PrintableStatus string             `json:"printableStatus,omitempty"`
}

type testSetItem struct {
	Key     string  `json:"key"`
	ID      *string `json:"id,omitempty"`
	State   string  `json:"state,omitempty"`
	Message string  `json:"message,omitempty"`
	Legacy  bool    `json:"legacy,omitempty"`
}

type testSetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []testSet `json:"items"`
}

func (in *testSet) DeepCopyObject() runtime.Object {
	out := *in
	in.DeepCopyInto(&out.ObjectMeta)
	out.Spec.Keys = append([]string(nil), in.Spec.Keys...)
	out.Status.Items = nil
	for _, item := range in.Status.Items {
		if item.ID != nil {
			id := *item.ID
			item.ID = &id
		}
		out.Status.Items = append(out.Status.Items, item)
	}
	out.Status.Conditions = nil
	for _, c := range in.Status.Conditions {
		out.Status.Conditions = append(out.Status.Conditions, *c.DeepCopy())
	}
	return &out
}

func (in *testSetList) DeepCopyObject() runtime.Object {
	out := *in
	out.Items = nil
	for i := range in.Items {
		out.Items = append(out.Items, *in.Items[i].DeepCopyObject().(*testSet))
	}
	return &out
}

func (in *testSet) GetConditions() []metav1.Condition  { return in.Status.Conditions }
func (in *testSet) SetConditions(c []metav1.Condition) { in.Status.Conditions = c }
func (in *testSet) GetPrintableStatus() string         { return in.Status.PrintableStatus }
func (in *testSet) SetPrintableStatus(s string)        { in.Status.PrintableStatus = s }

var testGVK = schema.GroupVersionKind{Group: "test.coralogix.com", Version: "v1", Kind: "TestSet"}

func testScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	scheme.AddKnownTypeWithName(testGVK, &testSet{})
	scheme.AddKnownTypeWithName(testGVK.GroupVersion().WithKind("TestSetList"), &testSetList{})
	return scheme
}

// fakeBackend answers each bulk call with the function that a test sets.
type fakeBackend struct {
	buildCreate func(key string) (string, error)
	sendCreate  func([]string) (*CreateAnswer, *http.Response, error)
	sendReplace func([]string) (*ReplaceAnswer, *http.Response, error)
	sendDelete  func([]string) (*DeleteAnswer, *http.Response, error)
	deleteOne   func(string) (*http.Response, error)
}

func (f fakeBackend) BuildCreate(_ context.Context, _ *testSet, key string) (string, error) {
	if f.buildCreate != nil {
		return f.buildCreate(key)
	}
	return key, nil
}

func (f fakeBackend) BuildReplace(_ context.Context, _ *testSet, key, id string) (string, error) {
	if key == "unconvertible" {
		return "", errors.New("cannot convert")
	}
	return id, nil
}

func (f fakeBackend) SendCreate(_ context.Context, items []string) (*CreateAnswer, *http.Response, error) {
	return f.sendCreate(items)
}

func (f fakeBackend) SendReplace(_ context.Context, items []string) (*ReplaceAnswer, *http.Response, error) {
	return f.sendReplace(items)
}

func (f fakeBackend) SendDelete(_ context.Context, ids []string) (*DeleteAnswer, *http.Response, error) {
	return f.sendDelete(ids)
}

func (f fakeBackend) DeleteOne(_ context.Context, id string) (*http.Response, error) {
	if f.deleteOne == nil {
		return nil, ErrNoSingleDelete
	}
	return f.deleteOne(id)
}

func newTestReconciler(b fakeBackend) *Reconciler[*testSet, string, string] {
	return New(Config[*testSet, string, string]{
		Kind:      "TestSet",
		GVK:       testGVK,
		Noun:      "thing",
		Finalizer: "testset.coralogix.com/finalizer",
		MinItems:  1,
		MaxItems:  3,
		New:       func() *testSet { return &testSet{} },
		Keys:      func(cr *testSet) []string { return cr.Spec.Keys },
		Statuses: func(cr *testSet) []Item {
			var items []Item
			for _, s := range cr.Status.Items {
				item := Item{Key: s.Key, State: State(s.State), Message: s.Message, Carry: s}
				if s.ID != nil {
					item.ID = *s.ID
				}
				items = append(items, item)
			}
			return items
		},
		SetStatuses: func(cr *testSet, items []Item) {
			cr.Status.Items = nil
			for _, item := range items {
				s := testSetItem{}
				if carried, ok := item.Carry.(testSetItem); ok {
					s = carried
				}
				s.Key, s.State, s.Message, s.ID = item.Key, string(item.State), item.Message, nil
				if item.ID != "" {
					id := item.ID
					s.ID = &id
				}
				cr.Status.Items = append(cr.Status.Items, s)
			}
		},
		Backend: b,
	})
}

func idItems(pairs ...string) map[string]Item {
	statuses := map[string]Item{}
	for i := 0; i < len(pairs); i += 2 {
		statuses[pairs[i]] = Item{Key: pairs[i], ID: pairs[i+1]}
	}
	return statuses
}

func TestCreateAnswerMapsFailuresByRequestIndex(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	statuses := map[string]Item{"a": {Key: "a"}, "b": {Key: "b"}, "c": {Key: "c"}}
	created := map[string]struct{}{}
	errs := r.applyCreateAnswer([]string{"a", "b", "c"}, &CreateAnswer{
		Created: []string{"id-a", "id-c"},
		Failed:  []CreateFailure{{Index: 1, Reason: "refused"}},
	}, statuses, created)

	require.Len(t, errs, 1)
	require.EqualError(t, errs[0], `create thing "b": refused`)
	require.Equal(t, Item{Key: "a", ID: "id-a", State: StateSynced}, statuses["a"])
	require.Equal(t, Item{Key: "c", ID: "id-c", State: StateSynced}, statuses["c"])
	require.Equal(t, StateFailed, statuses["b"].State)
	require.Equal(t, "thing reconciliation failed", statuses["b"].Message)
	require.Equal(t, map[string]struct{}{"a": {}, "c": {}}, created)
}

func TestCreateAnswerReportsEveryShapeError(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	for name, tc := range map[string]struct {
		answer *CreateAnswer
		want   string
	}{
		"empty answer":       {nil, "bulk create response is empty"},
		"invalid index":      {&CreateAnswer{Created: []string{"x"}, Failed: []CreateFailure{{Index: 5}}}, "invalid failed index 5"},
		"negative index":     {&CreateAnswer{Created: []string{"x"}, Failed: []CreateFailure{{Index: -1}}}, "invalid failed index -1"},
		"repeated index":     {&CreateAnswer{Failed: []CreateFailure{{Index: 0}, {Index: 0}}}, "failed index 0 more than once"},
		"omitted result":     {&CreateAnswer{}, `omitted result for thing "a"`},
		"missing id":         {&CreateAnswer{Created: []string{""}}, `no ID for thing "a"`},
		"unexpected success": {&CreateAnswer{Created: []string{"x", "y"}}, "1 unexpected successful results"},
	} {
		t.Run(name, func(t *testing.T) {
			statuses := map[string]Item{"a": {Key: "a"}}
			errs := r.applyCreateAnswer([]string{"a"}, tc.answer, statuses, map[string]struct{}{})
			require.NotEmpty(t, errs)
			require.Contains(t, errors.Join(errs...).Error(), tc.want)
		})
	}
}

func TestReplaceAnswerHandlesEveryResultType(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	statuses := map[string]Item{}
	requestIDs := map[string]string{}
	for key, id := range map[string]string{"ok": "1", "skip": "2", "fail": "3", "gone": "4", "omit": "5"} {
		statuses[key] = Item{Key: key, ID: id, State: StateFailed, Message: "old", Carry: key}
		requestIDs[id] = key
	}
	errs := r.applyReplaceAnswer(requestIDs, &ReplaceAnswer{
		Replaced: []string{"1"},
		Skipped:  []string{"2"},
		Failed:   []ReplaceFailure{{ID: "3"}},
		NotFound: []string{"4"},
	}, statuses)

	require.Len(t, errs, 3)
	require.Equal(t, StateSynced, statuses["ok"].State)
	require.Empty(t, statuses["ok"].Message)
	require.Equal(t, "ok", statuses["ok"].Carry, "a synced entry keeps its carried fields")
	require.Equal(t, StateSynced, statuses["skip"].State)
	require.Equal(t, StateFailed, statuses["fail"].State)
	require.Contains(t, errors.Join(errs...).Error(), "no reason returned")
	// A key that the API does not know starts again: no id, no carried field.
	require.Equal(t, Item{Key: "gone", State: StatePending, Message: "thing reconciliation failed"}, statuses["gone"])
	require.Equal(t, StateFailed, statuses["omit"].State)
	require.Contains(t, errors.Join(errs...).Error(), `omitted thing "omit" with ID "5"`)
}

func TestReplaceAnswerReportsUnknownRepeatedAndEmptyIDs(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	statuses := idItems("a", "1")
	errs := r.applyReplaceAnswer(map[string]string{"1": "a"}, &ReplaceAnswer{
		Replaced: []string{"1", "1", "", "9"},
		Skipped:  []string{"8"},
		Failed:   []ReplaceFailure{{ID: ""}, {ID: "7", Reason: "x"}},
		NotFound: []string{"6"},
	}, statuses)

	text := errors.Join(errs...).Error()
	for _, want := range []string{
		`ID "1" more than once`,
		"successful result without an ID",
		`successful result returned unknown ID "9"`,
		`skipped result returned unknown ID "8"`,
		"failure without an ID",
		`failure result returned unknown ID "7"`,
		`not-found result returned unknown ID "6"`,
	} {
		require.Contains(t, text, want)
	}
	require.Equal(t, StateSynced, statuses["a"].State)

	errs = r.applyReplaceAnswer(map[string]string{"1": "a"}, nil, idItems("a", "1"))
	require.EqualError(t, errors.Join(errs...), "bulk replace response is empty")
}

func TestDeleteFallsBackToOneByOneAndKeepsPartialProgress(t *testing.T) {
	statuses := idItems("alpha", "one", "bravo", "two", "charlie", "three")
	calls := map[string]int{}
	r := newTestReconciler(fakeBackend{
		sendDelete: func([]string) (*DeleteAnswer, *http.Response, error) {
			return nil, &http.Response{StatusCode: http.StatusBadRequest}, errors.New("bad request")
		},
		deleteOne: func(id string) (*http.Response, error) {
			calls[id]++
			switch id {
			case "one":
				return &http.Response{StatusCode: http.StatusOK}, nil
			case "two":
				return &http.Response{StatusCode: http.StatusNotFound}, errors.New("not found")
			}
			return &http.Response{StatusCode: http.StatusInternalServerError}, errors.New("server error")
		},
	})

	errs := r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha", "bravo", "charlie"})

	require.Len(t, errs, 1)
	require.NotContains(t, statuses, "alpha")
	require.NotContains(t, statuses, "bravo")
	require.Equal(t, StateDeleting, statuses["charlie"].State)
	require.Equal(t, "thing reconciliation failed", statuses["charlie"].Message)
	require.Equal(t, map[string]int{"one": 1, "two": 1, "three": 1}, calls)
}

func TestDeleteDoesNotFallBackForOtherErrors(t *testing.T) {
	for name, code := range map[string]int{"transport": 0, "unauthorized": 401, "forbidden": 403, "rate limited": 429, "server error": 500} {
		t.Run(name, func(t *testing.T) {
			statuses := idItems("alpha", "one")
			fallbacks := 0
			r := newTestReconciler(fakeBackend{
				sendDelete: func([]string) (*DeleteAnswer, *http.Response, error) {
					if code == 0 {
						return nil, nil, errors.New("transport error")
					}
					return nil, &http.Response{StatusCode: code}, errors.New("request failed")
				},
				deleteOne: func(string) (*http.Response, error) { fallbacks++; return nil, nil },
			})

			errs := r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha"})

			require.Len(t, errs, 1)
			require.Zero(t, fallbacks)
			require.Equal(t, StateDeleting, statuses["alpha"].State)
			require.NotEmpty(t, statuses["alpha"].Message)
		})
	}
}

// The API answers a bulk Delete with the ids that it deleted and the ones that it did not find,
// and it leaves out an id that it does not know. Such a key must not keep the finalizer forever:
// the engine asks for that one object, and a 404 confirms that it is gone.
func TestDeleteChecksAnIdThatTheAnswerLeavesOut(t *testing.T) {
	statuses := idItems("alpha", "one", "bravo", "two", "charlie", "three", "delta", "four")
	var asked []string
	r := newTestReconciler(fakeBackend{
		sendDelete: func(ids []string) (*DeleteAnswer, *http.Response, error) {
			require.Equal(t, []string{"one", "two", "three", "four"}, ids)
			return &DeleteAnswer{Deleted: []string{"one"}, NotFound: []string{"two"}}, nil, nil
		},
		deleteOne: func(id string) (*http.Response, error) {
			asked = append(asked, id)
			if id == "three" {
				return &http.Response{StatusCode: http.StatusNotFound}, errors.New("not found")
			}
			return &http.Response{StatusCode: http.StatusInternalServerError}, errors.New("server error")
		},
	})

	errs := r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha", "bravo", "charlie", "delta"})

	require.Equal(t, []string{"three", "four"}, asked)
	require.Len(t, errs, 1)
	require.Empty(t, keysOf(statuses, "alpha", "bravo", "charlie"), "confirmed keys leave the status")
	require.Equal(t, StateDeleting, statuses["delta"].State)
}

func TestDeleteReportsAnOmittedIdWhenTheAPIHasNoSingleDelete(t *testing.T) {
	statuses := idItems("alpha", "one")
	r := newTestReconciler(fakeBackend{
		sendDelete: func([]string) (*DeleteAnswer, *http.Response, error) { return &DeleteAnswer{}, nil, nil },
	})
	errs := r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha"})
	require.Len(t, errs, 1)
	require.Contains(t, errs[0].Error(), `bulk delete response omitted thing "alpha" with ID "one"`)
	require.Contains(t, statuses, "alpha")
}

func TestDeleteReportsAnUnknownIdAndAnEmptyAnswer(t *testing.T) {
	statuses := idItems("alpha", "one")
	r := newTestReconciler(fakeBackend{
		sendDelete: func([]string) (*DeleteAnswer, *http.Response, error) {
			return &DeleteAnswer{Deleted: []string{"one", "other"}}, nil, nil
		},
	})
	errs := r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha"})
	require.Len(t, errs, 1)
	require.Contains(t, errs[0].Error(), `unknown ID "other"`)
	require.Empty(t, statuses)

	statuses = idItems("alpha", "one")
	r = newTestReconciler(fakeBackend{
		sendDelete: func([]string) (*DeleteAnswer, *http.Response, error) { return nil, nil, nil },
	})
	errs = r.deleteItems(context.Background(), logr.Discard(), statuses, []string{"alpha"})
	require.EqualError(t, errors.Join(errs...), "bulk delete remote things: response is empty")
}

func TestCreateContinuesAfterLocalConversionFailure(t *testing.T) {
	var sent []string
	r := newTestReconciler(fakeBackend{
		buildCreate: func(key string) (string, error) {
			if key == "bad" {
				return "", errors.New("cannot convert")
			}
			return key, nil
		},
		sendCreate: func(items []string) (*CreateAnswer, *http.Response, error) {
			sent = items
			return &CreateAnswer{Created: []string{"id-good"}}, nil, nil
		},
	})
	statuses := map[string]Item{"bad": {Key: "bad"}, "good": {Key: "good"}}

	created, itemErrs, requestErr := r.createItems(context.Background(), logr.Discard(), &testSet{}, []string{"good", "bad"}, statuses)

	require.NoError(t, requestErr)
	require.Equal(t, []string{"good"}, sent)
	require.Len(t, itemErrs, 1)
	require.Contains(t, itemErrs[0].Error(), `convert thing "bad" for create`)
	require.Equal(t, StateFailed, statuses["bad"].State)
	require.Equal(t, map[string]struct{}{"good": {}}, created)
}

func TestCreateAndReplaceSendOneRequestForEveryKey(t *testing.T) {
	keys := make([]string, 100)
	statuses := map[string]Item{}
	for i := range keys {
		keys[i] = string(rune('a'+i/26)) + string(rune('a'+i%26))
		statuses[keys[i]] = Item{Key: keys[i]}
	}
	requests := 0
	r := newTestReconciler(fakeBackend{
		sendCreate: func(items []string) (*CreateAnswer, *http.Response, error) {
			requests++
			require.Len(t, items, 100)
			answer := &CreateAnswer{}
			for _, key := range items {
				answer.Created = append(answer.Created, "id-"+key)
			}
			return answer, nil, nil
		},
		sendReplace: func(items []string) (*ReplaceAnswer, *http.Response, error) {
			requests++
			require.Len(t, items, 100)
			return &ReplaceAnswer{Replaced: items}, nil, nil
		},
	})
	created, errs, err := r.createItems(context.Background(), logr.Discard(), &testSet{}, keys, statuses)
	require.NoError(t, err)
	require.Empty(t, errs)
	require.Len(t, created, 100)

	// Every key now has an id and none is replaced in the reconcile that created it; the next
	// reconcile replaces all of them in one request.
	replaceErrs, err := r.replaceItems(context.Background(), logr.Discard(), &testSet{}, keys, statuses, created)
	require.NoError(t, err)
	require.Empty(t, replaceErrs)
	require.Equal(t, 1, requests)
	replaceErrs, err = r.replaceItems(context.Background(), logr.Discard(), &testSet{}, keys, statuses, map[string]struct{}{})
	require.NoError(t, err)
	require.Empty(t, replaceErrs)
	require.Equal(t, 2, requests)
}

func TestReplaceContinuesAfterLocalConversionFailure(t *testing.T) {
	var sent []string
	r := newTestReconciler(fakeBackend{
		sendReplace: func(items []string) (*ReplaceAnswer, *http.Response, error) {
			sent = items
			return &ReplaceAnswer{Replaced: items}, nil, nil
		},
	})
	statuses := idItems("good", "1", "unconvertible", "2")
	errs, err := r.replaceItems(context.Background(), logr.Discard(), &testSet{}, []string{"good", "unconvertible"}, statuses, map[string]struct{}{})
	require.NoError(t, err)
	require.Equal(t, []string{"1"}, sent)
	require.Len(t, errs, 1)
	require.Contains(t, errs[0].Error(), `convert thing "unconvertible" for replace`)
	require.Equal(t, StateFailed, statuses["unconvertible"].State)
}

func TestValidateKeys(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	require.NoError(t, r.validateKeys([]string{"a", "b"}))
	require.ErrorContains(t, r.validateKeys(nil), "TestSet must contain between 1 and 3 things, got 0")
	require.ErrorContains(t, r.validateKeys([]string{"a", "b", "c", "d"}), "got 4")
	err := r.validateKeys([]string{"a", "a", "Bad_Key"})
	require.ErrorContains(t, err, `duplicate thing key "a"`)
	require.ErrorContains(t, err, `invalid thing key "Bad_Key"`)
}

func TestStatusSnapshotDoesNotChangeWithLiveStatus(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	cr := &testSet{Status: testSetStatus{Conditions: []metav1.Condition{{Type: "RemoteSynced", ObservedGeneration: 1}}}}
	original := r.snapshot(cr)
	cr.Status.Conditions[0].ObservedGeneration = 2
	require.Equal(t, int64(1), original.Status.Conditions[0].ObservedGeneration)
}

// The status keeps a field that the engine does not know while the entry of a key is updated.
func TestStatusKeepsAnUnknownFieldOfAnEntry(t *testing.T) {
	r := newTestReconciler(fakeBackend{})
	id := "1"
	cr := &testSet{Status: testSetStatus{Items: []testSetItem{{Key: "a", ID: &id, State: "Failed", Message: "old", Legacy: true}}}}
	statuses, err := statusMap(r.cfg.Statuses(cr))
	require.NoError(t, err)
	r.applyReplaceAnswer(map[string]string{"1": "a"}, &ReplaceAnswer{Replaced: []string{"1"}}, statuses)
	r.cfg.SetStatuses(cr, sortedStatuses(statuses))
	require.Equal(t, []testSetItem{{Key: "a", ID: &id, State: "Synced", Legacy: true}}, cr.Status.Items)
}

func TestStatusMapRejectsADuplicateKey(t *testing.T) {
	_, err := statusMap([]Item{{Key: "a"}, {Key: "a"}})
	require.ErrorContains(t, err, `duplicate status key "a"`)
}

func TestPersistCreatedStatusRecoversFromStatusConflict(t *testing.T) {
	existing := "existing-id"
	cr := &testSet{
		ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default"},
		Status:     testSetStatus{Items: []testSetItem{{Key: "existing", ID: &existing}}},
	}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr.DeepCopyObject().(*testSet)).Build()
	useClient(t, &statusErrorClient{Client: base, errs: []error{k8serrors.NewConflict(schema.GroupResource{}, "set", nil)}})

	r := newTestReconciler(fakeBackend{})
	statuses := map[string]Item{"created": {Key: "created", ID: "created-id", State: StateSynced}}
	recovered, err := r.persistCreatedStatus(context.Background(), cr, statuses, map[string]struct{}{"created": {}})

	require.NoError(t, err)
	require.True(t, recovered)
	stored := &testSet{}
	require.NoError(t, base.Get(context.Background(), client.ObjectKeyFromObject(cr), stored))
	require.Len(t, stored.Status.Items, 2)
	require.Equal(t, "created", stored.Status.Items[0].Key)
	require.Equal(t, "created-id", *stored.Status.Items[0].ID)
	require.Equal(t, "existing", stored.Status.Items[1].Key)
}

func TestPersistCreatedStatusRecoversFromStatusUpdateError(t *testing.T) {
	cr := &testSet{ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default"}}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr.DeepCopyObject().(*testSet)).Build()
	useClient(t, &statusErrorClient{Client: base, errs: []error{errors.New("timeout")}})

	r := newTestReconciler(fakeBackend{})
	statuses := map[string]Item{"created": {Key: "created", ID: "created-id", State: StateSynced}}
	recovered, err := r.persistCreatedStatus(context.Background(), cr, statuses, map[string]struct{}{"created": {}})

	require.NoError(t, err)
	require.True(t, recovered)
	stored := &testSet{}
	require.NoError(t, base.Get(context.Background(), client.ObjectKeyFromObject(cr), stored))
	require.Len(t, stored.Status.Items, 1)
	require.Equal(t, "created-id", *stored.Status.Items[0].ID)
}

func TestPersistCreatedStatusRetriesRecoveryConflictsAndReportsAFailure(t *testing.T) {
	cr := &testSet{ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default"}}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr.DeepCopyObject().(*testSet)).Build()
	conflict := k8serrors.NewConflict(schema.GroupResource{}, "set", nil)
	useClient(t, &statusErrorClient{Client: base, errs: []error{conflict, conflict, conflict}})

	r := newTestReconciler(fakeBackend{})
	statuses := map[string]Item{"created": {Key: "created", ID: "created-id", State: StateSynced}}
	recovered, err := r.persistCreatedStatus(context.Background(), cr, statuses, map[string]struct{}{"created": {}})
	require.NoError(t, err, "the retry outlasts two more conflicts")
	require.True(t, recovered)

	useClient(t, &statusErrorClient{Client: base, errs: []error{errors.New("down"), errors.New("down"), errors.New("down")}})
	recovered, err = r.persistCreatedStatus(context.Background(), cr, statuses, map[string]struct{}{"created": {}})
	require.Error(t, err)
	require.True(t, recovered)
}

func TestReconcileDeletionTreatsAMissingObjectAsComplete(t *testing.T) {
	now := metav1.Now()
	cr := &testSet{
		ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default", Finalizers: []string{"testset.coralogix.com/finalizer"}, DeletionTimestamp: &now},
	}
	id := "remote-id"
	cr.Status.Items = []testSetItem{{Key: "alpha", ID: &id, State: "Synced"}}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr.DeepCopyObject().(*testSet)).Build()
	useClient(t, notFoundUpdateClient{Client: base})
	stored := &testSet{}
	require.NoError(t, base.Get(context.Background(), client.ObjectKeyFromObject(cr), stored))

	r := newTestReconciler(fakeBackend{
		sendDelete: func(ids []string) (*DeleteAnswer, *http.Response, error) {
			require.Equal(t, []string{id}, ids)
			return &DeleteAnswer{Deleted: ids}, nil, nil
		},
	})
	result, err := r.reconcileDeletion(context.Background(), logr.Discard(), stored, r.snapshot(stored))

	require.NoError(t, err)
	require.Zero(t, result)
}

func keysOf(statuses map[string]Item, keys ...string) []string {
	var found []string
	for _, key := range keys {
		if _, ok := statuses[key]; ok {
			found = append(found, key)
		}
	}
	return found
}

func useClient(t *testing.T, c client.Client) {
	t.Helper()
	original := config.GetClient()
	t.Cleanup(func() { config.InitClient(original) })
	config.InitClient(c)
}

// statusErrorClient fails the next status updates with errs, in order.
type statusErrorClient struct {
	client.Client
	errs []error
}

func (c *statusErrorClient) Status() client.SubResourceWriter {
	return statusErrorWriter{SubResourceWriter: c.Client.Status(), parent: c}
}

type statusErrorWriter struct {
	client.SubResourceWriter
	parent *statusErrorClient
}

func (w statusErrorWriter) Update(ctx context.Context, obj client.Object, opts ...client.SubResourceUpdateOption) error {
	if len(w.parent.errs) > 0 {
		err := w.parent.errs[0]
		w.parent.errs = w.parent.errs[1:]
		return err
	}
	return w.SubResourceWriter.Update(ctx, obj, opts...)
}

// notFoundUpdateClient answers every Update with a NotFound: the object is gone.
type notFoundUpdateClient struct {
	client.Client
}

func (c notFoundUpdateClient) Update(context.Context, client.Object, ...client.UpdateOption) error {
	return k8serrors.NewNotFound(schema.GroupResource{}, "set")
}

// reconcileOnce runs Reconcile on the stored CR.
func reconcileOnce(t *testing.T, r *Reconciler[*testSet, string, string]) (ctrl.Result, error) {
	t.Helper()
	return r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "default", Name: "set"}})
}

func TestReconcileLifecycle(t *testing.T) {
	cr := &testSet{
		ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default", Generation: 1},
		Spec:       testSetSpec{Keys: []string{"alpha", "bravo"}},
	}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr).Build()
	useClient(t, base)

	var creates, replaces, deletes [][]string
	backend := fakeBackend{
		sendCreate: func(items []string) (*CreateAnswer, *http.Response, error) {
			creates = append(creates, items)
			answer := &CreateAnswer{}
			for _, key := range items {
				answer.Created = append(answer.Created, "id-"+key)
			}
			return answer, nil, nil
		},
		sendReplace: func(items []string) (*ReplaceAnswer, *http.Response, error) {
			replaces = append(replaces, items)
			return &ReplaceAnswer{Replaced: items}, nil, nil
		},
		sendDelete: func(ids []string) (*DeleteAnswer, *http.Response, error) {
			deletes = append(deletes, ids)
			return &DeleteAnswer{Deleted: ids}, nil, nil
		},
	}
	r := newTestReconciler(backend)
	get := func() *testSet {
		stored := &testSet{}
		require.NoError(t, base.Get(context.Background(), client.ObjectKeyFromObject(cr), stored))
		return stored
	}

	// 1. The first reconcile only adds the finalizer.
	result, err := reconcileOnce(t, r)
	require.NoError(t, err)
	require.NotZero(t, result, "the first reconcile asks for another one")
	require.Contains(t, get().Finalizers, "testset.coralogix.com/finalizer")
	require.Empty(t, creates)

	// 2. The second creates both keys in one request and leaves them synced.
	result, err = reconcileOnce(t, r)
	require.NoError(t, err)
	require.Zero(t, result, "the interval of the test is zero")
	require.Equal(t, [][]string{{"alpha", "bravo"}}, creates)
	require.Empty(t, replaces)
	stored := get()
	require.Equal(t, "RemoteSynced", stored.Status.PrintableStatus)
	require.Equal(t, "id-alpha", *stored.Status.Items[0].ID)
	require.Equal(t, "Synced", stored.Status.Items[1].State)

	// 3. The next resync replaces both; nothing is created.
	_, err = reconcileOnce(t, r)
	require.NoError(t, err)
	require.Len(t, creates, 1)
	require.Equal(t, [][]string{{"id-alpha", "id-bravo"}}, replaces)

	// 4. A key that leaves the spec is deleted, and a new key is created in the same reconcile.
	stored = get()
	stored.Spec.Keys = []string{"bravo", "charlie"}
	require.NoError(t, base.Update(context.Background(), stored))
	_, err = reconcileOnce(t, r)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"id-alpha"}}, deletes)
	require.Equal(t, [][]string{{"alpha", "bravo"}, {"charlie"}}, creates)
	stored = get()
	require.Len(t, stored.Status.Items, 2)
	require.Equal(t, "bravo", stored.Status.Items[0].Key)
	require.Equal(t, "charlie", stored.Status.Items[1].Key)

	// 5. A refused key makes the reconcile fail and the entry Failed; the others stay synced.
	stored = get()
	stored.Spec.Keys = []string{"bravo", "charlie", "delta"}
	require.NoError(t, base.Update(context.Background(), stored))
	backend.sendCreate = func(items []string) (*CreateAnswer, *http.Response, error) {
		return &CreateAnswer{Failed: []CreateFailure{{Index: 0, Reason: "secret detail"}}}, nil, nil
	}
	r = newTestReconciler(backend)
	_, err = reconcileOnce(t, r)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "secret detail", "the raw reason stays out of the error")
	stored = get()
	require.Equal(t, "RemoteUnsynced", stored.Status.PrintableStatus)
	require.Equal(t, "Failed", stored.Status.Items[2].State)
	require.Equal(t, "Synced", stored.Status.Items[0].State)

	// 6. Deletion deletes every remote object and then removes the finalizer.
	deletes = nil
	require.NoError(t, base.Delete(context.Background(), get()))
	_, err = reconcileOnce(t, r)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"id-bravo", "id-charlie"}}, deletes)
	err = base.Get(context.Background(), client.ObjectKeyFromObject(cr), &testSet{})
	require.True(t, k8serrors.IsNotFound(err), "the finalizer is gone, so is the object")
}

func TestReconcileRejectsInvalidKeys(t *testing.T) {
	cr := &testSet{
		ObjectMeta: metav1.ObjectMeta{Name: "set", Namespace: "default", Finalizers: []string{"testset.coralogix.com/finalizer"}},
		Spec:       testSetSpec{Keys: []string{"a", "a"}},
	}
	base := fake.NewClientBuilder().WithScheme(testScheme(t)).WithStatusSubresource(&testSet{}).WithObjects(cr).Build()
	useClient(t, base)
	_, err := reconcileOnce(t, newTestReconciler(fakeBackend{}))
	require.Error(t, err)
	stored := &testSet{}
	require.NoError(t, base.Get(context.Background(), client.ObjectKeyFromObject(cr), stored))
	require.Equal(t, "RemoteUnsynced", stored.Status.PrintableStatus)
}

func TestStrAndIntReadValuesAndPointers(t *testing.T) {
	s, i32, i64 := "x", int32(3), int64(4)
	var nilString *string
	var nilInt *int32
	require.Equal(t, "x", Str("x"))
	require.Equal(t, "x", Str(&s))
	require.Empty(t, Str(nilString))
	require.Equal(t, 3, Int(i32))
	require.Equal(t, 3, Int(&i32))
	require.Equal(t, 4, Int(&i64))
	require.Equal(t, 7, Int(7))
	require.Zero(t, Int(nilInt))
}
