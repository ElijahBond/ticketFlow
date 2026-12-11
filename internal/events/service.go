package events

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

type Service struct {
	repo         *Repository
	cache        *Cache
	cacheEnabled bool
}

func NewService(repo *Repository, cache *Cache, cacheEnabled bool) *Service {
	return &Service{repo: repo, cache: cache, cacheEnabled: cacheEnabled}
}

func (s Service) CreateEvent(
	ctx context.Context,
	event Event,
	count int,
	userID int,
	role string) (eventID int, err error) {
	if role != "artist" {
		return 0, errInvalidRole
	}

	if count <= 0 || count > 1000 {
		return 0, errCountSeats
	}

	if strings.TrimSpace(event.Name) == "" ||
		event.StartsAt.Before(time.Now()) ||
		event.SeatPriceCop < 100 ||
		event.SeatPriceCop%100 != 0 {
		return 0, errBadEventInfo
	}

	event.CreatorID = userID
	eventID, err = s.repo.CreateEvent(ctx, event, count)

	if err != nil {
		return 0, err
	}

	if err = s.cache.CacheInvalidation(context.Background()); err != nil {
		log.Printf("cache invalidation: %v", err)
	}

	return eventID, nil
}

func (s Service) ListSeatsByEvent(ctx context.Context, id int) ([]Seat, error) {
	_, err := s.repo.GetEvent(ctx, id)

	if err != nil {
		return nil, err
	}

	seats, err := s.repo.ListSeatsByEvent(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("error seats by event: %w", err)
	}

	return seats, nil
}

func (s Service) ListEvents(ctx context.Context) ([]Event, error) {
	// чтение из кэша
	if s.cacheEnabled {
		events, ok, err := s.cache.ReadCacheEvents(ctx)
		if err != nil {
			log.Printf("list events from cache: %v", err)
		}

		if ok {
			return events, nil
		}
	}

	// чтение из БД
	events, err := s.repo.ListEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("error list events: %w", err)
	}

	// запись в кэш
	if s.cacheEnabled {
		err = s.cache.SaveCacheEvents(ctx, events)
		if err != nil {
			log.Printf("save cache: %v", err)
		}
	}

	return events, nil
}
