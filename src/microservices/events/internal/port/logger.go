package port

import "context"

type ConsumedEventLogger interface {
	Log(ctx context.Context, msg ConsumedMessage) error
}
