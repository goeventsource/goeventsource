package goeventsourcetestintegration

import (
	"context"

	"github.com/goeventsource/goeventsource"
)

type Projector struct {
	Events []goeventsource.Event
}

func (p *Projector) Project(_ context.Context, evs ...goeventsource.Event) error {
	p.Events = append(p.Events, evs...)
	return nil
}
