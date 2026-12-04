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

package itemids

import (
	"reflect"
	"testing"
)

type label struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type item struct {
	ID    *string `json:"id,omitempty"`
	Name  string  `json:"name"`
	Label *label  `json:"label,omitempty"`
	Count int64   `json:"count,omitempty"`
}

type group struct {
	Items []item `json:"items,omitempty"`
}

type body struct {
	Title string `json:"title"`
	Group *group `json:"group,omitempty"`
}

type stored struct {
	Thing body `json:"thing"`
}

func str(s string) *string { return &s }

var byName = []Rule{{List: "group.items", ID: "id", MatchBy: []string{"name"}}}

func TestKeepWritesTheStoredIDOfAnItemWithoutOne(t *testing.T) {
	in := &body{Title: "t", Group: &group{Items: []item{{Name: "a"}, {Name: "b"}, {Name: "new"}}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("id-a"), Name: "a"}, {ID: str("id-b"), Name: "b"}}}}}
	if err := Keep(in, current, "thing", byName); err != nil {
		t.Fatal(err)
	}
	want := []item{{ID: str("id-a"), Name: "a"}, {ID: str("id-b"), Name: "b"}, {Name: "new"}}
	if !reflect.DeepEqual(in.Group.Items, want) || in.Title != "t" {
		t.Fatalf("got %+v, want %+v", in, want)
	}
}

func TestKeepIsSafeToRepeat(t *testing.T) {
	in := &body{Group: &group{Items: []item{{Name: "a"}, {Name: "a"}}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}, {ID: str("2"), Name: "a"}}}}}
	for range 3 {
		if err := Keep(in, current, "thing", byName); err != nil {
			t.Fatal(err)
		}
	}
	if *in.Group.Items[0].ID != "1" || *in.Group.Items[1].ID != "2" {
		t.Fatalf("ids %v %v, want 1 and 2 in order", *in.Group.Items[0].ID, *in.Group.Items[1].ID)
	}
}

func TestKeepKeepsAnIDThatTheItemNamesAndDoesNotGiveItAway(t *testing.T) {
	in := &body{Group: &group{Items: []item{{Name: "a"}, {ID: str("1"), Name: "a"}}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}, {ID: str("2"), Name: "a"}}}}}
	if err := Keep(in, current, "thing", byName); err != nil {
		t.Fatal(err)
	}
	if *in.Group.Items[0].ID != "2" || *in.Group.Items[1].ID != "1" {
		t.Fatalf("ids %v %v, want 2 and 1", *in.Group.Items[0].ID, *in.Group.Items[1].ID)
	}
}

func TestKeepMatchesByNestedValuesAndKeepsNumbersExact(t *testing.T) {
	rule := []Rule{{List: "group.items", ID: "id", MatchBy: []string{"label.key", "label.value"}}}
	in := &body{Group: &group{Items: []item{
		{Name: "x", Label: &label{Key: "env", Value: "prod"}, Count: 9007199254740993},
		{Name: "y", Label: &label{Key: "env", Value: "dev"}},
	}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("p"), Label: &label{Key: "env", Value: "prod"}}}}}}
	if err := Keep(in, current, "thing", rule); err != nil {
		t.Fatal(err)
	}
	first, second := in.Group.Items[0], in.Group.Items[1]
	if first.ID == nil || *first.ID != "p" || second.ID != nil || first.Count != 9007199254740993 {
		t.Fatalf("got %+v and %+v", first, second)
	}
}

func TestKeepLeavesTheBodyWhenAListIsMissing(t *testing.T) {
	in := &body{Title: "t"}
	if err := Keep(in, stored{}, "thing", byName); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, &body{Title: "t"}) {
		t.Fatalf("body changed: %+v", in)
	}
	withItems := &body{Group: &group{Items: []item{{Name: "a"}}}}
	if err := Keep(withItems, stored{}, "thing", byName); err != nil {
		t.Fatal(err)
	}
	if withItems.Group.Items[0].ID != nil {
		t.Fatal("an id came from nowhere")
	}
}

func TestKeepWithoutAStoredAtReadsTheRoot(t *testing.T) {
	in := &body{Group: &group{Items: []item{{Name: "a"}}}}
	current := body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}}}}
	if err := Keep(in, current, "", byName); err != nil {
		t.Fatal(err)
	}
	if in.Group.Items[0].ID == nil || *in.Group.Items[0].ID != "1" {
		t.Fatalf("got %+v", in.Group.Items[0])
	}
	if err := Keep(in, current, "missing", byName); err == nil {
		t.Fatal("a stored path that is not there must be an error")
	}
}

func TestNeededIsTrueOnlyForABodyWithAnItem(t *testing.T) {
	for name, c := range map[string]struct {
		in   *body
		want bool
	}{
		"no group":    {&body{}, false},
		"no items":    {&body{Group: &group{}}, false},
		"an item":     {&body{Group: &group{Items: []item{{Name: "a"}}}}, true},
		"empty title": {&body{Title: ""}, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Needed(c.in, byName)
			if err != nil || got != c.want {
				t.Fatalf("Needed = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
