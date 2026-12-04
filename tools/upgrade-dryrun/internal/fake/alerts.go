package fake

import "net/http"

// Alert definitions API (alert_definitions_service).
//
//	POST   <base>        {alertDefProperties, ...}      -> {alertDef}
//	PUT    <base>        {id, alertDefProperties, ...}  -> {alertDef}
//	GET    <base>/{id}                                  -> {alertDef}
//	DELETE <base>/{id}                                  -> {}
//	GET    <base>                                       -> {alertDefs}
//
// AlertKind is the kind of the alerts in the store.
const AlertKind = "alert"

// alertBasePaths are the paths of the API: SDKs before v1.9.4 (operator v2.0.x) call
// "alerts-general"; later ones call "alerts". Both reach the same store.
var alertBasePaths = []string{"/alerts/alerts/v3", "/alerts/alerts-general/v3"}

func alertRoutes(s *Server) []route {
	var routes []route
	for _, base := range alertBasePaths {
		routes = append(routes, alertRoutesAt(s, base)...)
	}
	return routes
}

func alertRoutesAt(s *Server, base string) []route {
	return []route{
		{http.MethodPost, base, func(_ map[string]string, body map[string]any) (int, any) {
			def := alertDef(s.newID(AlertKind, body), body)
			s.put(AlertKind, def["id"].(string), def)
			return ok(map[string]any{"alertDef": def})
		}},
		{http.MethodPut, base, func(_ map[string]string, body map[string]any) (int, any) {
			id := stringField(body, "id")
			if _, found := s.get(AlertKind, id); !found {
				return notFound()
			}
			def := alertDef(id, body)
			s.put(AlertKind, id, def)
			return ok(map[string]any{"alertDef": def})
		}},
		{http.MethodGet, base + "/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			def, found := s.get(AlertKind, params["id"])
			if !found {
				return notFound()
			}
			return ok(map[string]any{"alertDef": def})
		}},
		{http.MethodDelete, base + "/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			return removed(s.remove(AlertKind, params["id"]))
		}},
		{http.MethodGet, base, func(_ map[string]string, _ map[string]any) (int, any) {
			defs := []any{}
			for _, def := range s.list(AlertKind) {
				defs = append(defs, def)
			}
			// An Alert can name another alert of the backend, which no CR creates.
			for _, name := range s.names {
				defs = append(defs, map[string]any{
					"id":                 nameID(AlertKind, name),
					"alertDefProperties": map[string]any{"name": name},
				})
			}
			return ok(map[string]any{"alertDefs": defs})
		}},
	}
}

// alertDef is the stored alert: the properties that the operator sent, and the server fields.
func alertDef(id string, body map[string]any) map[string]any {
	return map[string]any{
		"id":                 id,
		"alertDefProperties": object(body, "alertDefProperties"),
		"alertVersionId":     id,
		"createdTime":        serverTime,
		"updatedTime":        serverTime,
	}
}
