package websocket

import "gitlab.mk-dev.ru/pkg-go/services"

type UseCase interface {
	Publish(message *services.ResponseWebsocketChannel)
}
