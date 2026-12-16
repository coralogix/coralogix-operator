package generator

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// Issue codes of the distinct key of e2e.yaml.
const (
	// codeE2EDistinctUnused: a path names no enum field below a list.
	codeE2EDistinctUnused = "E2E_DISTINCT_UNUSED"
	// codeE2EDistinctInvalid: a path names a field that the key cannot handle, or that another key of e2e.yaml fixes.
	codeE2EDistinctInvalid = "E2E_DISTINCT_INVALID"
	// codeE2EDistinctTooFew: a list needs more items than its field has usable values.
	codeE2EDistinctTooFew = "E2E_DISTINCT_TOO_FEW_VALUES"
)

// distinctPlan holds the paths of the distinct key, by the list that holds each field.
type distinctPlan struct {
	// lists maps the CR path of a list to the CR paths of the fields below it that take distinct values.
	lists map[string][]string
	// owner maps the CR path of a field to the CR path of its list.
	owner map[string]string
	// sameGroup holds the groups of each field of the sameGroup key, groupLists the fields below each
	// list, and armRefs the oneOf arms that a group owns, by the CR path of the arm.
	sameGroup  map[string]*sameGroupDef
	groupLists map[string][]string
	armRefs    map[string]armRef
}

// distinctScope holds the values that the items of one list instance have taken, by field path.
type distinctScope struct {
	used map[string]map[string]bool
	// group holds the group that the list took for each sameGroup field.
	group map[string]int
	// exhausted is set when the current item found no unused value for a field.
	exhausted bool
}

func (s *distinctScope) clone() *distinctScope {
	out := &distinctScope{used: map[string]map[string]bool{}, group: map[string]int{}, exhausted: s.exhausted}
	for path, group := range s.group {
		out.group[path] = group
	}
	for path, values := range s.used {
		out.used[path] = map[string]bool{}
		for name := range values {
			out.used[path][name] = true
		}
	}
	return out
}

// newDistinctPlan reads the distinct paths against the type tree and the other keys of e2e.yaml.
// A path names a scalar enum field below the items of a list. Every item of that list takes
// another value of the field, so the list cannot have more items than the field has usable values.
func newDistinctPlan(root *crType, file *e2eFile, cov *coverage) (*distinctPlan, error) {
	plan := &distinctPlan{lists: map[string][]string{}, owner: map[string]string{}}
	for i, path := range file.Distinct {
		where := fmt.Sprintf("%s:distinct[%d]", e2eFileName, i)
		field, lists, ok := resolvePath(root, path)
		if !ok {
			return nil, &shapeError{code: codeE2EDistinctUnused, path: where, msg: fmt.Sprintf("the spec has no field %s", path)}
		}
		if len(lists) == 0 {
			return nil, &shapeError{code: codeE2EDistinctUnused, path: where, msg: fmt.Sprintf("%s is not below the items of a list; a single value has nothing to differ from", path)}
		}
		if !distinctField(field) {
			return nil, &shapeError{code: codeE2EDistinctInvalid, path: where, msg: fmt.Sprintf("%s is not an enum or an integer field: the key gives the items of a list distinct values of it", path)}
		}
		if _, dup := plan.owner[path]; dup {
			return nil, &shapeError{code: codeE2EDistinctInvalid, path: where, msg: fmt.Sprintf("%s is listed twice", path)}
		}
		list := lists[len(lists)-1]
		if err := checkDistinctPath(root, file, cov, path, list, where); err != nil {
			return nil, err
		}
		listField, _, _ := resolvePath(root, list)
		if listField.typ != nil && listField.typ.MinItems != nil {
			if have := len(distinctValues(field, cov)); int64(have) < *listField.typ.MinItems {
				return nil, &shapeError{code: codeE2EDistinctTooFew, path: where,
					msg: fmt.Sprintf("%s needs at least %d items, and %s has %d usable values", list, *listField.typ.MinItems, path, have)}
			}
		}
		plan.lists[list] = append(plan.lists[list], path)
		plan.owner[path] = list
	}
	return plan, nil
}

// checkDistinctPath rejects a path that another key of e2e.yaml fixes, and a list that has a map between it and the field.
func checkDistinctPath(root *crType, file *e2eFile, cov *coverage, path, list, where string) error {
	return checkListPathFree(root, file, cov, path, list, where, codeE2EDistinctInvalid)
}

// checkListPathFree rejects a path that another key of e2e.yaml fixes, as a whole or inside a fixed
// object or list above it: such a value reaches the spec without the choice of the key. It also
// rejects a collection between the list and the field.
func checkListPathFree(root *crType, file *e2eFile, cov *coverage, path, list, where, code string) error {
	segments := strings.Split(path, ".")
	for i := range segments {
		prefix := strings.Join(segments[:i+1], ".")
		if _, ok := file.Values[prefix]; ok {
			return &shapeError{code: code, path: where, msg: fmt.Sprintf("values fixes %s: a fixed value reaches every item, and the key never sees it", prefix)}
		}
		for _, entry := range cov.whens {
			if _, ok := entry.set[prefix]; ok {
				return &shapeError{code: code, path: where, msg: fmt.Sprintf("a when entry sets %s: that value reaches the items without the choice of the key", prefix)}
			}
		}
	}
	if cov.coupled[path] {
		return &shapeError{code: code, path: where, msg: fmt.Sprintf("a when entry matches %s: the sweep picks whole entries for it", path)}
	}
	if slices.Contains(file.Omit, path) {
		return &shapeError{code: code, path: where, msg: fmt.Sprintf("omit leaves %s out", path)}
	}
	// Only objects may sit between the list and the field: the key follows the items of that one list.
	rest := strings.TrimPrefix(path, list+".")
	prefix := list
	for _, segment := range strings.Split(rest, ".")[:max(len(strings.Split(rest, "."))-1, 0)] {
		prefix += "." + segment
		f, _, _ := resolvePath(root, prefix)
		if f == nil || f.typ == nil || f.object == nil || f.typ.Kind == model.List || f.typ.Kind == model.Set || f.typ.Kind == model.Map {
			return &shapeError{code: code, path: where, msg: fmt.Sprintf("%s sits below a collection inside the items of %s", path, list)}
		}
	}
	return nil
}

// maxDistinctIntegers is the number of values that an integer field offers to the items of a list:
// the first ones from its minimum, or from 1, up to its maximum.
const maxDistinctIntegers = 64

// distinctField says that the key can give the items of a list distinct values of the field: a
// scalar enum, or a plain integer, such as the display order that the API needs unique in a list.
func distinctField(f *crField) bool {
	if f.typ == nil || f.synthetic {
		return false
	}
	return (f.enum != nil && f.typ.Kind == model.Enum) || (f.enum == nil && f.intNames == nil && f.typ.Kind == model.Integer)
}

// distinctIntegers returns the values of an integer field in the order that the items take them.
// Every value is within the bounds of the field: the start is within the maximum, so the list always
// holds at least the start.
func distinctIntegers(f *crField) []enumValue {
	// integerValue starts at the minimum, or at 1, and keeps the start within the maximum.
	first := integerValue(f.typ)
	var out []enumValue
	for n := first; len(out) < maxDistinctIntegers && (f.typ.Maximum == nil || float64(n) <= *f.typ.Maximum); n++ {
		name := strconv.FormatInt(n, 10)
		out = append(out, enumValue{API: name, Name: name})
	}
	return out
}

// distinctValues returns the values that the items of a list can take, in contract order. A skipped
// value is left out. The zero value is the API default and an API can reject it when it is sent, so it
// is used only when the field has no other value.
func distinctValues(f *crField, cov *coverage) []enumValue {
	if f.enum == nil {
		return distinctIntegers(f)
	}
	var usable, business []enumValue
	for _, value := range f.enum.Values {
		if (cov != nil && cov.skipped[coverageKey{"enum", f.enum.schema, value.sent()}]) || cov.skipsUntestable(f, value) {
			continue
		}
		usable = append(usable, value)
		if value.API != enumZero(f) {
			business = append(business, value)
		}
	}
	if len(business) != 0 {
		return business
	}
	if len(usable) == 0 {
		return f.enum.Values[:1]
	}
	return usable
}

// beginDistinct opens a scope for the items of the list at path. It returns nil when no distinct
// path is below the list. The scope ends with the returned function.
func (v *sampleValues) beginDistinct(list string) func() {
	if v.distinct == nil || (len(v.distinct.lists[list]) == 0 && len(v.distinct.groupLists[list]) == 0) {
		return nil
	}
	if v.scopes == nil {
		v.scopes = map[string]*distinctScope{}
	}
	previous, had := v.scopes[list]
	scope := &distinctScope{used: map[string]map[string]bool{}, group: map[string]int{}}
	v.scopes[list] = scope
	for _, path := range v.distinct.groupLists[list] {
		scope.group[path] = v.chooseGroup(path)
	}
	return func() {
		if had {
			v.scopes[list] = previous
		} else {
			delete(v.scopes, list)
		}
	}
}

// distinctScopeOf returns the open scope of the list that holds the field at path.
func (v *sampleValues) distinctScopeOf(path string) *distinctScope {
	if v.distinct == nil {
		return nil
	}
	list, ok := v.distinct.owner[path]
	if !ok {
		return nil
	}
	return v.scopes[list]
}

// pickDistinct returns the CR spelling that the item takes: a value that no earlier item of the
// list took. A sweep takes an open value first. When every value is taken, the item does not fit:
// the scope says so, and the list drops the item.
func (v *sampleValues) pickDistinct(f *crField, path string, scope *distinctScope) string {
	values := distinctValues(f, v.cov)
	if grouped := v.filterGroup(path, values); len(grouped) != 0 {
		values = grouped
	}
	used := scope.used[path]
	if used == nil {
		used = map[string]bool{}
		scope.used[path] = used
	}
	var free []enumValue
	for _, value := range values {
		if !used[value.Name] {
			free = append(free, value)
		}
	}
	if len(free) == 0 {
		scope.exhausted = true
		return values[0].Name
	}
	chosen := free[0]
	if f.enum == nil {
		used[chosen.Name] = true
		return chosen.Name
	}
	if v.sweeping && v.record {
		for _, value := range free {
			if v.cov.open(coverageKey{"enum", f.enum.schema, value.sent()}) {
				chosen = value
				break
			}
		}
	}
	used[chosen.Name] = true
	if v.record {
		v.cov.mark(coverageKey{"enum", f.enum.schema, chosen.sent()})
	}
	return chosen.Name
}

// buildListItem makes one item of a list. fits is false when the item needed a value that an earlier
// item of the list took: the list drops it.
func (v *sampleValues) buildListItem(f *crField, path string, full bool) (item any, fits bool, err error) {
	scope := v.scopes[path]
	if scope != nil {
		scope.exhausted = false
	}
	item, err = v.item(f, f.typ.Elem, path, full)
	if err != nil {
		return nil, false, err
	}
	return item, scope == nil || !scope.exhausted, nil
}

// padDistinct gives a padded copy of an item the next unused value of each distinct field below the
// list, so the padded items differ.
func (v *sampleValues) padDistinct(path string, clone any, items []any) error {
	for _, fieldPath := range v.distinct.lists[path] {
		field, _, _ := resolvePath(v.root, fieldPath)
		segments := strings.Split(strings.TrimPrefix(fieldPath, path+"."), ".")
		holder := distinctHolder(clone, segments)
		if holder == nil {
			continue // the item has no value of this field: there is nothing to repeat
		}
		used := map[string]bool{}
		for _, item := range items {
			if h := distinctHolder(item, segments); h != nil {
				if name, ok := h.get(segments[len(segments)-1]).(string); ok {
					used[name] = true
				} else if n, ok := h.get(segments[len(segments)-1]).(int64); ok {
					used[strconv.FormatInt(n, 10)] = true
				}
			}
		}
		next := ""
		for _, value := range distinctValues(field, v.cov) {
			if !used[value.Name] {
				next = value.Name
				if v.record && field.enum != nil {
					v.cov.mark(coverageKey{"enum", field.enum.schema, value.sent()})
				}
				break
			}
		}
		if next == "" {
			return &shapeError{code: codeE2EDistinctTooFew, path: e2eFileName + ":distinct", msg: fmt.Sprintf("%s needs more items than %s has usable values", path, fieldPath)}
		}
		if field.enum == nil {
			n, _ := strconv.ParseInt(next, 10, 64)
			holder.set(segments[len(segments)-1], n)
			continue
		}
		holder.set(segments[len(segments)-1], next)
	}
	return nil
}

// distinctHolder returns the object of an item that holds the last segment of the path, or nil.
func distinctHolder(item any, segments []string) *omap {
	current, ok := item.(*omap)
	for _, segment := range segments[:len(segments)-1] {
		if !ok || current == nil {
			return nil
		}
		current, ok = current.get(segment).(*omap)
	}
	if !ok || current == nil || current.values[segments[len(segments)-1]] == nil {
		return nil
	}
	return current
}

// snapshotDistinct copies the values that the items of the list in the making have taken, for an
// item that can be dropped.
func (v *sampleValues) snapshotDistinct(list string) *distinctScope {
	if scope := v.scopes[list]; scope != nil {
		return scope.clone()
	}
	return nil
}

// restoreDistinct gives back the values of a dropped item.
func (v *sampleValues) restoreDistinct(list string, taken *distinctScope) {
	if taken != nil {
		taken.exhausted = false
		v.scopes[list] = taken
	}
}
