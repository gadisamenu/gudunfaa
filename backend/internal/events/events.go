// Package events delivers domain events between modules.
//
// Publish runs inside the caller's transaction: it writes the event to
// events_log and enqueues one River job per subscriber, so an event exists
// if and only if the change committed (transactional outbox). Handlers run
// in the worker process and must be idempotent, since jobs can be retried.
package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"hambaa/internal/events/eventsdb"
)

type Type string

const (
	ItemPublished  Type = "item.published"
	ItemChanged    Type = "item.changed"
	ItemRemoved    Type = "item.removed"
	ConsentChanged Type = "consent.changed"
	MediaUploaded  Type = "media.uploaded"
	// ItemPurged follows the D8 purge: every module deletes what it holds about the item.
	ItemPurged Type = "item.purged"
)

const Queue = "events"

type Event struct {
	ID         uuid.UUID       `json:"id"`
	Type       Type            `json:"type"`
	ItemType   string          `json:"item_type"`
	ItemID     uuid.UUID       `json:"item_id"`
	Data       json.RawMessage `json:"data,omitempty"`
	OccurredAt time.Time       `json:"occurred_at"`
}

type Handler func(ctx context.Context, e Event) error

type subscriber struct {
	name    string
	handler Handler
}

type Bus struct {
	client *river.Client[pgx.Tx]
	subs   map[Type][]subscriber
	byName map[string]Handler
}

func NewBus() *Bus {
	return &Bus{subs: map[Type][]subscriber{}, byName: map[string]Handler{}}
}

// Subscribe must be called identically in every process (API and worker),
// because publishers enqueue per subscriber name.
func (b *Bus) Subscribe(name string, h Handler, types ...Type) {
	b.byName[name] = h
	for _, t := range types {
		b.subs[t] = append(b.subs[t], subscriber{name: name, handler: h})
	}
}

func (b *Bus) SetClient(c *river.Client[pgx.Tx]) { b.client = c }

func (b *Bus) RegisterWorkers(w *river.Workers) {
	river.AddWorker(w, &deliveryWorker{bus: b})
}

func (b *Bus) Publish(ctx context.Context, tx pgx.Tx, e Event) error {
	if b.client == nil {
		return fmt.Errorf("events: bus has no river client")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	e.ID, e.OccurredAt = id, time.Now().UTC()
	if e.Data == nil {
		e.Data = json.RawMessage(`{}`)
	}

	err = eventsdb.New(tx).InsertEvent(ctx, eventsdb.InsertEventParams{
		ID: e.ID, Type: string(e.Type), ItemType: e.ItemType, ItemID: e.ItemID, Data: e.Data, OccurredAt: e.OccurredAt,
	})
	if err != nil {
		return fmt.Errorf("events: log %s: %w", e.Type, err)
	}

	for _, s := range b.subs[e.Type] {
		args := deliveryArgs{Event: e, Subscriber: s.name}
		if _, err := b.client.InsertTx(ctx, tx, args, &river.InsertOpts{Queue: Queue}); err != nil {
			return fmt.Errorf("events: enqueue %s for %s: %w", e.Type, s.name, err)
		}
	}
	return nil
}

type deliveryArgs struct {
	Event      Event  `json:"event"`
	Subscriber string `json:"subscriber"`
}

func (deliveryArgs) Kind() string { return "event_delivery" }

type deliveryWorker struct {
	river.WorkerDefaults[deliveryArgs]
	bus *Bus
}

func (w *deliveryWorker) Work(ctx context.Context, job *river.Job[deliveryArgs]) error {
	h, ok := w.bus.byName[job.Args.Subscriber]
	if !ok {
		slog.WarnContext(ctx, "event for unknown subscriber dropped", "subscriber", job.Args.Subscriber, "event", job.Args.Event.Type)
		return nil
	}
	return h(ctx, job.Args.Event)
}
