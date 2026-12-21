package generator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/coralogix/coralogix-management-sdk/iac/model"
	"github.com/coralogix/coralogix-management-sdk/iac/sdkcheck"
	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// resolveSDKNames lists the SDK names that the generated code uses: the names of the resource,
// and the accessor of the SDK client set that the generated registry calls. fields are the field
// sources of api.requestValues: a boolean one is a *bool in the SDK, and every other value a *string.
func resolveSDKNames(r *model.Resource, tag, module string, updateIDOutsideWrapper bool, file *overrides.File, fields []wrapperField) ([]sdkcheck.Ref, error) {
	refs, err := sdkcheck.Names(r, tag, module, func(component string) bool {
		enum, ok := file.Enum(component)
		return ok && enum.Zero != ""
	})
	if err != nil {
		return nil, err
	}
	refs = responseMapSDKNames(idQuerySDKNames(inlineSDKNames(deleteSDKNames(upsertSDKNames(refs, file), file), file), file), file)
	if r.AlwaysExists {
		refs = slices.DeleteFunc(refs, func(ref sdkcheck.Ref) bool {
			return ref.Path == "delete" || strings.HasPrefix(ref.Path, "delete.")
		})
	}
	if updateIDOutsideWrapper {
		for _, ref := range refs {
			if ref.Path != "update.body" || ref.Kind != sdkcheck.KindType {
				continue
			}
			refs = append(refs, sdkcheck.Ref{Path: "update.body." + r.ID(), Kind: sdkcheck.KindField,
				Pkg: ref.Pkg, Owner: ref.Name, Name: model.GoName(r.ID()), Want: "*string", WantValue: "string", Rule: sdkcheck.RuleProperty})
			break
		}
	}
	if file != nil {
		optionalValues(refs, r.Name, file)
		for _, operation := range []string{"create", "update"} {
			values := file.API.RequestValues[operation]
			for _, ref := range refs {
				if ref.Path != operation+".body" || ref.Kind != sdkcheck.KindType {
					continue
				}
				for _, name := range sortedKeys(values) {
					if values[name].Source == "omit" {
						continue // the generated code never sets it
					}
					want, value := "*string", "string"
					if values[name].Source == "field" && wrapperFieldKind(fields, name) == model.Bool {
						want, value = "*bool", "bool"
					}
					refs = append(refs, sdkcheck.Ref{Path: operation + ".body." + name, Kind: sdkcheck.KindField,
						Pkg: ref.Pkg, Owner: ref.Name, Name: model.GoName(name), Want: want, WantValue: value, Rule: sdkcheck.RuleProperty})
				}
				break
			}
		}
	}
	// The shared check names the id of a Create response whose id is inside a wrapper.
	if id := r.Create.Response.ID; id != "" && (r.IDType == nil || len(r.IDType.Wrappers) == 0) {
		want, value := "*string", "string"
		if r.IDType != nil && r.IDType.Kind == model.Integer {
			// A required integer id is a value in the generated SDK.
			want, value = r.IDType.Format, ""
		}
		for _, ref := range refs {
			if ref.Path == "create.response" && ref.Kind == sdkcheck.KindType {
				refs = append(refs, sdkcheck.Ref{Path: "create.response." + id, Kind: sdkcheck.KindField,
					Pkg: ref.Pkg, Owner: ref.Name, Name: model.GoName(id), Want: want, WantValue: value, Rule: sdkcheck.RuleProperty})
				break
			}
		}
	}
	if result := r.Create.Response.Result; result != nil && file != nil {
		// A status that api.adoptStatuses names is not a created status, so the shared names do not
		// list its constant.
		status := model.GoName(result.StatusType.Schema)
		for _, ref := range slices.Clone(refs) {
			if ref.Path != "create.result" || ref.Kind != sdkcheck.KindType {
				continue
			}
			for _, v := range file.API.AdoptStatuses {
				refs = append(refs, sdkcheck.Ref{Path: "create.result." + result.Status + "." + v, Kind: sdkcheck.KindConst,
					Pkg: ref.Pkg, Name: enumConstName(status, v), Rule: sdkcheck.RuleEnumValue})
			}
			break
		}
	}
	if file != nil && file.API.UpdateResultItems != "" {
		// The batch Update lists the updated resources: a slice of the resource type.
		var response, resource *sdkcheck.Ref
		for i := range refs {
			switch {
			case refs[i].Path == "update.response" && refs[i].Kind == sdkcheck.KindType:
				response = &refs[i]
			case refs[i].Path == "fields" && refs[i].Kind == sdkcheck.KindType:
				resource = &refs[i]
			}
		}
		if response != nil && resource != nil {
			refs = append(refs, sdkcheck.Ref{Path: "update.response." + file.API.UpdateResultItems, Kind: sdkcheck.KindField,
				Pkg: response.Pkg, Owner: response.Name, Name: model.GoName(file.API.UpdateResultItems), Want: "[]" + resource.Name, Rule: sdkcheck.RuleProperty})
		}
	}
	// The client set accessor usually drops " Service" from the tag. When it does not, the check
	// finds the one accessor that returns the client type.
	return append(refs, sdkcheck.Ref{
		Path: "clientset", Kind: sdkcheck.KindMethod, Pkg: module + "/go/openapi/cxsdk", Owner: "ClientSet",
		Name: goName(strings.TrimSuffix(tag, " Service")), Want: "func() *" + sdkcheck.PackageName(tag) + "." + sdkcheck.ClientType(tag),
		ByType: true, Rule: sdkcheck.RuleClientSet,
	}), nil
}

// upsertSDKNames gives the SDK names of the PUT and the DELETE that reshape added for an upsert the
// names of the POST and the GET: the SDK has only those two calls.
func upsertSDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	if !file.Upserts() {
		return refs
	}
	ops := file.API.Operations
	names := strings.NewReplacer(
		goName(ops.Create+overrides.UpsertPutSuffix), goName(ops.Create),
		goName(ops.Get+overrides.UpsertDeleteSuffix), goName(ops.Get))
	out := slices.Clone(refs)
	for i := range out {
		out[i].Name, out[i].Owner = names.Replace(out[i].Name), names.Replace(out[i].Owner)
		out[i].Want, out[i].WantValue = names.Replace(out[i].Want), names.Replace(out[i].WantValue)
	}
	return out
}

// deleteSDKNames gives the SDK names of the DELETE that reshape added for api.deleteAtGetPath the
// names of the real call: the SDK has only that one.
func deleteSDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	if file == nil || !file.API.DeleteAtGetPath {
		return refs
	}
	id := file.API.Operations.Delete
	names := strings.NewReplacer(goName(id+overrides.DeleteAtGetPathSuffix), goName(id))
	out := slices.Clone(refs)
	for i := range out {
		out[i].Name, out[i].Owner = names.Replace(out[i].Name), names.Replace(out[i].Owner)
		out[i].Want, out[i].WantValue = names.Replace(out[i].Want), names.Replace(out[i].WantValue)
	}
	return out
}

// inlineSDKNames moves the SDK names of the fields that an inline line on the resource moved to the
// type of the object that holds them, and adds the object: its field of the resource type, and its
// type. The model gave them to the resource type, because it reads the reshaped contract. Only the
// response nests the object, so the request names stay.
func inlineSDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	if file == nil || len(file.Inlined) == 0 {
		return refs
	}
	out := slices.Clone(refs)
	root := slices.IndexFunc(out, func(r sdkcheck.Ref) bool { return r.Path == "fields" && r.Kind == sdkcheck.KindType })
	if root < 0 {
		return out
	}
	rootType, pkg := out[root].Name, out[root].Pkg
	added := map[string]bool{}
	for i, ref := range out {
		name, ok := strings.CutPrefix(ref.Path, "fields.")
		parent, inlined := file.Inlined[name]
		if !ok || !inlined || ref.Kind != sdkcheck.KindField || ref.Owner != rootType {
			continue
		}
		typ := model.GoName(parent.Schema)
		out[i].Owner = typ
		if added[parent.Field] {
			continue
		}
		added[parent.Field] = true
		path := "fields." + parent.Field
		// A required object can be a value in the SDK.
		out = append(out,
			sdkcheck.Ref{Path: path, Kind: sdkcheck.KindField, Pkg: pkg, Owner: rootType, Name: goName(parent.Field), Want: "*" + typ, WantValue: typ, Rule: sdkcheck.RuleProperty},
			sdkcheck.Ref{Path: path, Kind: sdkcheck.KindType, Pkg: pkg, Name: typ, Rule: sdkcheck.RuleComponent})
	}
	return flattenedRequestSDKNames(out, file)
}

// flattenedRequestSDKNames does for the request bodies what inlineSDKNames does for the response, for an
// object of which the generator flattened the requests (FlattenedRequests). The model read the
// fields in the body, so their names belong to the request type. They move to the type of the
// object, and the request type gets the field that holds the object.
func flattenedRequestSDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	if len(file.FlattenedRequests) == 0 {
		return refs
	}
	out := slices.Clone(refs)
	for _, body := range []string{"create.body", "update.body"} {
		root := slices.IndexFunc(out, func(r sdkcheck.Ref) bool { return r.Path == body && r.Kind == sdkcheck.KindType })
		if root < 0 {
			continue
		}
		rootType, pkg := out[root].Name, out[root].Pkg
		added := map[string]bool{}
		for i, ref := range out {
			name, ok := strings.CutPrefix(ref.Path, body+".")
			parent, inlined := file.Inlined[name]
			if !ok || !inlined || !file.FlattenedRequests[parent.Field] || ref.Kind != sdkcheck.KindField || ref.Owner != rootType {
				continue
			}
			typ := model.GoName(parent.Schema)
			out[i].Owner = typ
			if added[parent.Field] {
				continue
			}
			added[parent.Field] = true
			out = append(out, sdkcheck.Ref{Path: body + "." + parent.Field, Kind: sdkcheck.KindField, Pkg: pkg, Owner: rootType, Name: goName(parent.Field), Want: "*" + typ, WantValue: typ, Rule: sdkcheck.RuleProperty})
		}
	}
	return out
}

// idQuerySDKNames gives the SDK names of Get and Delete, and of Update when it takes the id in the
// same query parameter, for api.idInQuery: reshape made it a path parameter, so the model expects
// the method to take it. The SDK method takes only the context, and the builder has a setter that
// is named after the parameter.
func idQuerySDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	if file == nil || file.API.IDInQuery == "" {
		return refs
	}
	out := slices.Clone(refs)
	param := file.API.IDInQuery
	for _, ref := range refs {
		// The method of the client takes the context and the id. The Execute method of the builder
		// has the same path and rule, and takes nothing.
		if ref.Kind != sdkcheck.KindMethod || ref.Rule != sdkcheck.RuleOperationID || (ref.Path != "get" && ref.Path != "delete" && (ref.Path != "update" || !file.UpdateIDInQuery)) || !strings.HasPrefix(ref.Want, "func(ctx ") {
			continue
		}
		args, builder, ok := strings.Cut(strings.TrimPrefix(ref.Want, "func("), ") ")
		if !ok {
			continue
		}
		ctx, _, _ := strings.Cut(args, ", ")
		for i := range out {
			if out[i].Path == ref.Path && out[i].Kind == sdkcheck.KindMethod && out[i].Rule == sdkcheck.RuleOperationID && strings.HasPrefix(out[i].Want, "func(ctx ") {
				out[i].Want = "func(" + ctx + ") " + builder
			}
		}
		out = append(out, sdkcheck.Ref{Path: ref.Path + ".id", Kind: sdkcheck.KindMethod, Pkg: ref.Pkg, Owner: builder, Name: goName(param),
			Want: "func(" + lowerFirst(goName(param)) + " string) " + builder, Rule: sdkcheck.RuleParameter})
	}
	return out
}

// responseMapSDKNames gives the SDK type of a field that the response holds as a map from an id
// (responseMap): the model reads a list, because reshape changed the response.
func responseMapSDKNames(refs []sdkcheck.Ref, file *overrides.File) []sdkcheck.Ref {
	fields := file.ResponseMapFields()
	if len(fields) == 0 {
		return refs
	}
	out := slices.Clone(refs)
	for i, ref := range out {
		name, ok := strings.CutPrefix(ref.Path, "fields.")
		if ok && ref.Kind == sdkcheck.KindField && slices.Contains(fields, name) && strings.HasPrefix(ref.Want, "[]") {
			out[i].Want = "map[string]" + strings.TrimPrefix(ref.Want, "[]")
		}
	}
	return out
}

// refIndex finds SDK names by model path, by owner type, and by component.
type refIndex struct {
	pkg      sdkcheck.Ref
	types    map[string]sdkcheck.Ref   // by path
	fields   map[string]sdkcheck.Ref   // by "Owner.Name"
	methods  map[string][]sdkcheck.Ref // by path
	consts   map[string]bool           // by name
	bySchema map[string]sdkcheck.Ref   // component types by schema name
	cxsdk    string                    // import path of the SDK client set package
}

func indexRefs(refs []sdkcheck.Ref) (*refIndex, error) {
	ix := &refIndex{types: map[string]sdkcheck.Ref{}, fields: map[string]sdkcheck.Ref{}, methods: map[string][]sdkcheck.Ref{},
		consts: map[string]bool{}, bySchema: map[string]sdkcheck.Ref{}}
	for _, ref := range refs {
		switch ref.Kind {
		case sdkcheck.KindPackage:
			switch ref.Path {
			case "resource":
				ix.pkg = ref
			case "cxsdk":
				ix.cxsdk = ref.Pkg
			}
		case sdkcheck.KindType:
			ix.types[ref.Path] = ref
			if ref.Schema != "" {
				ix.bySchema[ref.Schema] = ref
			}
		case sdkcheck.KindField:
			ix.fields[ref.Owner+"."+ref.Name] = ref
		case sdkcheck.KindMethod:
			ix.methods[ref.Path] = append(ix.methods[ref.Path], ref)
		case sdkcheck.KindConst:
			ix.consts[ref.Name] = true
		case sdkcheck.KindFunc:
			// The cxsdk functions have fixed names.
		}
	}
	if ix.pkg.Name == "" || ix.cxsdk == "" {
		return nil, fmt.Errorf("the SDK names have no resource package or no cxsdk package")
	}
	return ix, nil
}

func (ix *refIndex) typeRef(path string) (sdkcheck.Ref, error) {
	ref, ok := ix.types[path]
	if !ok {
		return sdkcheck.Ref{}, fmt.Errorf("no SDK type for %s", path)
	}
	return ref, nil
}

func (ix *refIndex) schemaType(schema string) (string, error) {
	ref, ok := ix.bySchema[schema]
	if !ok {
		return "", fmt.Errorf("no SDK type for component %s", schema)
	}
	return ref.Name, nil
}

// field returns the Go type of the field of owner for the API property name.
func (ix *refIndex) field(owner, property string) (sdkcheck.Ref, error) {
	ref, ok := ix.fields[owner+"."+goName(property)]
	if !ok {
		return sdkcheck.Ref{}, fmt.Errorf("no SDK field %s.%s", owner, goName(property))
	}
	return ref, nil
}

// method returns the method at path. With owner "", the path must have exactly one method that is
// not Execute.
func (ix *refIndex) method(path, owner string) (sdkcheck.Ref, error) {
	var found []sdkcheck.Ref
	for _, ref := range ix.methods[path] {
		if (owner == "" && ref.Name != "Execute") || ref.Owner == owner {
			found = append(found, ref)
		}
	}
	if len(found) != 1 {
		return sdkcheck.Ref{}, fmt.Errorf("want one SDK method for %s, found %d", path, len(found))
	}
	return found[0], nil
}

func (ix *refIndex) enumConst(typeName, value string) (string, error) {
	name := enumConstName(typeName, value)
	if !ix.consts[name] {
		return "", fmt.Errorf("no SDK constant %s", name)
	}
	return name, nil
}

// qualify writes an SDK type relative to its package as Go code in another package: "[]Item" is
// "[]alias.Item", and "*string" stays.
func qualify(goType, alias string) string {
	prefix := ""
	for _, p := range []string{"*", "[]", "map[string]"} {
		for strings.HasPrefix(goType, p) {
			prefix, goType = prefix+p, goType[len(p):]
		}
	}
	if builtinTypes[goType] || strings.Contains(goType, ".") {
		return prefix + goType
	}
	return prefix + alias + "." + goType
}

var builtinTypes = map[string]bool{
	"string": true, "bool": true, "int32": true, "int64": true, "float32": true, "float64": true,
	"interface{}": true, "any": true,
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

// optionalValues lets a request field that an optional line relaxes keep the value type of the
// SDK. The SDK follows the contract, so a required scalar is a value, not a pointer. The CR field
// is a pointer: the request sets the value when the CR has one and keeps the zero value otherwise,
// as the released code did.
func optionalValues(refs []sdkcheck.Ref, resource string, file *overrides.File) {
	schemaOf := map[string]string{}
	for _, ref := range refs {
		if ref.Kind != sdkcheck.KindType {
			continue
		}
		switch {
		case ref.Path == "create.body" || ref.Path == "update.body":
			schemaOf[ref.Name] = resource
		case ref.Schema != "":
			schemaOf[ref.Name] = ref.Schema
		}
	}
	for i := range refs {
		ref := &refs[i]
		if ref.Kind != sdkcheck.KindField || ref.WantValue != "" || !strings.HasPrefix(ref.Want, "*") {
			continue
		}
		// The response holds the field as the SDK does too: the model reads the line there as well.
		if !strings.HasPrefix(ref.Path, "create.") && !strings.HasPrefix(ref.Path, "update.") && !strings.HasPrefix(ref.Path, "fields.") {
			continue
		}
		schema, ok := schemaOf[ref.Owner]
		if !ok {
			continue
		}
		property := ref.Path[strings.LastIndex(ref.Path, ".")+1:]
		if file.Field(schema, property).Optional {
			ref.WantValue = strings.TrimPrefix(ref.Want, "*")
		}
	}
}

// wrapperFieldKind is the type of the field source name, or String when there is none.
func wrapperFieldKind(fields []wrapperField, name string) model.Kind {
	for _, f := range fields {
		if f.Name == name {
			return f.Kind
		}
	}
	return model.String
}
