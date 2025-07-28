package services

import (
	"time"
	"context"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	_ "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/cache"
)

var cacheExpirationTime = 30 // in minutes

type StatsCacheService interface {
	CacheStats(ctx context.Context, key string, statsToCache dto.StatsResponse) error
	GetStats(ctx context.Context, key string) (dto.StatsResponse, bool)
}

type statsCacheService struct {
	storage cache.Cache[dto.StatsResponse]
}

func NewRedisStatsCacheService(storage cache.Cache[dto.StatsResponse]) *statsCacheService {

	return &statsCacheService{
		storage: storage,
	}
}

func (s *statsCacheService) CacheStats(ctx context.Context, key string, statsToCache dto.StatsResponse) error {
	err := s.storage.Set(ctx, key, statsToCache, time.Duration(cacheExpirationTime)*time.Minute)
	if err != nil {
		return err
	}
	return nil
}

func (s *statsCacheService) GetStats(ctx context.Context, key string) (dto.StatsResponse, bool) {
	res, ok := s.storage.Get(ctx, key)
	return res, ok
}
