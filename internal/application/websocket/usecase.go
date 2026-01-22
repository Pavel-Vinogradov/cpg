package websocket

import (
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/services"
)

type (
	UseCase struct {
		*services.WebsocketService
	}
)

func NewUseCases(ws *services.WebsocketService) *UseCase {
	return &UseCase{ws}
}

func (uc *UseCase) Publish(message *services.ResponseWebsocketChannel) {
	audit.Defer()

	err := uc.WebsocketService.PublishMessage(message)
	if err != nil {
		audit.Errorf("failed to publish to websocket client ID %d: %v", message.ClientId, err)
		return
	}

	audit.Infof("publish websocket for client ID: %d, with entity: %s", message.ClientId, message.EntityType)
}
