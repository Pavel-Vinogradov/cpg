package config

type (
	BrokerService struct {
		*Events
	}
	Events struct {
	}
)

func NewBrokerService() *ServiceChainMember {
	return &ServiceChainMember{&BrokerService{
		&Events{},
	}}
}

func (s *BrokerService) setupMember(_ *Services) (err error) {
	return nil
}

func (s *BrokerService) appendMemberToServices(services *Services) {
	services.Broker = s
}

func (s *BrokerService) Health() error {
	return nil
}
