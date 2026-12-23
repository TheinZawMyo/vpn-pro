package routes

import (
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/nodeapi"
	"app/handlers/payments"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/webhooks/payments/{provider}", payments.ProviderWebhook).
		Limits(web.Limits{Body: 64 << 10, Fields: 100}).
		Timeout(10 * time.Second)

	node := route.Prefix("/node/v1").Limits(web.Limits{Body: 64 << 10, Fields: 100}).Timeout(10 * time.Second)
	node.Post("/heartbeat", nodeapi.Heartbeat)
	node.Post("/commands/{command_id}/result", nodeapi.CommandResult)
	node.Get("/nodes/{node_id}/desired-state", nodeapi.DesiredState)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
