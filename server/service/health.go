package service

import "context"

// Health is the payload describing service liveness.
type Health struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	DB      string `json:"db"`
}

// Pinger is the dependency the service needs; the consumer declares it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthService reports liveness of the service and its database.
type HealthService struct {
	name string
	db   Pinger
}

func NewHealth(name string, db Pinger) *HealthService {
	return &HealthService{name: name, db: db}
}

func (s *HealthService) Check(ctx context.Context) Health {
	if err := s.db.Ping(ctx); err != nil {
		return Health{Status: "degraded", Service: s.name, DB: "error"}
	}
	return Health{Status: "ok", Service: s.name, DB: "ok"}
}
