package events

import "sync"

// Handler is a function that handles an event
type Handler func(Event)

// Dispatcher manages event distribution
type Dispatcher struct {
	handlers map[EventType][]Handler
	mutex    sync.RWMutex
}

// NewDispatcher creates a new event dispatcher
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[EventType][]Handler),
	}
}

// Subscribe registers a handler for an event type
func (d *Dispatcher) Subscribe(eventType EventType, handler Handler) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.handlers[eventType] = append(d.handlers[eventType], handler)
}

// SubscribeAll registers a handler for all event types
func (d *Dispatcher) SubscribeAll(handler Handler) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	// Subscribe to all known event types
	eventTypes := []EventType{
		EventClick,
		EventModInstalled,
		EventUpgradePurchased,
		EventTierUnlocked,
		EventPrestige,
		EventAchievementUnlocked,
		EventRandomEvent,
		EventCTD,
		EventConflict,
	}

	for _, et := range eventTypes {
		d.handlers[et] = append(d.handlers[et], handler)
	}
}

// Dispatch sends an event to all registered handlers
func (d *Dispatcher) Dispatch(event Event) {
	d.mutex.RLock()
	handlers := d.handlers[event.Type]
	d.mutex.RUnlock()

	for _, handler := range handlers {
		handler(event)
	}
}

// Emit is a convenience method to create and dispatch an event
func (d *Dispatcher) Emit(eventType EventType, data interface{}) {
	d.Dispatch(NewEvent(eventType, data))
}
