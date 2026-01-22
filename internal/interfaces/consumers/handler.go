package consumers

import (
	"github.com/wagslane/go-rabbitmq"
	"gitlab.mk-dev.ru/pkg-go/audit"
	"gitlab.mk-dev.ru/pkg-go/services"
	"gitlab.mk-dev.ru/service/cpg-service/internal/domain/contracts/websocket"
)

type (
	ConsumerHandler struct {
		useCase websocket.UseCase
	}
)

func NewConsumerHandler(useCase websocket.UseCase) *ConsumerHandler {
	return &ConsumerHandler{useCase}
}

// Handle - handle delivered message and ack them
func (h *ConsumerHandler) Handle(d rabbitmq.Delivery) rabbitmq.Action {
	audit.Defer()
	response := new(services.ResponseWebsocketChannel)

	switch d.RoutingKey {
	case "borrower-list":
		/*wsResponse := &borrowerapi.WsBorrowerListResponse{}
		err := protojson.Unmarshal(d.Body, wsResponse)
		if err != nil {
			audit.Errorf("unmarshal err: %v", err)
		}

		metadata := wsResponse.GetData().GetMetadata()
		clientId, entityType := metadata.GetClientId(), metadata.GetEntityType()

		response.ClientId = clientId
		response.EntityType = entityType
		response.IdempotencyKey = wsResponse.GetData().GetMetadata().GetIdempotencyKey()
		response.Data = wsResponse.GetData()
		response.Key = d.RoutingKey*/
	}

	h.useCase.Publish(response)

	audit.Infof("Delivery message handler: body=%s, exchange=%s, type=%s, routing=%s", string(d.Body), d.Exchange, d.Type, d.RoutingKey)
	return rabbitmq.Ack
}
