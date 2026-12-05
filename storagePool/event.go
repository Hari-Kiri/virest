package storagePool

import (
	"context"
	"errors"
	"fmt"
	"time"

	"libvirt.org/go/libvirt"
)

var (
	errEmitRequired         = errors.New("emit callback is required")
	errUnsupportedEventKind = errors.New("unsupported event kind")
)

// RegisterEventLoop registers the default libvirt event implementation
// and runs the event loop in a background goroutine.
//
// Call this once before using WaitEvent or StreamEvents. Callers do not
// need to import libvirt.org/go/libvirt.
func RegisterEventLoop() {
	_ = libvirt.EventRegisterDefaultImpl()
	go func() {
		for {
			_ = libvirt.EventRunDefaultImpl()
		}
	}()
}

// poolEventLifecycle converts a libvirt storage pool event lifecycle value
// to the library's PoolEventLifecycle type.
func poolEventLifecycle(eventLifecycle libvirt.StoragePoolEventLifecycle) PoolEventLifecycle {
	switch eventLifecycle.Event {
	case libvirt.STORAGE_POOL_EVENT_DEFINED,
		libvirt.STORAGE_POOL_EVENT_CREATED,
		libvirt.STORAGE_POOL_EVENT_STARTED:
		return PoolEventLifecycleStarted
	case libvirt.STORAGE_POOL_EVENT_UNDEFINED,
		libvirt.STORAGE_POOL_EVENT_DELETED,
		libvirt.STORAGE_POOL_EVENT_STOPPED:
		return PoolEventLifecycleStopped
	default:
		return PoolEventLifecycleUndefined
	}
}

// WaitEvent blocks until the selected storage-pool event occurs.
//
// Callers must run the process-wide libvirt event loop (see RegisterEventLoop).
// ref is a pool name or UUID.
func (connection *Connection) WaitEvent(ref string, kind EventKind) (ev Event, err error) {
	if kind > EventRefresh {
		return Event{}, wrap("wait event", fmt.Errorf("%w: %d", errUnsupportedEventKind, kind))
	}

	pool, err := connection.lookupPool(ref)
	if err != nil {
		return Event{}, err
	}
	defer finishFree(pool, &err)

	switch kind {
	case EventLifecycle:
		ev, err = connection.waitLifecycleEvent(pool)
		return ev, err
	case EventRefresh:
		ev, err = connection.waitRefreshEvent(pool)
		return ev, err
	}

	return Event{}, wrap("wait event", fmt.Errorf("%w: %d", errUnsupportedEventKind, kind))
}

func (connection *Connection) waitLifecycleEvent(pool poolHandle) (ev Event, err error) {
	ch := make(chan PoolEventLifecycle, 1)
	callbackID, regErr := connection.hypervisor.StoragePoolEventLifecycleRegister(
		pool,
		func(connect *libvirt.Connect, storagePool *libvirt.StoragePool, event *libvirt.StoragePoolEventLifecycle) {
			if event == nil {
				return
			}
			ch <- poolEventLifecycle(*event)
		},
	)
	if regErr != nil {
		return Event{}, wrap("register lifecycle event", regErr)
	}
	defer finishDeregister(connection.hypervisor, callbackID, &err)

	lifecycle := <-ch
	now := time.Now()

	return Event{
		EventLifecycle: lifecycle,
		Timestamp:      now.Unix(),
		TimestampNano:  now.UnixNano(),
		EventId:        callbackID,
	}, nil
}

func (connection *Connection) waitRefreshEvent(pool poolHandle) (ev Event, err error) {
	ch := make(chan int, 1)
	callbackID, regErr := connection.hypervisor.StoragePoolEventRefreshRegister(
		pool,
		func(
			connect *libvirt.Connect,
			storagePool *libvirt.StoragePool,
		) {
			ch <- 1
		},
	)
	if regErr != nil {
		return Event{}, wrap("register refresh event", regErr)
	}
	defer finishDeregister(connection.hypervisor, callbackID, &err)

	refresh := <-ch
	now := time.Now()

	return Event{
		EventRefresh:  refresh,
		Timestamp:     now.Unix(),
		TimestampNano: now.UnixNano(),
		EventId:       callbackID,
	}, nil
}

// StreamEvents registers for storage-pool events and invokes emit for each one
// until ctx is cancelled or emit returns an error.
//
// Callers must run the process-wide libvirt event loop.
// ref is a pool name or UUID.
func (connection *Connection) StreamEvents(ctx context.Context, ref string, kind EventKind, emit func(Event) error) (err error) {
	if kind > EventRefresh {
		return wrap("stream events", fmt.Errorf("%w: %d", errUnsupportedEventKind, kind))
	}

	if emit == nil {
		return errEmitRequired
	}

	pool, err := connection.lookupPool(ref)
	if err != nil {
		return err
	}
	defer finishFree(pool, &err)

	events := make(chan Event, 8)
	errCh := make(chan error, 1)

	callbackID, regErr := connection.registerEventStream(pool, kind, events)
	if regErr != nil {
		return wrap("register event stream", regErr)
	}
	defer finishDeregister(connection.hypervisor, callbackID, &err)

	go func() {
		<-ctx.Done()
		select {
		case errCh <- ctx.Err():
		default:
		}
	}()

	return pumpEvents(events, errCh, callbackID, emit)
}

func (connection *Connection) registerEventStream(
	pool poolHandle,
	kind EventKind,
	events chan Event,
) (int, error) {
	switch kind {
	case EventLifecycle:
		return connection.hypervisor.StoragePoolEventLifecycleRegister(
			pool,
			func(connect *libvirt.Connect, storagePool *libvirt.StoragePool, event *libvirt.StoragePoolEventLifecycle) {
				if event == nil {
					return
				}

				now := time.Now()
				select {
				case events <- Event{
					EventLifecycle: poolEventLifecycle(*event),
					Timestamp:      now.Unix(),
					TimestampNano:  now.UnixNano(),
				}:
				default:
				}
			},
		)
	case EventRefresh:
		return connection.hypervisor.StoragePoolEventRefreshRegister(
			pool,
			func(connect *libvirt.Connect, storagePool *libvirt.StoragePool) {
				now := time.Now()
				select {
				case events <- Event{
					EventRefresh:  1,
					Timestamp:     now.Unix(),
					TimestampNano: now.UnixNano(),
				}:
				default:
				}
			},
		)
	}

	return 0, fmt.Errorf("%w: %d", errUnsupportedEventKind, kind)
}

func pumpEvents(
	events <-chan Event,
	errCh <-chan error,
	callbackID int,
	emit func(Event) error,
) error {
	for {
		select {
		case streamErr := <-errCh:
			if errors.Is(streamErr, context.Canceled) || errors.Is(streamErr, context.DeadlineExceeded) {
				return nil
			}
			return streamErr
		case ev := <-events:
			ev.EventId = callbackID
			emitErr := emit(ev)
			if emitErr != nil {
				return wrap("emit event", emitErr)
			}
		}
	}
}
