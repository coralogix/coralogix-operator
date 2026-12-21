package generator

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/coralogix/coralogix-operator/v2/tools/opgen/internal/overrides"
)

// Three lines of behavior-overrides.yaml change the contract that the shared module reads, so opgen
// gives it the contract that they describe:
//
//   - api.operations with delete: none, and one POST as create and update: a singleton that a GET
//     reads and a POST on the same path sets. The path gets a PUT that is a copy of the POST, and a
//     DELETE with the responses of the GET. The shared module then sees a singleton with every
//     lifecycle step. upsertSDKNames maps the SDK names of the added operations to the POST and the
//     GET. The generated code calls the POST for Create and Update, and makes no Delete call.
//   - inline: true on a field of the resource: an object that the API response nests, such as
//     {spec: {isActive}} for a request {isActive}. The resource component gets the fields of
//     the object in its place. A request that nests them too names each one with requestAs. inlineSDKNames moves their SDK names to the type of the object, and
//     the generated code that reads a response goes through the object.
//   - skip: true on an arm of a oneOf group of the resource that no Create or Update body has: the
//     group exists only in the response, where it names what the server can return. The arm and,
//     when one arm is left, the group go away, so the groups of the response and the requests agree.

//   - api.deleteAtGetPath: Delete is a call with no id and no body on a path of its own, such as
//     POST /things/disable, while Get, Create, and Update share one path with no id. The path of Get
//     gets a DELETE that is a copy of that call. The generated code calls the real operation by
//     its SDK name; deleteSDKNames maps the name of the added one back.
//   - api.getAtOwnPath: Get is on a path of its own, such as /things/id/{id}, while Update and Delete
//     are on /things/{id}. The Get operation moves to the path of Update, so the shared module sees
//     one item path. The generated code calls each operation by its SDK name, never by its path.
//   - api.idInQuery: Get and Delete take the id in an optional query parameter of the Create path,
//     such as GET /things?id=<id>. Both operations move to the path /things/{id}, and the query
//     parameter becomes a path parameter, so the shared module sees the usual id resource. An
//     Update on the Create path with the same query parameter moves too. The generated code sets
//     the id with the query setter of the SDK.
//   - responseMap: true on a field of the resource: the requests send a list, and the response holds
//     the same items as a map from an id that the server makes. The response property becomes a list
//     of the same items, so the shared module sees one type. The operator never reads the field from
//     a response, and the generated code names no SDK type of the response for it.

// reshape returns the contract for the kind, and the object that holds each inlined field. A kind
// without an upsert or an inline line gets raw unchanged and no parents.
func reshape(raw []byte, resource string, file *overrides.File) ([]byte, map[string]overrides.InlineParent, error) {
	inlined := file.InlinedFields()
	file.PrunedArms = nil
	if !needsReshape(file) {
		return raw, nil, nil
	}
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return nil, nil, fmt.Errorf("read the OpenAPI document: %w", err)
	}
	if len(root.Content) == 0 {
		return nil, nil, errors.New("read the OpenAPI document: it is empty")
	}
	doc := root.Content[0]
	schemas := mappingPath(doc, "components", "schemas")
	if file.Upserts() {
		if err := upsertOperations(doc, file.API.Operations.Get, file.API.Operations.Create); err != nil {
			return nil, nil, err
		}
	}
	if file.API.GetAtOwnPath {
		if err := moveGetToItemPath(doc, file.API.Operations.Get, file.API.Operations.Update); err != nil {
			return nil, nil, err
		}
	}
	if file.API.IDInQuery != "" {
		if err := moveIDToPath(doc, file); err != nil {
			return nil, nil, err
		}
	}
	if file.API.DeleteAtGetPath {
		if err := deleteOnGetPath(doc, file.API.Operations.Get, file.API.Operations.Delete); err != nil {
			return nil, nil, err
		}
	}
	if err := pruneSkippedArms(doc, schemas, resource, file); err != nil {
		return nil, nil, err
	}
	if err := responseMapsToLists(doc, schemas, resource, file); err != nil {
		return nil, nil, err
	}
	var parents map[string]overrides.InlineParent
	if len(inlined) != 0 {
		var err error
		if parents, err = inlineResponse(doc, schemas, resource, inlined, file); err != nil {
			return nil, nil, err
		}
	}
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	if err := enc.Encode(&root); err != nil {
		return nil, nil, fmt.Errorf("write the OpenAPI document: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, nil, err
	}
	return out.Bytes(), parents, nil
}

// needsReshape reports whether the kind has a line that changes the contract.
func needsReshape(file *overrides.File) bool {
	if file == nil {
		return false
	}
	if file.Upserts() || file.API.GetAtOwnPath || file.API.IDInQuery != "" || file.API.DeleteAtGetPath || len(file.InlinedFields()) != 0 || len(file.ResponseMapFields()) != 0 {
		return true
	}
	if file.API.Operations == nil {
		return false
	}
	for _, field := range file.Types[file.Resource].Fields {
		if field.Skip {
			return true
		}
	}
	return false
}

// pruneSkippedArms removes the skipped arms of the oneOf group of the resource that no Create or
// Update body has. With one arm left, the group goes away: the arm is a plain field of the response.
// It needs api.operations, which name the requests. An arm that a request has keeps the rule of the
// shared module.
func pruneSkippedArms(doc, schemas *yaml.Node, resource string, file *overrides.File) error {
	ops := file.API.Operations
	s := mapValue(schemas, resource)
	group := mapValue(s, "oneOf")
	if ops == nil || group == nil {
		return nil
	}
	var bodies []*yaml.Node
	for _, id := range []string{ops.Create, ops.Update} {
		_, _, op := findOperation(doc, id)
		if op == nil {
			// Without the request, an arm cannot be known to be response-only.
			return &shapeError{code: "OPERATION_NOT_FOUND", path: "behavior-overrides.yaml:api.operations", msg: "the contract has no operation " + id}
		}
		bodies = append(bodies, bodySchema(schemas, op))
	}
	inRequest := func(arm string) bool {
		return slices.ContainsFunc(bodies, func(b *yaml.Node) bool { return mapValue(mapValue(b, "properties"), arm) != nil })
	}
	var kept []*yaml.Node
	pruned := false
	for _, entry := range group.Content {
		arms := stringList(mapValue(entry, "required"))
		if len(arms) == 1 && file.Field(resource, arms[0]).Skip && !inRequest(arms[0]) {
			pruned = true
			file.PrunedArms = append(file.PrunedArms, arms[0])
			continue
		}
		kept = append(kept, entry)
	}
	switch {
	case !pruned:
	case len(kept) <= 1:
		deleteMap(s, "oneOf")
	default:
		group.Content = kept
	}
	return nil
}

// upsertOperations checks the two calls of an upsert, a GET and a POST on one path without path
// parameters, and adds the PUT and the DELETE that the shared module needs.
func upsertOperations(doc *yaml.Node, getID, setID string) error {
	getPath, getMethod, get := findOperation(doc, getID)
	setPath, setMethod, set := findOperation(doc, setID)
	switch {
	case get == nil:
		return upsertIssue(".get", "the contract has no operation %s", getID)
	case getMethod != "get" || strings.Contains(getPath, "{"):
		return upsertIssue(".get", "%s is %s %s; a singleton that one call sets has a GET with no path parameters", getID, strings.ToUpper(getMethod), getPath)
	case set == nil:
		return upsertIssue(".create", "the contract has no operation %s", setID)
	case setMethod != "post" || setPath != getPath:
		return upsertIssue(".create", "%s is %s %s; the call that sets a singleton is a POST on the Get path %s, with no path parameters", setID, strings.ToUpper(setMethod), setPath, getPath)
	}
	item := mappingPath(doc, "paths", getPath)
	if mapValue(item, "delete") != nil {
		return upsertIssue("", "%s also has a DELETE operation, so the API can remove the singleton", getPath)
	}
	// The POST creates and replaces the singleton. Another write on its path would be a second way to
	// change it, which the upsert would hide.
	for _, method := range []string{"put", "patch"} {
		if mapValue(item, method) != nil {
			return upsertIssue("", "%s also has a %s operation; name the operations of an update, not an upsert", getPath, strings.ToUpper(method))
		}
	}
	put := cloneMapping(set)
	setMap(put, "operationId", scalar(setID+overrides.UpsertPutSuffix))
	setMap(item, "put", put)
	del := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	setMap(del, "operationId", scalar(getID+overrides.UpsertDeleteSuffix))
	for _, key := range []string{"responses", "tags"} {
		if v := mapValue(get, key); v != nil {
			setMap(del, key, v)
		}
	}
	setMap(item, "delete", del)
	return nil
}

// deleteOnGetPath checks the call that removes a singleton, a POST with no path parameters and no
// body on a path of its own, and adds a DELETE that is a copy of it on the path of Get. Get must have
// no path parameters, and the path of Get must have no DELETE already.
func deleteOnGetPath(doc *yaml.Node, getID, deleteID string) error {
	getPath, getMethod, get := findOperation(doc, getID)
	deletePath, deleteMethod, del := findOperation(doc, deleteID)
	switch {
	case get == nil:
		return deleteOnGetPathIssue("the contract has no operation %s", getID)
	case del == nil:
		return deleteOnGetPathIssue("the contract has no operation %s", deleteID)
	case getMethod != "get" || strings.Contains(getPath, "{"):
		return deleteOnGetPathIssue("%s is %s %s; the singleton has a GET with no path parameters", getID, strings.ToUpper(getMethod), getPath)
	case deleteMethod != "post" || strings.Contains(deletePath, "{"):
		return deleteOnGetPathIssue("%s is %s %s; the call that removes the singleton is a POST with no path parameters", deleteID, strings.ToUpper(deleteMethod), deletePath)
	case deletePath == getPath:
		return deleteOnGetPathIssue("%s and %s are on the same path %s; the key is not needed", getID, deleteID, getPath)
	case mapValue(del, "requestBody") != nil:
		return deleteOnGetPathIssue("%s has a request body; the call that removes the singleton takes none", deleteID)
	}
	item := mappingPath(doc, "paths", getPath)
	if mapValue(item, "delete") != nil {
		return deleteOnGetPathIssue("%s already has a DELETE operation, so the key is not needed", getPath)
	}
	added := cloneMapping(del)
	setMap(added, "operationId", scalar(deleteID+overrides.DeleteAtGetPathSuffix))
	setMap(item, "delete", added)
	return nil
}

func deleteOnGetPathIssue(format string, args ...any) error {
	return &shapeError{code: "DELETE_PATH_UNSUPPORTED", path: "behavior-overrides.yaml:api.deleteAtGetPath", msg: fmt.Sprintf(format, args...)}
}

// moveGetToItemPath moves the Get operation to the path of Update, so that Get, Update, and Delete
// share one item path. Get must have its own path, with a path parameter, and Update a path with a
// parameter of the same name. The path of Get goes away when no other operation is on it.
func moveGetToItemPath(doc *yaml.Node, getID, updateID string) error {
	getPath, getMethod, get := findOperation(doc, getID)
	updatePath, _, update := findOperation(doc, updateID)
	switch {
	case get == nil:
		return getPathIssue("the contract has no operation %s", getID)
	case update == nil:
		return getPathIssue("the contract has no operation %s", updateID)
	case getMethod != "get":
		return getPathIssue("%s is %s %s, want a GET", getID, strings.ToUpper(getMethod), getPath)
	case getPath == updatePath:
		return getPathIssue("%s and %s are on the same path %s; the key is not needed", getID, updateID, updatePath)
	case !strings.Contains(getPath, "{") || !strings.Contains(updatePath, "{"):
		return getPathIssue("%s and %s must have the id in their paths: %s, %s", getID, updateID, getPath, updatePath)
	}
	target := mappingPath(doc, "paths", updatePath)
	if mapValue(target, "get") != nil {
		return getPathIssue("%s already has a GET operation", updatePath)
	}
	source := mappingPath(doc, "paths", getPath)
	// The parameters of the path of Get go with it. The new path may have parameters of its own,
	// which Get shares there, so Get carries the others as parameters of the operation; Get must not
	// lose a required one. A parameter that Get declares itself overrides the one of the path.
	if params := nodeContent(mapValue(source, "parameters")); len(params) > 0 {
		shared := map[string]bool{}
		for _, p := range nodeContent(mapValue(target, "parameters")) {
			shared[parameterKey(p)] = true
		}
		for _, p := range nodeContent(mapValue(get, "parameters")) {
			shared[parameterKey(p)] = true
		}
		var moved []*yaml.Node
		for _, p := range params {
			if !shared[parameterKey(p)] {
				moved = append(moved, p)
			}
		}
		if len(moved) > 0 {
			get = cloneMapping(get)
			merged := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
			merged.Content = append(merged.Content, nodeContent(mapValue(get, "parameters"))...)
			merged.Content = append(merged.Content, moved...)
			setMap(get, "parameters", merged)
		}
	}
	setMap(target, "get", get)
	deleteMap(source, "get")
	if !hasOperation(source) {
		deleteMap(mapValue(doc, "paths"), getPath)
	}
	return nil
}

// parameterKey identifies a parameter of a path or an operation: its location and name, or its
// reference.
func parameterKey(p *yaml.Node) string {
	if ref := mapValue(p, "$ref"); ref != nil {
		return "ref:" + ref.Value
	}
	var name, in string
	if n := mapValue(p, "name"); n != nil {
		name = n.Value
	}
	if i := mapValue(p, "in"); i != nil {
		in = i.Value
	}
	return in + ":" + name
}

// hasOperation reports whether a path item has an operation.
func hasOperation(item *yaml.Node) bool {
	for _, method := range []string{"get", "put", "post", "delete", "patch", "head", "options", "trace"} {
		if mapValue(item, method) != nil {
			return true
		}
	}
	return false
}

func getPathIssue(format string, args ...any) error {
	return &shapeError{code: "GET_PATH_UNSUPPORTED", path: "behavior-overrides.yaml:api.getAtOwnPath", msg: fmt.Sprintf(format, args...)}
}

func upsertIssue(suffix, format string, args ...any) error {
	return &shapeError{code: "UPSERT_SHAPE_UNSUPPORTED", path: "behavior-overrides.yaml:api.operations" + suffix, msg: fmt.Sprintf(format, args...)}
}

func inlineIssue(resource, format string, args ...any) error {
	return &shapeError{code: "INLINE_UNSUPPORTED", path: "components.schemas." + resource, msg: fmt.Sprintf(format, args...)}
}

// inlineResponse replaces each inlined object of the resource component by its fields, in place and
// in order. The object must be required, so that its fields are always in the response, by the
// contract or by required: true on the line. A Create or Update body that holds it too must name
// each of its fields with requestAs (checkRequestsFlat).
func inlineResponse(doc, schemas *yaml.Node, resource string, inlined []string, file *overrides.File) (map[string]overrides.InlineParent, error) {
	s := mapValue(schemas, resource)
	props := mapValue(s, "properties")
	if props == nil {
		return nil, inlineIssue(resource, "the contract has no object component %s", resource)
	}
	if err := checkRequestsFlat(doc, schemas, resource, inlined, file); err != nil {
		return nil, err
	}
	required := stringList(mapValue(s, "required"))
	var arms []string
	for _, entry := range nodeContent(mapValue(s, "oneOf")) {
		arms = append(arms, stringList(mapValue(entry, "required"))...)
	}
	parents := map[string]overrides.InlineParent{}
	flat := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	var flatRequired []string
	// hoisted is the oneOf of an inlined object. Its arms name fields that move to the resource, so
	// the oneOf moves with them.
	var hoisted *yaml.Node
	add := func(key, value *yaml.Node, isRequired bool) error {
		if mapValue(flat, key.Value) != nil {
			return inlineIssue(resource, "two fields have the name %q", key.Value)
		}
		flat.Content = append(flat.Content, key, value)
		if isRequired {
			flatRequired = append(flatRequired, key.Value)
		}
		return nil
	}
	for _, name := range inlined {
		if mapValue(props, name) == nil {
			return nil, inlineIssue(resource, "%s has no field %s", resource, name)
		}
	}
	for i := 0; i+1 < len(props.Content); i += 2 {
		key, value := props.Content[i], props.Content[i+1]
		name := key.Value
		if !slices.Contains(inlined, name) {
			if err := add(key, value, slices.Contains(required, name)); err != nil {
				return nil, err
			}
			continue
		}
		// A $ref with a description of its own is a one-item allOf.
		component := refName(value)
		if all := nodeContent(mapValue(value, "allOf")); component == "" && len(all) == 1 && len(nodeContent(mapValue(value, "properties"))) == 0 {
			component = refName(all[0])
		}
		object := mapValue(schemas, component)
		objectProps := mapValue(object, "properties")
		switch {
		case component == "" || object == nil:
			return nil, inlineIssue(resource, "inline: %s must be a $ref to an object component", name)
		case objectProps == nil || len(objectProps.Content) == 0:
			return nil, inlineIssue(resource, "inline: %s must be an object with fields", name)
		case mapValue(object, "allOf") != nil || mapValue(object, "anyOf") != nil:
			return nil, inlineIssue(resource, "inline: %s must be an object without allOf or anyOf", name)
		case mapValue(object, "oneOf") != nil && (mapValue(s, "oneOf") != nil || mapValue(s, "allOf") != nil || mapValue(s, "anyOf") != nil || hoisted != nil):
			return nil, inlineIssue(resource, "inline: %s has a oneOf, which moves to the resource, so the resource and the other inlined objects must have none", name)
		case slices.Contains(arms, name):
			return nil, inlineIssue(resource, "inline: %s is an arm of a oneOf group, so the response does not always have it", name)
		case !slices.Contains(required, name) && !file.Types[resource].Fields[name].Required:
			return nil, inlineIssue(resource, "inline: %s must be required, so that its fields are always in the response; when the API always returns it, state that with required: true on the line", name)
		}
		if oneOf := mapValue(object, "oneOf"); oneOf != nil {
			hoisted = oneOf
			if err := flattenRequests(doc, schemas, resource, name, file); err != nil {
				return nil, err
			}
		}
		objectRequired := stringList(mapValue(object, "required"))
		for j := 0; j+1 < len(objectProps.Content); j += 2 {
			child := objectProps.Content[j].Value
			if err := add(objectProps.Content[j], objectProps.Content[j+1], slices.Contains(objectRequired, child)); err != nil {
				return nil, err
			}
			parents[child] = overrides.InlineParent{Field: name, Schema: component}
		}
	}
	setMap(s, "properties", flat)
	if hoisted != nil {
		setMap(s, "oneOf", hoisted)
	}
	if len(flatRequired) == 0 {
		deleteMap(s, "required")
	} else {
		setMap(s, "required", stringNode(flatRequired))
	}
	return parents, nil
}

// checkRequestsFlat reports an inlined object that a Create or Update body holds, unless the
// requests rebuild it. Root inline is for an object that the response nests: the requests send its
// fields at the top level, or nest them again in an object of their own. A request that nests them
// needs a requestAs line <object>.<field> on the resource for each field of its object, such as
// keyPermissions.presets, so the generated request builds the object and no field of it is lost.
func checkRequestsFlat(doc, schemas *yaml.Node, resource string, inlined []string, file *overrides.File) error {
	ops := file.API.Operations
	if ops == nil || ops.Create == "" || ops.Update == "" {
		return inlineIssue(resource, "inline on the resource needs api.operations, which name the requests")
	}
	named := map[string]bool{}
	for name, field := range file.Types[resource].Fields {
		if field.RequestAs != "" {
			named[field.RequestAs] = true
		}
		// A skipped field is in no request, so the rebuilt object leaves it out on purpose.
		if field.Skip {
			for _, object := range inlined {
				named[object+"."+name] = true
			}
		}
	}
	for _, id := range []string{ops.Create, ops.Update} {
		_, _, op := findOperation(doc, id)
		body := bodySchema(schemas, op)
		for _, name := range inlined {
			held := mapValue(mapValue(body, "properties"), name)
			if held == nil {
				continue
			}
			// A $ref with a description of its own is a one-item allOf, as on the resource side.
			component := refName(held)
			if all := nodeContent(mapValue(held, "allOf")); component == "" && len(all) == 1 && len(nodeContent(mapValue(held, "properties"))) == 0 {
				component = refName(all[0])
			}
			props := mapValue(mapValue(schemas, component), "properties")
			if props == nil {
				props = mapValue(held, "properties")
			}
			if props == nil || len(props.Content) == 0 {
				return inlineIssue(resource, "inline: the request of %s holds %s, which has no fields to name with requestAs", id, name)
			}
			// An object with a oneOf is flattened in the requests (flattenRequests). The renderer nests
			// each field at the object, so no requestAs line is needed, and a new field of the object
			// reaches the requests with no new line.
			if mapValue(mapValue(schemas, component), "oneOf") != nil {
				continue
			}
			for i := 0; i+1 < len(props.Content); i += 2 {
				if path := name + "." + props.Content[i].Value; !named[path] {
					return inlineIssue(resource, "inline: the request of %s holds %s too; give the field of the resource that the request holds at %s a requestAs line with that path", id, name, path)
				}
			}
		}
	}
	return nil
}

// bodySchema returns the schema of the request body of op: the component that it refers to, or the
// inline schema.
func bodySchema(schemas, op *yaml.Node) *yaml.Node {
	schema := mapValue(mapValue(mapValue(mapValue(op, "requestBody"), "content"), "application/json"), "schema")
	if ref := refName(schema); ref != "" {
		return mapValue(schemas, ref)
	}
	return schema
}

// findOperation returns the path, the lower-case method, and the node of the operation with the
// operationId id, or a nil node.
func findOperation(doc *yaml.Node, id string) (string, string, *yaml.Node) {
	paths := mapValue(doc, "paths")
	if paths == nil {
		return "", "", nil
	}
	for i := 0; i+1 < len(paths.Content); i += 2 {
		item := paths.Content[i+1]
		for j := 0; j+1 < len(item.Content); j += 2 {
			op := item.Content[j+1]
			if v := mapValue(op, "operationId"); v != nil && v.Value == id {
				return paths.Content[i].Value, item.Content[j].Value, op
			}
		}
	}
	return "", "", nil
}

func setMap(m *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, scalar(key), value)
}

func deleteMap(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return
		}
	}
}

func cloneMapping(m *yaml.Node) *yaml.Node {
	out := *m
	out.Content = slices.Clone(m.Content)
	return &out
}

func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

// refName returns the component that a {$ref: '#/components/schemas/X'} node names, or "".
func refName(n *yaml.Node) string {
	ref := mapValue(n, "$ref")
	if ref == nil {
		return ""
	}
	name, _ := strings.CutPrefix(ref.Value, "#/components/schemas/")
	if name == ref.Value {
		return ""
	}
	return name
}

func nodeContent(n *yaml.Node) []*yaml.Node {
	if n == nil {
		return nil
	}
	return n.Content
}

func stringList(n *yaml.Node) []string {
	var out []string
	for _, item := range nodeContent(n) {
		out = append(out, item.Value)
	}
	return out
}

func stringNode(values []string) *yaml.Node {
	out := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, v := range values {
		out.Content = append(out.Content, scalar(v))
	}
	return out
}

// responseMapsToLists turns the response property of each responseMap field from a map of items into
// a list of the same items. The Create and Update bodies must hold the field as a list: the line
// states that the requests and the response differ in that shape and nothing else.
func responseMapsToLists(doc, schemas *yaml.Node, resource string, file *overrides.File) error {
	fields := file.ResponseMapFields()
	if len(fields) == 0 {
		return nil
	}
	ops := file.API.Operations
	if ops == nil {
		return responseMapIssue("", "responseMap needs api.operations, which name Create and Update")
	}
	properties := mapValue(mapValue(schemas, resource), "properties")
	for _, name := range fields {
		property := mapValue(properties, name)
		switch {
		case property == nil:
			return responseMapIssue(name, "the resource %s has no property %s", resource, name)
		case mapValue(property, "$ref") != nil || mapValue(property, "allOf") != nil:
			return responseMapIssue(name, "the property is a reference; the line needs a map of items written in the resource")
		case mapValue(property, "type") == nil || mapValue(property, "type").Value != "object" || mapValue(property, "additionalProperties") == nil:
			return responseMapIssue(name, "the response property is not a map of items")
		}
		for _, id := range []string{ops.Create, ops.Update} {
			_, _, op := findOperation(doc, id)
			if op == nil {
				return &shapeError{code: "OPERATION_NOT_FOUND", path: "behavior-overrides.yaml:api.operations", msg: "the contract has no operation " + id}
			}
			request := mapValue(mapValue(bodySchema(schemas, op), "properties"), name)
			if request == nil || mapValue(request, "type") == nil || mapValue(request, "type").Value != "array" {
				return responseMapIssue(name, "%s does not send the field as a list", id)
			}
		}
		list := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMap(list, "type", scalar("array"))
		setMap(list, "items", mapValue(property, "additionalProperties"))
		if description := mapValue(property, "description"); description != nil {
			setMap(list, "description", description)
		}
		// The map holds one value for each item of the list, so its count limits are the limits
		// of the list. The shared model then compares them with the limits of the requests.
		for _, limit := range responseMapCountLimits {
			if value := mapValue(property, limit.mapKey); value != nil {
				setMap(list, limit.listKey, value)
			}
		}
		setMap(properties, name, list)
	}
	return nil
}

// responseMapCountLimits maps the count limits of a response map to the limits of the same list.
var responseMapCountLimits = []struct{ mapKey, listKey string }{
	{"minProperties", "minItems"},
	{"maxProperties", "maxItems"},
}

func responseMapIssue(field, format string, args ...any) error {
	path := "behavior-overrides.yaml:types"
	if field != "" {
		path += "." + field + ".responseMap"
	}
	return &shapeError{code: "RESPONSE_MAP_UNSUPPORTED", path: path, msg: fmt.Sprintf(format, args...)}
}

// moveIDToPath moves Get and Delete from the Create path to the item path, the Create path plus the
// id, and turns the optional query parameter of the id into a required path parameter. Both
// operations must be on the path of Create, and each must have the query parameter that idInQuery
// names. An Update on the path of Create that has the same query parameter moves too, so the shared
// module sees one id in the path of Get, Update, and Delete. An Update without the parameter takes
// the id in its body, and it stays.
func moveIDToPath(doc *yaml.Node, file *overrides.File) error {
	ops := file.API.Operations
	name := file.API.IDInQuery
	file.UpdateIDInQuery = false
	createPath, _, create := findOperation(doc, ops.Create)
	if create == nil {
		return idQueryIssue("the contract has no operation %s", ops.Create)
	}
	itemPath := strings.TrimRight(createPath, "/") + "/{" + name + "}"
	paths := mapValue(doc, "paths")
	if mapValue(paths, itemPath) != nil {
		return idQueryIssue("the contract already has the path %s", itemPath)
	}
	item := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, role := range []struct {
		id, method string
		optional   bool
	}{{ops.Get, "get", false}, {ops.Delete, "delete", false}, {ops.Update, "", true}} {
		path, method, op := findOperation(doc, role.id)
		switch {
		case op == nil:
			return idQueryIssue("the contract has no operation %s", role.id)
		case role.optional:
			if path != createPath {
				continue
			}
			role.method = method
		case path != createPath || method != role.method:
			return idQueryIssue("%s is %s %s, want %s on the path of Create, %s", role.id, strings.ToUpper(method), path, strings.ToUpper(role.method), createPath)
		}
		var kept []*yaml.Node
		var query *yaml.Node
		for _, p := range nodeContent(mapValue(op, "parameters")) {
			if mapValue(p, "in") != nil && mapValue(p, "in").Value == "query" && mapValue(p, "name") != nil && mapValue(p, "name").Value == name {
				query = p
				continue
			}
			kept = append(kept, p)
		}
		if query == nil && role.optional {
			continue // Update takes the id in its body
		}
		if query == nil {
			return idQueryIssue("%s has no query parameter %s", role.id, name)
		}
		file.UpdateIDInQuery = file.UpdateIDInQuery || role.optional
		param := cloneMapping(query)
		setMap(param, "in", scalar("path"))
		setMap(param, "required", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
		op = cloneMapping(op)
		params := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: append([]*yaml.Node{param}, kept...)}
		setMap(op, "parameters", params)
		setMap(item, role.method, op)
		deleteMap(mapValue(paths, createPath), role.method)
	}
	setMap(paths, itemPath, item)
	return nil
}

func idQueryIssue(format string, args ...any) error {
	return &shapeError{code: "ID_QUERY_UNSUPPORTED", path: "behavior-overrides.yaml:api.idInQuery", msg: fmt.Sprintf(format, args...)}
}

// flattenRequests replaces the property of an inlined object in the Create and Update bodies by the
// fields of the object, and moves its oneOf to the body. The shared model reads the root oneOf
// groups of the requests and the resource, and a oneOf inside a nested object is not a root group.
// The renderer nests the fields again at the object by itself (FlattenedRequestPath), so the fields
// need no requestAs line, and a requestAs line still wins. Only an object with a oneOf is flattened,
// so released kinds keep the requests that they have. A field of the object that has the name of
// another field of the request is an issue: the flat body would have the key twice.
func flattenRequests(doc, schemas *yaml.Node, resource, name string, file *overrides.File) error {
	ops := file.API.Operations
	for _, id := range []string{ops.Create, ops.Update} {
		_, _, op := findOperation(doc, id)
		body := bodySchema(schemas, op)
		props := mapValue(body, "properties")
		held := mapValue(props, name)
		if held == nil {
			continue
		}
		component := refName(held)
		if all := nodeContent(mapValue(held, "allOf")); component == "" && len(all) == 1 && len(nodeContent(mapValue(held, "properties"))) == 0 {
			component = refName(all[0])
		}
		object := mapValue(schemas, component)
		objectProps := mapValue(object, "properties")
		if objectProps == nil {
			return inlineIssue(resource, "inline: the request of %s holds %s, which is not an object with fields", id, name)
		}
		if mapValue(body, "oneOf") != nil || mapValue(body, "allOf") != nil || mapValue(body, "anyOf") != nil {
			return inlineIssue(resource, "inline: the request of %s has a oneOf of its own, so the oneOf of %s cannot move to it", id, name)
		}
		for i := 0; i+1 < len(objectProps.Content); i += 2 {
			if field := objectProps.Content[i].Value; field != name && mapValue(props, field) != nil {
				return inlineIssue(resource, "inline: the request of %s has the field %q, and so does %s, so the flat request would have two fields with that name", id, field, name)
			}
		}
		flat := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		for i := 0; i+1 < len(props.Content); i += 2 {
			key, value := props.Content[i], props.Content[i+1]
			if key.Value != name {
				flat.Content = append(flat.Content, key, value)
				continue
			}
			flat.Content = append(flat.Content, objectProps.Content...)
		}
		setMap(body, "properties", flat)
		setMap(body, "oneOf", mapValue(object, "oneOf"))
		required := stringList(mapValue(body, "required"))
		if i := slices.Index(required, name); i >= 0 {
			required = slices.Delete(required, i, i+1)
		}
		for _, field := range stringList(mapValue(object, "required")) {
			if slices.Contains(required, field) {
				return inlineIssue(resource, "inline: the request of %s requires %q, and so does %s, so the flat request would list it twice", id, field, name)
			}
			required = append(required, field)
		}
		if len(required) == 0 {
			deleteMap(body, "required")
		} else {
			setMap(body, "required", stringNode(required))
		}
	}
	if file.FlattenedRequests == nil {
		file.FlattenedRequests = map[string]bool{}
	}
	file.FlattenedRequests[name] = true
	return nil
}
