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
	if err := Keep(in, "", current, "thing", byName); err != nil {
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
		if err := Keep(in, "", current, "thing", byName); err != nil {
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
	if err := Keep(in, "", current, "thing", byName); err != nil {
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
	if err := Keep(in, "", current, "thing", rule); err != nil {
		t.Fatal(err)
	}
	first, second := in.Group.Items[0], in.Group.Items[1]
	if first.ID == nil || *first.ID != "p" || second.ID != nil || first.Count != 9007199254740993 {
		t.Fatalf("got %+v and %+v", first, second)
	}
}

func TestKeepLeavesTheBodyWhenAListIsMissing(t *testing.T) {
	in := &body{Title: "t"}
	if err := Keep(in, "", stored{}, "thing", byName); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, &body{Title: "t"}) {
		t.Fatalf("body changed: %+v", in)
	}
	withItems := &body{Group: &group{Items: []item{{Name: "a"}}}}
	if err := Keep(withItems, "", stored{}, "thing", byName); err != nil {
		t.Fatal(err)
	}
	if withItems.Group.Items[0].ID != nil {
		t.Fatal("an id came from nowhere")
	}
}

func TestKeepWithoutAStoredAtReadsTheRoot(t *testing.T) {
	in := &body{Group: &group{Items: []item{{Name: "a"}}}}
	current := body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}}}}
	if err := Keep(in, "", current, "", byName); err != nil {
		t.Fatal(err)
	}
	if in.Group.Items[0].ID == nil || *in.Group.Items[0].ID != "1" {
		t.Fatalf("got %+v", in.Group.Items[0])
	}
	if err := Keep(in, "", current, "missing", byName); err == nil {
		t.Fatal("a stored path that is not there must be an error")
	}
}

// wrapped is a request that holds the resource in one property, as an API with a request wrapper
// does. The list paths of the rules are relative to the resource, as they are in the stored one.
type wrapped struct {
	Mask string `json:"mask,omitempty"`
	Item *body  `json:"item,omitempty"`
}

func TestKeepAndNeededReadTheResourceInsideTheRequestWrapper(t *testing.T) {
	in := &wrapped{Mask: "item", Item: &body{Title: "t", Group: &group{Items: []item{{Name: "a"}, {Name: "new"}}}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}}}}}
	needed, err := Needed(in, "item", byName)
	if err != nil || !needed {
		t.Fatalf("Needed = %v, %v; want true: the wrapped resource has items", needed, err)
	}
	if err := Keep(in, "item", current, "thing", byName); err != nil {
		t.Fatal(err)
	}
	items := in.Item.Group.Items
	if items[0].ID == nil || *items[0].ID != "1" || items[1].ID != nil {
		t.Fatalf("got %+v", items)
	}
	if in.Mask != "item" || in.Item.Title != "t" {
		t.Fatalf("the rest of the request changed: %+v", in)
	}
	// The same call again, and a request that holds no resource, change nothing more.
	if err := Keep(in, "item", current, "thing", byName); err != nil {
		t.Fatal(err)
	}
	empty := &wrapped{Mask: "item"}
	if needed, err := Needed(empty, "item", byName); err != nil || needed {
		t.Fatalf("Needed = %v, %v; want false for a request with no resource", needed, err)
	}
	if err := Keep(empty, "item", current, "thing", byName); err != nil || empty.Item != nil {
		t.Fatalf("Keep = %v, request %+v", err, empty)
	}
	// Without the wrapper path the rule finds no list in the outer request: the bug this guards.
	if needed, _ := Needed(in, "", byName); needed {
		t.Fatal("a path relative to the resource must not match the outer request")
	}
}

// renamed holds the list under another name than the stored resource does, as an Update body can.
type renamed struct {
	Replacements []item `json:"replacements,omitempty"`
}

func TestKeepReadsTheRequestListAtItsOwnPath(t *testing.T) {
	rule := []Rule{{List: "group.items", Request: "replacements", ID: "id", MatchBy: []string{"name"}}}
	current := stored{Thing: body{Group: &group{Items: []item{{ID: str("1"), Name: "a"}}}}}
	in := &renamed{Replacements: []item{{Name: "a"}, {Name: "new"}}}
	needed, err := Needed(in, "", rule)
	if err != nil || !needed {
		t.Fatalf("Needed = %v, %v; want true: the request has items at its own path", needed, err)
	}
	if err := Keep(in, "", current, "thing", rule); err != nil {
		t.Fatal(err)
	}
	if in.Replacements[0].ID == nil || *in.Replacements[0].ID != "1" || in.Replacements[1].ID != nil {
		t.Fatalf("got %+v", in.Replacements)
	}
	// A rule with the path of the resource alone finds no list in this request.
	plain := []Rule{{List: "group.items", ID: "id", MatchBy: []string{"name"}}}
	if needed, _ := Needed(&renamed{Replacements: []item{{Name: "a"}}}, "", plain); needed {
		t.Fatal("the resource path must not match a list that the request names differently")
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
			got, err := Needed(c.in, "", byName)
			if err != nil || got != c.want {
				t.Fatalf("Needed = %v, %v; want %v", got, err, c.want)
			}
		})
	}
}
