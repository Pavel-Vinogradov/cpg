package rabbitmq

import "gitlab.mk-dev.ru/pkg-go/types"

type Writer interface {
	Publish(data []byte, routingType types.Type) error
}

type Repository interface {
	Writer
}
