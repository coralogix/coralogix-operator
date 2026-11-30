// Copyright 2026 Coralogix Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package baseline

import (
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strings"
	"sync"
)

const (
	ipAccessPath = "/aaa/team-sec-ip-access/v1"

	ipAccessSupportEnabled     = "CORALOGIX_CUSTOMER_SUPPORT_ACCESS_ENABLED"
	ipAccessSupportDisabled    = "CORALOGIX_CUSTOMER_SUPPORT_ACCESS_DISABLED"
	ipAccessSupportUnspecified = "CORALOGIX_CUSTOMER_SUPPORT_ACCESS_UNSPECIFIED"

	// ipAccessFakeTeam is the id of the IP access settings of the team of the fake. The real API
	// derives it from the team of the API key, so it is the same for every call of the team.
	ipAccessFakeTeam = "6a1c2f0e-3b7d-4c55-9d1e-0a8f5b2c7e91"

	ipAccessOtherTeam = "00000000-0000-4000-8000-0000000000b2"
)

// ipAccessEntry is one entry that the team holds. The API gives each one an id of its own.
type ipAccessEntry struct {
	name    string
	ipRange string
	enabled bool
}

// ipAccessFake keeps the remote state that the controller can change. A team has one set of IP
// access settings, and its id is the same for every call, so the settings always exist: GET never
// answers 404, and DELETE only clears the entries and keeps the support access.
type ipAccessFake struct {
	mu      sync.Mutex
	support string
	entries map[string]ipAccessEntry
	forced  map[string]forcedAnswer
}

func newIPAccessFake() apiFake {
	return &ipAccessFake{support: ipAccessSupportDisabled, entries: map[string]ipAccessEntry{}, forced: map[string]forcedAnswer{}}
}

func (f *ipAccessFake) answerNext(method string, status int, body any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.forced[method] = forcedAnswer{status: status, body: body}
}

// set replaces the settings that the team holds, as a change outside the operator does.
func (f *ipAccessFake) set(support string, entries ...ipAccessEntry) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.support = support
	f.entries = map[string]ipAccessEntry{}
	for _, entry := range entries {
		f.entries[newUUID()] = entry
	}
}

// snapshot is what the team holds, without the ids of the entries, which change on each write.
func (f *ipAccessFake) snapshot() map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	list := make([]any, 0, len(f.entries))
	for _, entry := range f.sortedEntries() {
		list = append(list, map[string]any{"name": entry.name, "ipRange": entry.ipRange, "enabled": entry.enabled})
	}
	return map[string]any{"enableCoralogixCustomerSupportAccess": f.support, "ipAccess": list}
}

func (f *ipAccessFake) sortedEntries() []ipAccessEntry {
	out := make([]ipAccessEntry, 0, len(f.entries))
	for _, entry := range f.entries {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ipRange != out[j].ipRange {
			return out[i].ipRange < out[j].ipRange
		}
		return out[i].name < out[j].name
	})
	return out
}

func (f *ipAccessFake) handle(method, path string, query url.Values, body any) (int, any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if forced, ok := f.forced[method]; ok {
		delete(f.forced, method)
		return forced.status, forced.body
	}
	if path != ipAccessPath {
		return routeNotFound()
	}
	switch method {
	case http.MethodGet:
		if status, answer := f.checkID(query.Get("id")); status != 0 {
			return status, answer
		}
		return http.StatusOK, map[string]any{"settings": f.settings(f.support)}
	case http.MethodPost:
		return f.create(body)
	case http.MethodPut:
		return f.replace(body)
	case http.MethodDelete:
		if status, answer := f.checkID(query.Get("id")); status != 0 {
			return status, answer
		}
		f.entries = map[string]ipAccessEntry{}
		return http.StatusOK, map[string]any{}
	}
	return routeNotFound()
}

// checkID answers 403 for an id that is not the id of the team. An empty id means the team of the
// API key.
func (f *ipAccessFake) checkID(id string) (int, any) {
	if id == "" || id == ipAccessFakeTeam {
		return 0, nil
	}
	return ipAccessError(http.StatusForbidden, "Permission Denied: Request ID does not match authenticated company")
}

// create answers 409 when the team already has entries. A team that holds the settings with no
// entry takes a create.
func (f *ipAccessFake) create(body any) (int, any) {
	if len(f.entries) > 0 {
		return ipAccessError(http.StatusConflict, "Already Exists: Company already has IP access settings. Use replace method to update.")
	}
	return f.write(body)
}

func (f *ipAccessFake) replace(body any) (int, any) {
	in, _ := body.(map[string]any)
	id, _ := in["id"].(string)
	if status, answer := f.checkID(id); status != 0 {
		return status, answer
	}
	return f.write(body)
}

// write replaces the entries. A support access that the request leaves out, or sends as
// unspecified, keeps the stored value, but the answer repeats the value of the request.
func (f *ipAccessFake) write(body any) (int, any) {
	in, _ := body.(map[string]any)
	entries := map[string]ipAccessEntry{}
	var ranges []netip.Prefix
	items, _ := in["ipAccess"].([]any)
	for _, item := range items {
		m, _ := item.(map[string]any)
		name, _ := m["name"].(string)
		text, _ := m["ipRange"].(string)
		prefix, ok := parseIPRange(text)
		if !ok {
			return apiError(http.StatusBadRequest, "Invalid IP range format")
		}
		for _, other := range ranges {
			if prefix.Overlaps(other) {
				return apiError(http.StatusBadRequest, fmt.Sprintf("IP range %s overlaps with %s", other, prefix))
			}
		}
		ranges = append(ranges, prefix)
		enabled, _ := m["enabled"].(bool)
		entries[newUUID()] = ipAccessEntry{name: name, ipRange: text, enabled: enabled}
	}
	asked, _ := in["enableCoralogixCustomerSupportAccess"].(string)
	switch asked {
	case "", ipAccessSupportUnspecified:
		asked = ipAccessSupportUnspecified
	case ipAccessSupportEnabled, ipAccessSupportDisabled:
		f.support = asked
	default:
		return apiError(http.StatusBadRequest, fmt.Sprintf("invalid value for enum field enableCoralogixCustomerSupportAccess: %q", asked))
	}
	f.entries = entries
	return http.StatusOK, map[string]any{"settings": f.settings(asked)}
}

// parseIPRange reads an IPv4 range in CIDR notation, or an IPv4 address.
func parseIPRange(text string) (netip.Prefix, bool) {
	if !strings.Contains(text, "/") {
		addr, err := netip.ParseAddr(text)
		if err != nil || !addr.Is4() {
			return netip.Prefix{}, false
		}
		return netip.PrefixFrom(addr, 32), true
	}
	prefix, err := netip.ParsePrefix(text)
	if err != nil || !prefix.Addr().Is4() {
		return netip.Prefix{}, false
	}
	return prefix, true
}

// settings is the settings of the team. The entries are a map from the id of an entry.
func (f *ipAccessFake) settings(support string) map[string]any {
	entries := map[string]any{}
	for id, entry := range f.entries {
		entries[id] = map[string]any{"name": entry.name, "ipRange": entry.ipRange, "enabled": entry.enabled, "scopes": []any{}}
	}
	return map[string]any{"id": ipAccessFakeTeam, "ipAccess": entries, "enableCoralogixCustomerSupportAccess": support}
}

// ipAccessError is an error answer with the text of the API, which names the reason of the status
// in its own words.
func ipAccessError(status int, message string) (int, any) {
	return status, map[string]any{"code": status, "message": message}
}
