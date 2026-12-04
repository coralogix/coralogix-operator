package fake

import (
	"maps"
	"net/http"
)

// Outgoing webhooks API (outgoing_webhooks_service). An Alert reads the numeric externalId of a
// webhook, from the status of the OutboundWebhook CR or from the list.
//
//	POST   /integrations/webhooks/v1       {data}      -> {id}
//	PUT    /integrations/webhooks/v1       {id, data}  -> {}
//	GET    /integrations/webhooks/v1/{id}              -> {webhook}
//	DELETE /integrations/webhooks/v1/{id}              -> {}
//	GET    /integrations/webhooks/v1                   -> {deployed}
const webhookKind = "webhook"

// webhookTypeGeneric is a valid webhook type, for a webhook whose data names none.
const webhookTypeGeneric = "GENERIC"

func webhookRoutes(s *Server) []route {
	return []route{
		{http.MethodPost, "/integrations/webhooks/v1", func(_ map[string]string, body map[string]any) (int, any) {
			id := s.newID(webhookKind, body)
			s.put(webhookKind, id, webhook(id, object(body, "data")))
			return ok(map[string]any{"id": id})
		}},
		{http.MethodPut, "/integrations/webhooks/v1", func(_ map[string]string, body map[string]any) (int, any) {
			id := stringField(body, "id")
			if _, found := s.get(webhookKind, id); !found {
				return notFound()
			}
			s.put(webhookKind, id, webhook(id, object(body, "data")))
			return ok(map[string]any{})
		}},
		{http.MethodGet, "/integrations/webhooks/v1/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			hook, found := s.get(webhookKind, params["id"])
			if !found {
				return notFound()
			}
			return ok(map[string]any{"webhook": webhookView(hook)})
		}},
		{http.MethodDelete, "/integrations/webhooks/v1/{id}", func(params map[string]string, _ map[string]any) (int, any) {
			return removed(s.remove(webhookKind, params["id"]))
		}},
		{http.MethodGet, "/integrations/webhooks/v1", func(_ map[string]string, _ map[string]any) (int, any) {
			deployed := []any{}
			for _, hook := range s.list(webhookKind) {
				deployed = append(deployed, webhookSummary(webhookView(hook)))
			}
			// An Alert can name a webhook of the backend, which no CR creates.
			for _, name := range s.names {
				id := nameID(webhookKind, name)
				deployed = append(deployed, webhookSummary(webhookView(webhook(id, map[string]any{"name": name}))))
			}
			return ok(map[string]any{"deployed": deployed})
		}},
	}
}

// webhook is the stored webhook: the data that the operator sent, and the server fields. It holds
// no default, so the comparison of the stored objects shows only what the operator sent.
func webhook(id string, data map[string]any) map[string]any {
	hook := data
	hook["id"] = id
	hook["externalId"] = numericID(id)
	hook["createdAt"] = serverTime
	hook["updatedAt"] = serverTime
	return hook
}

// webhookView is a stored webhook as the API returns it, with the fields that it requires.
func webhookView(hook map[string]any) map[string]any {
	view := maps.Clone(hook)
	if _, found := view["name"]; !found {
		view["name"] = ""
	}
	if stringField(view, "type") == "" {
		view["type"] = webhookTypeGeneric
	}
	return view
}

func webhookSummary(hook map[string]any) map[string]any {
	return map[string]any{
		"id":         hook["id"],
		"externalId": hook["externalId"],
		"name":       hook["name"],
		"type":       hook["type"],
		"createdAt":  hook["createdAt"],
		"updatedAt":  hook["updatedAt"],
	}
}
