// Package fake is a local stand-in for the Coralogix management API.
//
// It stores what the operator writes, answers so that the operator continues, and records each
// request. It knows only the endpoints that the checked kinds call. Any other endpoint answers
// 501, and the record marks the request as unsupported, so a gap is visible and never reads as
// "no change".
package fake

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// basePathPrefix starts the path of every OpenAPI management call. The API version follows it:
// newer SDKs call "/mgmt/openapi/5", older ones "/mgmt/openapi/3". The fake routes on the path after
// the version, and records the full path.
const basePathPrefix = "/mgmt/openapi/"

// Server is the fake API. Start it with Start, and stop it with Close.
type Server struct {
	mu       sync.Mutex
	phase    string
	records  []Record
	objects  map[string]map[string]any // kind -> id -> stored object
	names    []string                  // names that CRs look up in the backend
	created  map[string]int            // Create bodies -> how many times the fake got each one
	apiKey   string                    // the key that a request must carry; "" accepts any request
	last     time.Time                 // when the last request arrived
	routes   []route
	listener net.Listener
	http     *http.Server
}

// Record is one request that the fake received.
type Record struct {
	Phase  string `json:"phase"`
	Method string `json:"method"`
	// Host is the host of the request without the port, such as "api.localhost".
	Host  string `json:"host"`
	Path  string `json:"path"`
	Query string `json:"query,omitempty"`
	// Auth is the form of the Authorization header, with the key replaced by "<key>", such as
	// "Bearer <key>". The record never holds a key.
	Auth        string          `json:"auth,omitempty"`
	ContentType string          `json:"contentType,omitempty"`
	Body        json.RawMessage `json:"body,omitempty"`
	// ID is the id of the remote object of the request: the id of the path, of the body, or of
	// the response (the new id of a Create).
	ID          string `json:"id,omitempty"`
	Status      int    `json:"status"`
	Unsupported bool   `json:"unsupported,omitempty"`
}

// IsWrite tells whether the request changes remote state.
func (r Record) IsWrite() bool {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// New returns a fake that answers backend name lookups for the given names.
func New(names []string) *Server {
	s := &Server{objects: map[string]map[string]any{}, names: names, created: map[string]int{}}
	s.routes = append(s.routes, alertRoutes(s)...)
	s.routes = append(s.routes, webhookRoutes(s)...)
	s.routes = append(s.routes, sloRoutes(s)...)
	s.routes = append(s.routes, notificationCenterRoutes(s)...)
	return s
}

// RequireKey makes the fake answer 401 to a request whose Authorization header does not hold the
// key, as the real API does. The operator gets a dummy key, so a version that stops sending it, or
// sends it in another header, fails visibly.
func (s *Server) RequireKey(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.apiKey = key
}

// Start listens on a free port of 127.0.0.1 with the given certificate.
func (s *Server) Start(cert tls.Certificate) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	s.listener = listener
	s.http = &http.Server{
		Handler:   s,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12},
		// A client that does not trust the certificate fails its handshake; the operator reports
		// that, so the server log stays quiet.
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go func() { _ = s.http.ServeTLS(listener, "", "") }()
	return nil
}

// Port is the port that the fake listens on.
func (s *Server) Port() int {
	return s.listener.Addr().(*net.TCPAddr).Port
}

// Close stops the fake.
func (s *Server) Close() error {
	if s.http == nil {
		return nil
	}
	return s.http.Close()
}

// SetPhase tags the requests that follow with the phase name.
func (s *Server) SetPhase(phase string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phase = phase
}

// LastRequest is when the last request arrived; zero before the first one.
func (s *Server) LastRequest() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

// Records returns a copy of the record.
func (s *Server) Records() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Record(nil), s.records...)
}

// route answers one method on one path pattern. A pattern segment "{id}" matches any segment.
// handler answers one request: the status and the JSON body. params holds the path segments by
// name, and each query parameter under "?" and its name, such as "?update_mask".
type handler = func(params map[string]string, body map[string]any) (int, any)

type route struct {
	method  string
	pattern string
	handle  handler
}

func (s *Server) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Every request counts as activity, also one that the fake refuses.
	s.mu.Lock()
	s.last = time.Now()
	s.mu.Unlock()
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	rec := s.newRecord(req, raw)

	var body map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			rec.Status = http.StatusBadRequest
			s.add(rec)
			http.Error(w, "body is not a JSON object", http.StatusBadRequest)
			return
		}
	}

	var response any
	s.mu.Lock()
	s.last = time.Now()
	if s.apiKey != "" && !strings.Contains(req.Header.Get("Authorization"), s.apiKey) {
		rec.Status, response = http.StatusUnauthorized, map[string]any{"message": "no API key"}
	} else {
		var params map[string]string
		var found bool
		rec.Status, response, params, found = s.dispatch(req.Method, RoutePath(rec.Path), req.URL.Query(), body)
		rec.Unsupported = !found
		rec.ID = objectID(params, body, response)
	}
	s.records = append(s.records, rec)
	s.mu.Unlock()

	data, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "encode the response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(rec.Status)
	_, _ = w.Write(data)
}

func (s *Server) dispatch(method, path string, query url.Values, body map[string]any) (int, any, map[string]string, bool) {
	for _, r := range s.routes {
		if r.method != method {
			continue
		}
		if params, ok := match(r.pattern, path); ok {
			for name := range query {
				params["?"+name] = query.Get(name)
			}
			status, response := r.handle(params, body)
			return status, response, params, true
		}
	}
	return http.StatusNotImplemented, map[string]any{"message": "the fake does not support this endpoint"}, nil, false
}

// newRecord starts the record of a request. It holds no secret: the key is replaced.
func (s *Server) newRecord(req *http.Request, raw []byte) Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	host := req.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	auth := req.Header.Get("Authorization")
	if s.apiKey != "" {
		auth = strings.ReplaceAll(auth, s.apiKey, "<key>")
	}
	if auth != "" && !strings.Contains(auth, "<key>") {
		auth = "<other>" // an unknown value is never recorded
	}
	rec := Record{
		Phase:       s.phase,
		Method:      req.Method,
		Host:        host,
		Path:        req.URL.Path,
		Query:       req.URL.RawQuery,
		Auth:        auth,
		ContentType: req.Header.Get("Content-Type"),
	}
	if len(raw) > 0 {
		rec.Body = append(json.RawMessage(nil), raw...)
	}
	return rec
}

func (s *Server) add(rec Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, rec)
}

// objectID is the id of the remote object of a request: the id of the path, of the body, or of
// the response.
func objectID(params map[string]string, body map[string]any, response any) string {
	if id := params["id"]; id != "" {
		return id
	}
	if id := idIn(body); id != "" {
		return id
	}
	if m, ok := response.(map[string]any); ok {
		return idIn(m)
	}
	return ""
}

// idIn returns the "id" of an object, or of its only property when that is an object, as in
// {"slo": {"id": ...}}.
func idIn(m map[string]any) string {
	if id := stringField(m, "id"); id != "" {
		return id
	}
	if len(m) == 1 {
		for _, value := range m {
			if inner, ok := value.(map[string]any); ok {
				return stringField(inner, "id")
			}
		}
	}
	return ""
}

// RoutePath removes "/mgmt/openapi/<version>" from the path.
func RoutePath(path string) string {
	rest, found := strings.CutPrefix(path, basePathPrefix)
	if !found {
		return path
	}
	if i := strings.Index(rest, "/"); i >= 0 {
		return rest[i:]
	}
	return "/"
}

// match compares a path with a pattern such as "/alerts/alerts/v3/{id}".
func match(pattern, path string) (map[string]string, bool) {
	want := strings.Split(strings.Trim(pattern, "/"), "/")
	got := strings.Split(strings.Trim(path, "/"), "/")
	if len(want) != len(got) {
		return nil, false
	}
	params := map[string]string{}
	for i := range want {
		if strings.HasPrefix(want[i], "{") && strings.HasSuffix(want[i], "}") {
			params[strings.Trim(want[i], "{}")] = got[i]
			continue
		}
		if want[i] != got[i] {
			return nil, false
		}
	}
	return params, true
}
