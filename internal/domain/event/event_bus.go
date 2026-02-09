package event

type EventBus interface {
	Publish(eventName string, payload any) error
}
