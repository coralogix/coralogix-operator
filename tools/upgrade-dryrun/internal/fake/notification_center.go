package fake

import (
	"maps"
	"net/http"
	"strings"
)

// Notification center APIs (connectors_service, presets_service). An Alert reads the id of a
// connector or a preset from the status of its CR, or takes a backend id as it is.
//
//	POST   /notifications/notification-center/v1/connectors             {connector} -> {connector}
//	PUT    /notifications/notification-center/v1/connectors             {connector} -> {connector}
//	PATCH  /notifications/notification-center/v1/connectors/{id}?update_mask=...  connector -> connector
//	GET    /notifications/notification-center/v1/connectors/{id}                    -> {connector}
//	DELETE /notifications/notification-center/v1/connectors/{id}                    -> {}
//	GET    /notifications/notification-center/v1/connectors                         -> {connectors}
//	POST   /notifications/notification-center/v1/presets:createCustom   {preset}    -> {preset}
//	PUT    /notifications/notification-center/v1/presets:replaceCustom  {preset}    -> {preset}
//	GET    /notifications/notification-center/v1/presets/{id}                       -> {preset}
//	DELETE /notifications/notification-center/v1/presets/custom/{id}                -> {}
//
// Newer SDKs update a connector with the PATCH, older ones with the PUT. Both write one store.
// Older SDKs (operator v2.3.1 and before) create and replace a preset on /presets/custom, with the
// same bodies. Both paths write one store.
const (
	connectorKind = "connector"
	presetKind    = "preset"
	ncBase        = "/notifications/notification-center/v1"
)

func notificationCenterRoutes(s *Server) []route {
	connectors := wrapped{server: s, kind: connectorKind, wrapper: "connector"}
	presets := wrapped{server: s, kind: presetKind, wrapper: "preset"}
	return []route{
		{http.MethodPost, ncBase + "/connectors", connectors.create},
		{http.MethodPut, ncBase + "/connectors", connectors.replace},
		{http.MethodPatch, ncBase + "/connectors/{id}", connectors.patch},
		{http.MethodGet, ncBase + "/connectors/{id}", connectors.read},
		{http.MethodDelete, ncBase + "/connectors/{id}", connectors.remove},
		{http.MethodGet, ncBase + "/connectors", connectors.listAs("connectors")},
		{http.MethodPost, ncBase + "/presets:createCustom", presets.create},
		{http.MethodPut, ncBase + "/presets:replaceCustom", presets.replace},
		{http.MethodPost, ncBase + "/presets/custom", presets.create},
		{http.MethodPut, ncBase + "/presets/custom", presets.replace},
		{http.MethodGet, ncBase + "/presets/{id}", presets.read},
		{http.MethodDelete, ncBase + "/presets/custom/{id}", presets.remove},
	}
}

// wrapped answers an API whose bodies hold the resource in one property, such as {"connector": {...}},
// with the id in the resource.
type wrapped struct {
	server  *Server
	kind    string
	wrapper string
}

func (w wrapped) create(_ map[string]string, body map[string]any) (int, any) {
	item := resource(body, w.wrapper)
	item["id"] = w.server.newID(w.kind, body)
	w.server.put(w.kind, item["id"].(string), item)
	return ok(map[string]any{w.wrapper: item})
}

func (w wrapped) replace(_ map[string]string, body map[string]any) (int, any) {
	item := resource(body, w.wrapper)
	id := stringField(item, "id")
	if _, found := w.server.get(w.kind, id); !found {
		return notFound()
	}
	w.server.put(w.kind, id, item)
	return ok(map[string]any{w.wrapper: item})
}

// patch answers an update with the id in the path, a flat body, and an update mask of top-level
// field names. A field in the mask takes its body value, or is cleared when the body leaves it out.
// A field outside the mask keeps its stored value. The answer is the resource itself.
func (w wrapped) patch(params map[string]string, body map[string]any) (int, any) {
	item, found := w.server.get(w.kind, params["id"])
	if !found {
		return notFound()
	}
	// The SDK sends the proto name; the gateway also accepts the JSON name.
	mask := params["?update_mask"]
	if mask == "" {
		mask = params["?updateMask"]
	}
	if mask == "" || mask == "*" {
		return badRequest("updateMask must name the fields to update")
	}
	item = maps.Clone(item)
	for _, field := range strings.Split(mask, ",") {
		if value, ok := body[field]; ok {
			item[field] = value
		} else {
			delete(item, field)
		}
	}
	w.server.put(w.kind, params["id"], item)
	return ok(item)
}

func (w wrapped) read(params map[string]string, _ map[string]any) (int, any) {
	item, found := w.server.get(w.kind, params["id"])
	if !found {
		return notFound()
	}
	return ok(map[string]any{w.wrapper: item})
}

func (w wrapped) remove(params map[string]string, _ map[string]any) (int, any) {
	return removed(w.server.remove(w.kind, params["id"]))
}

func (w wrapped) listAs(key string) handler {
	return func(_ map[string]string, _ map[string]any) (int, any) {
		items := []any{}
		for _, item := range w.server.list(w.kind) {
			items = append(items, item)
		}
		return ok(map[string]any{key: items})
	}
}
