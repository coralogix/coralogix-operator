package fake

import "net/http"

// SLO API (slos_service). An Alert reads the id of an SLO, from the status of the SLO CR or from
// the list.
//
//	POST   /slo/slos/v1        {slo}  -> {slo}
//	PUT    /slo/slos/v1        {slo}  -> {slo}
//	GET    /slo/slos/v1/{id}          -> {slo}
//	DELETE /slo/slos/v1/{id}          -> {}
//	GET    /slo/slos/v1               -> {slos}
const sloKind = "slo"

// sloTimeFrame is a valid time frame, for the SLOs of the backend that no CR creates.
const sloTimeFrame = "SLO_TIME_FRAME_7_DAYS"

func sloRoutes(s *Server) []route {
	return []route{
		{http.MethodPost, "/slo/slos/v1", func(_ map[string]string, body map[string]any) (int, any) {
			slo := resource(body, "slo")
			slo["id"] = s.newID(sloKind, body)
			s.put(sloKind, slo["id"].(string), slo)
			return ok(map[string]any{"slo": slo})
		}},
		{http.MethodPut, "/slo/slos/v1", func(_ map[string]string, body map[string]any) (int, any) {
			slo := resource(body, "slo")
			id := stringField(slo, "id")
			if _, found := s.get(sloKind, id); !found {
				return notFound()
			}
			s.put(sloKind, id, slo)
			return ok(map[string]any{"slo": slo})
		}},
		{http.MethodGet, "/slo/slos/v1/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			slo, found := s.get(sloKind, params["id"])
			if !found {
				return notFound()
			}
			return ok(map[string]any{"slo": slo})
		}},
		{http.MethodDelete, "/slo/slos/v1/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			return removed(s.remove(sloKind, params["id"]))
		}},
		{http.MethodGet, "/slo/slos/v1", func(_ map[string]string, _ map[string]any) (int, any) {
			slos := []any{}
			for _, slo := range s.list(sloKind) {
				slos = append(slos, slo)
			}
			// An Alert can name an SLO of the backend, which no CR creates.
			for _, name := range s.names {
				slos = append(slos, map[string]any{
					"id":           nameID(sloKind, name),
					"name":         name,
					"sloTimeFrame": sloTimeFrame,
				})
			}
			return ok(map[string]any{"slos": slos})
		}},
	}
}
