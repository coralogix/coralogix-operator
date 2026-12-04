package generator

import (
	"fmt"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
)

// keepIDsData is what the controller template needs for the keepItemIDs key.
type keepIDsData struct {
	// RequestAt is the property of the Update request that holds the resource, or "" when the
	// request is the resource (api.requestWrapper). The list paths are relative to the resource.
	RequestAt string
	// StoredAt is the property of the Get response that holds the resource, or "".
	StoredAt string
	Lists    []keepIDsList
}

// keepIDsList is one list of the key, as API property paths.
type keepIDsList struct {
	List, ID string
	MatchBy  []string
}

// keepItemIDs sets the data of the keepItemIDs key and checks each path against the contract: the
// list must be a list of objects that the Update body sends, the id a string of the item, and each
// matchBy path a scalar of the item. A path that the contract does not have would do nothing at run
// time, so it stops the run.
func (b *builder) keepItemIDs(r *model.Resource, d *kindData) error {
	if b.file == nil || b.file.KeepItemIDs == nil {
		return nil
	}
	key := b.file.KeepItemIDs
	switch {
	case d.Overwrite || d.Singleton || d.StatuslessSingleton || d.AlwaysExists:
		return unsupported("keepItemIDs", "a kind with an id in its status needs it: a singleton and an overwrite resource have no id to read")
	case d.IDBits != 0 || d.GetByIDs != "" || d.IDQuerySetter != "" || d.GetFromList:
		return unsupported("keepItemIDs", "Get must take the id as a string in its path; this kind reads the resource another way")
	}
	data := &keepIDsData{RequestAt: r.Policy.RequestWrapper, StoredAt: key.StoredAt}
	for i, list := range key.Lists {
		location := fmt.Sprintf("keepItemIDs.lists[%d]", i)
		path := strings.Split(list.List, ".")
		var top *model.ResourceField
		for _, f := range r.Fields {
			if f.Name == path[0] {
				top = f
			}
		}
		if top == nil || top.Update == nil {
			return &shapeError{code: codeOverrideInvalid, path: location + ".list", msg: path[0] + " is not a field that the Update body sends"}
		}
		t := descend(top.Type, path[1:])
		if t == nil || (t.Kind != model.List && t.Kind != model.Set) || t.Elem == nil || t.Elem.Kind != model.Object {
			return &shapeError{code: codeOverrideInvalid, path: location + ".list", msg: list.List + " is not a list of objects"}
		}
		item := t.Elem
		if id := descend(item, []string{list.ID}); id == nil || id.Kind != model.String {
			return &shapeError{code: codeOverrideInvalid, path: location + ".id", msg: list.ID + " is not a string property of the items of " + list.List}
		}
		for _, match := range list.MatchBy {
			if v := descend(item, strings.Split(match, ".")); v == nil || v.Kind == model.Object || v.Kind == model.OneOf || v.Kind == model.List || v.Kind == model.Set || v.Kind == model.Map {
				return &shapeError{code: codeOverrideInvalid, path: location + ".matchBy", msg: match + " is not a scalar property of the items of " + list.List}
			}
		}
		data.Lists = append(data.Lists, keepIDsList{List: list.List, ID: list.ID, MatchBy: list.MatchBy})
	}
	d.KeepIDs = data
	return nil
}

// descend follows property names through the objects of a type. It returns nil when a name is not
// a property.
func descend(t *model.Type, names []string) *model.Type {
	for _, name := range names {
		if t == nil || t.Kind != model.Object {
			return nil
		}
		var next *model.Type
		for _, f := range t.Fields {
			if f.Name == name {
				next = f.Type
			}
		}
		t = next
	}
	return t
}
