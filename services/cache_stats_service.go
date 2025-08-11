package services

import (
	"context"
	logger2 "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
	"time"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/dto"
	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/cache"
	_ "gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/mappers"
)

var cacheExpirationTime = 30 // in minutes

type StatsCacheService interface {
	CacheStats(ctx context.Context, key string, statsToCache dto.StatsResponse) error
	GetStats(ctx context.Context, key string) (dto.StatsResponse, bool)
}

type statsCacheService struct {
	storage cache.Cache[dto.StatsResponse]
	log     logger2.Interface
}

func NewRedisStatsCacheService(storage cache.Cache[dto.StatsResponse], log logger2.Interface) *statsCacheService {
	return &statsCacheService{
		storage: storage,
		log:     log,
	}
}

func (s *statsCacheService) CacheStats(ctx context.Context, key string, statsToCache dto.StatsResponse) error {
	err := s.storage.Set(ctx, key, statsToCache, time.Duration(cacheExpirationTime)*time.Minute)
	if err != nil {
		s.log.Error(ctx, "failed to cache stats", "key", key, "error", err)
		return err
	}
	s.log.Debug(ctx, "stats cached successfully", "key", key, "stats", statsToCache)
	return nil
}

func (s *statsCacheService) GetStats(ctx context.Context, key string) (dto.StatsResponse, bool) {
	res, ok := s.storage.Get(ctx, key)
	s.log.Debug(ctx, "stats cached successfully", "key", key, "res", res)
	return res, ok
}
