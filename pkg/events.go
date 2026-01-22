package pkg

// Экспорт основных компонентов событийной системы
import (
	"gitlab.mk-dev.ru/service/cpg-service/pkg/events"
	"gitlab.mk-dev.ru/service/cpg-service/pkg/subscribers"
)

type ServiceEvent = events.ServiceEvent
type Broker = events.Broker
type Subscriber = events.Subscriber
type SubscriberManager = events.SubscriberManager

var NewBroker = events.NewBroker
var NewSubscriberManager = events.NewSubscriberManager
var NewLoggerSubscriber = subscribers.NewLoggerSubscriber
