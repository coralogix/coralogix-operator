package generator

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// Issue codes of the sameGroup key of e2e.yaml.
const (
	// codeE2ESameGroupUnused: a path names no enum field below a list.
	codeE2ESameGroupUnused = "E2E_SAMEGROUP_UNUSED"
	// codeE2ESameGroupInvalid: a path or a group that the key cannot handle.
	codeE2ESameGroupInvalid = "E2E_SAMEGROUP_INVALID"
	// codeE2ESameGroupMissing: an accepted value is in no group.
	codeE2ESameGroupMissing = "E2E_SAMEGROUP_MISSING"
)

// armPrefix starts a group member that names a sibling oneOf arm instead of an enum value.
const armPrefix = "arm:"

// sameGroupDef is the groups of one field.
type sameGroupDef struct {
	list   string     // the CR path of the list that holds the field
	values [][]string // the CR spellings of each group
	arms   [][]string // the CR names of the sibling arms of each group
}

// armRef ties a oneOf arm to a group of a sameGroup field.
type armRef struct {
	path  string // the CR path of the sameGroup field
	group int
}

// addSameGroup reads the sameGroup paths against the type tree and the other keys of e2e.yaml.
// A path names a scalar enum field below the items of a list. The groups partition its accepted
// values. A member of the form arm:<name> names a sibling oneOf arm that only a copy of that group
// may send.
func (p *distinctPlan) addSameGroup(root *crType, file *e2eFile, cov *coverage) error {
	p.sameGroup = map[string]*sameGroupDef{}
	p.groupLists = map[string][]string{}
	p.armRefs = map[string]armRef{}
	for _, path := range sortedKeys(file.SameGroup) {
		where := fmt.Sprintf("%s:sameGroup.%s", e2eFileName, path)
		field, lists, ok := resolvePath(root, path)
		if !ok {
			return &shapeError{code: codeE2ESameGroupUnused, path: where, msg: fmt.Sprintf("the spec has no field %s", path)}
		}
		if len(lists) == 0 {
			return &shapeError{code: codeE2ESameGroupUnused, path: where, msg: fmt.Sprintf("%s is not below the items of a list; one value has no group to share", path)}
		}
		if field.enum == nil || field.typ == nil || field.typ.Kind != model.Enum || field.synthetic {
			return &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s is not an enum field: the key groups the values of an enum", path)}
		}
		list := lists[len(lists)-1]
		if err := checkListPathFree(root, file, cov, path, list, where, codeE2ESameGroupInvalid); err != nil {
			return err
		}
		def, err := p.readGroups(root, field, path, list, file.SameGroup[path], cov, where)
		if err != nil {
			return err
		}
		p.sameGroup[path] = def
		p.groupLists[list] = append(p.groupLists[list], path)
	}
	return nil
}

func (p *distinctPlan) readGroups(root *crType, field *crField, path, list string, groups [][]string, cov *coverage, where string) (*sameGroupDef, error) {
	if len(groups) == 0 {
		return nil, &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: "a path needs at least one group"}
	}
	def := &sameGroupDef{list: list}
	accepted := map[string]bool{}
	for _, value := range field.enum.Values {
		accepted[value.Name] = true
	}
	parentPath := path[:strings.LastIndex(path, ".")]
	parent, _, _ := resolvePath(root, parentPath)
	var parentType *crType
	if parent != nil {
		parentType = parent.object
	}
	last := path[strings.LastIndex(path, ".")+1:]
	seen := map[string]int{}
	for i, group := range groups {
		if len(group) == 0 {
			return nil, &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("group %d is empty", i+1)}
		}
		var values, arms []string
		for _, member := range group {
			if name, isArm := strings.CutPrefix(member, armPrefix); isArm {
				if err := p.readArm(parentType, parentPath, last, name, path, i, where); err != nil {
					return nil, err
				}
				arms = append(arms, name)
				continue
			}
			if !accepted[member] {
				return nil, &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s is not an accepted value of %s", member, path)}
			}
			if j, dup := seen[member]; dup {
				return nil, &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s is in group %d and in group %d", member, j+1, i+1)}
			}
			seen[member] = i
			values = append(values, member)
		}
		def.values = append(def.values, values)
		def.arms = append(def.arms, arms)
	}
	var missing []string
	zero := enumZero(field)
	for _, value := range field.enum.Values {
		if _, in := seen[value.Name]; in || value.API == zero || cov.skipped[coverageKey{"enum", field.enum.schema, value.sent()}] {
			continue
		}
		missing = append(missing, value.Name)
	}
	if len(missing) != 0 {
		return nil, &shapeError{code: codeE2ESameGroupMissing, path: where,
			msg: fmt.Sprintf("the accepted values %s of %s are in no group: add each to a group, or to skipValues", strings.Join(missing, ", "), path)}
	}
	return def, nil
}

// readArm checks a group member that names a sibling arm, and records the group that owns the arm.
func (p *distinctPlan) readArm(parentType *crType, parentPath, fieldName, name, path string, group int, where string) error {
	if parentType == nil {
		return &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s%s: the field has no object that holds an arm", armPrefix, name)}
	}
	i := slices.IndexFunc(parentType.Fields, func(f *crField) bool { return f.JSON == name })
	if i < 0 {
		return &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s%s: %s has no such field", armPrefix, name, parentPath)}
	}
	arm := parentType.Fields[i]
	if name == fieldName || !slices.ContainsFunc(parentType.groups, func(g model.OneOfGroup) bool { return slices.Contains(g.Arms, arm.API) }) {
		return &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s%s: name another arm of the oneOf next to the field", armPrefix, name)}
	}
	key := parentPath + "." + name
	if other, dup := p.armRefs[key]; dup {
		return &shapeError{code: codeE2ESameGroupInvalid, path: where, msg: fmt.Sprintf("%s%s is already in group %d of %s", armPrefix, name, other.group+1, other.path)}
	}
	p.armRefs[key] = armRef{path: path, group: group}
	return nil
}

// chooseGroup picks the group that the items of a list take for a field. A sweep ranks the groups by
// the values and arms that no test sends yet, the first group first on a tie, and takes the rank that
// groupTry gives: the best group, unless a copy with it sent nothing new. Without a sweep
// the group holds the default value of the field, so a single item keeps its default.
func (v *sampleValues) chooseGroup(path string) int {
	def := v.distinct.sameGroup[path]
	field, _, _ := resolvePath(v.root, path)
	if !v.sweeping || !v.record {
		first := distinctValues(field, v.cov)[0].Name
		for i, values := range def.values {
			if slices.Contains(values, first) {
				return i
			}
		}
		return 0
	}
	parentType := v.parentType(path)
	scores := make([]int, len(def.values))
	for i := range def.values {
		score := 0
		for _, name := range def.values[i] {
			for _, value := range field.enum.Values {
				if value.Name == name && value.API != enumZero(field) && v.cov.open(coverageKey{"enum", field.enum.schema, value.sent()}) {
					score++
				}
			}
		}
		for _, name := range def.arms[i] {
			if parentType == nil {
				continue
			}
			if j := slices.IndexFunc(parentType.Fields, func(f *crField) bool { return f.JSON == name }); j >= 0 {
				if v.cov.open(coverageKey{"arm", v.cov.owner[parentType], parentType.Fields[j].API}) {
					score += uncoveredArmWeight
				}
			}
		}
		scores[i] = score
	}
	order := make([]int, len(def.values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(scores[b], scores[a]) })
	return order[v.groupDigit(path)]
}

// groupCombinations is the number of combinations of sameGroup groups that a sweep copy can take.
func (v *sampleValues) groupCombinations() int {
	n := 1
	if v.distinct == nil {
		return n
	}
	for _, def := range v.distinct.sameGroup {
		n *= len(def.values)
		if n >= maxGroupTries {
			return maxGroupTries
		}
	}
	return n
}

// groupDigit is the rank of the group that the path takes in the current try: groupTry counts over
// the paths in name order, as a number with one digit for each path.
func (v *sampleValues) groupDigit(path string) int {
	try := v.groupTry
	for _, other := range sortedKeys(v.distinct.sameGroup) {
		size := len(v.distinct.sameGroup[other].values)
		if other == path {
			return try % size
		}
		try /= size
	}
	return 0
}

// parentType returns the type of the object that holds the field at path.
func (v *sampleValues) parentType(path string) *crType {
	parent, _, _ := resolvePath(v.root, path[:strings.LastIndex(path, ".")])
	if parent == nil {
		return nil
	}
	return parent.object
}

// groupScope returns the open scope of the list that holds a sameGroup field.
func (v *sampleValues) groupScope(path string) *distinctScope {
	if v.distinct == nil {
		return nil
	}
	def, ok := v.distinct.sameGroup[path]
	if !ok {
		return nil
	}
	return v.scopes[def.list]
}

// filterGroup keeps the values of the group that the list in the making took for the field. A field
// without a group keeps all values; a group with no value among them leaves none.
func (v *sampleValues) filterGroup(path string, values []enumValue) []enumValue {
	scope := v.groupScope(path)
	if scope == nil {
		return values
	}
	group := v.distinct.sameGroup[path].values[scope.group[path]]
	return slices.DeleteFunc(slices.Clone(values), func(value enumValue) bool { return !slices.Contains(group, value.Name) })
}

// armAllowed reports whether the arm of the object at path may be sent in the list item in the
// making: an arm that a group owns goes only with the copy that took that group.
func (v *sampleValues) armAllowed(t *crType, objectPath, arm string) bool {
	if v.distinct == nil || len(v.distinct.armRefs) == 0 {
		return true
	}
	name := armJSON(t, arm)
	key := name
	if objectPath != "" {
		key = objectPath + "." + name
	}
	ref, ok := v.distinct.armRefs[key]
	if !ok {
		return true
	}
	scope := v.groupScope(ref.path)
	return scope == nil || scope.group[ref.path] == ref.group
}
