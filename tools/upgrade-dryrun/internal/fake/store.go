package fake

import (
	"encoding/json"
	"hash/fnv"
	"maps"
	"net/http"
	"regexp"
	"sort"
	"strconv"

	"github.com/google/uuid"
)

// idNamespace makes the ids of the fake. An id depends only on the body of the Create, or on a
// name, never on the order of the requests, so two runs on the same input give the same ids, also
// when the operator creates objects in parallel.
var idNamespace = uuid.MustParse("6f1c1f5e-5b0a-4c55-9d6a-2c0f3f0a7d11")

// serverTime is the time that the fake writes into server-owned time fields.
const serverTime = "2026-01-01T00:00:00Z"

// newID returns a new id for an object of the kind, made from the body of its Create, so the id
// does not depend on the order of the requests. Two values of a body differ in each run, and are
// left out: the idempotency key (requestId), which comes from the UID of the CR, and a random UUID
// (version 4), such as the one that the operator makes for a webhook. Two objects with one body
// get different ids by their count; their order can differ between runs, so their ids can too.
// The caller holds the lock.
func (s *Server) newID(kind string, body map[string]any) string {
	data, err := json.Marshal(withoutRequestID(body))
	if err != nil {
		data = []byte("<unprintable>")
	}
	text := kind + "/" + randomUUID.ReplaceAllString(string(data), "<uuid>")
	s.created[text]++
	return uuid.NewSHA1(idNamespace, []byte(text+"#"+strconv.Itoa(s.created[text]))).String()
}

// randomUUID matches a version 4 UUID. The ids of the fake are version 5.
var randomUUID = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}`)

// withoutRequestID returns a copy of a body without its requestId fields, at any depth.
func withoutRequestID(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if key != "requestId" && key != "request_id" {
				out[key] = withoutRequestID(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = withoutRequestID(item)
		}
		return out
	}
	return value
}

// nameID returns the id of an object that a CR looks up by name.
func nameID(kind, name string) string {
	return uuid.NewSHA1(idNamespace, []byte("name/"+kind+"/"+name)).String()
}

// ExternalID is the numeric id that the fake gives the object with the id, beside it, such as the
// externalId of a webhook.
func ExternalID(id string) int64 {
	return numericID(id)
}

// numericID returns a positive number that is safe in JSON, made from the text.
func numericID(text string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(text))
	return int64(h.Sum64() & (1<<53 - 1))
}

// put stores an object. The caller holds the lock.
func (s *Server) put(kind, id string, object map[string]any) {
	if s.objects[kind] == nil {
		s.objects[kind] = map[string]any{}
	}
	s.objects[kind][id] = object
}

// get returns a stored object. The caller holds the lock.
func (s *Server) get(kind, id string) (map[string]any, bool) {
	object, ok := s.objects[kind][id]
	if !ok {
		return nil, false
	}
	return object.(map[string]any), true
}

// removed answers a Delete: 404 for an object that is not there, as the API does.
func removed(found bool) (int, any) {
	if !found {
		return notFound()
	}
	return ok(map[string]any{})
}

// remove deletes the object and tells whether it was there. The caller holds the lock.
func (s *Server) remove(kind, id string) bool {
	_, found := s.objects[kind][id]
	delete(s.objects[kind], id)
	return found
}

// list returns the stored objects of the kind, ordered by id. The caller holds the lock.
func (s *Server) list(kind string) []map[string]any {
	ids := make([]string, 0, len(s.objects[kind]))
	for id := range s.objects[kind] {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		out = append(out, s.objects[kind][id].(map[string]any))
	}
	return out
}

// resource returns the resource of a request body. Some SDK versions wrap it in one property, such
// as {"slo": {...}}; others send it as the body.
func resource(body map[string]any, key string) map[string]any {
	if value, ok := body[key].(map[string]any); ok {
		return maps.Clone(value)
	}
	return maps.Clone(body)
}

// object returns body[key] as an object, or an empty object.
func object(body map[string]any, key string) map[string]any {
	if value, ok := body[key].(map[string]any); ok {
		return maps.Clone(value)
	}
	return map[string]any{}
}

// stringField returns body[key] as a string, or "".
func stringField(body map[string]any, key string) string {
	value, _ := body[key].(string)
	return value
}

func notFound() (int, any) {
	return http.StatusNotFound, map[string]any{"code": 5, "message": "not found"}
}

func badRequest(message string) (int, any) {
	return http.StatusBadRequest, map[string]any{"code": 3, "message": message}
}

func ok(response any) (int, any) {
	return http.StatusOK, response
}

// Objects returns a copy of the stored objects: kind -> id -> JSON of the object.
func (s *Server) Objects() map[string]map[string]json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]map[string]json.RawMessage{}
	for kind, objects := range s.objects {
		out[kind] = map[string]json.RawMessage{}
		for id, object := range objects {
			data, err := json.Marshal(object)
			if err != nil {
				data = json.RawMessage(`"<unprintable>"`)
			}
			out[kind][id] = data
		}
	}
	return out
}
