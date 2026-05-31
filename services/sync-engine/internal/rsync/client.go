package rsync

import (
	"context"
	"log/slog"
)

type Client struct {
	log *slog.Logger
}

func NewClient(log *slog.Logger) *Client {
	return &Client{log: log}
}

func (c *Client) Check(ctx context.Context) error {
	c.log.Debug("rsync client check", "active", ctx.Err() == nil)
	return nil
}
