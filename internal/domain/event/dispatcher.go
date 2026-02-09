package event

type Handler func(Event)

type Dispatcher struct {
	handlers map[string][]Handler
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[string][]Handler),
	}
}

func (d *Dispatcher) Register(eventName string, h Handler) {
	d.handlers[eventName] = append(d.handlers[eventName], h)
}

func (d *Dispatcher) Dispatch(e Event) {
	if hs, ok := d.handlers[e.EventName()]; ok {
		for _, h := range hs {
			h(e)
		}
	}
}
