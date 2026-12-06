package httpapi

import (
	"context"
	"time"

	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/webhook"
)

type contactRow = store.Contact

func contextTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}

func deliveryRecord(event string, res webhook.Result) store.WebhookDelivery {
	d := store.WebhookDelivery{Event: event, StatusCode: res.StatusCode, DurationMS: int(res.Duration.Milliseconds())}
	if res.Err != nil {
		d.Error = res.Err.Error()
	}
	return d
}
