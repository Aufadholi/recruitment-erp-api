package region

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"time"
)

const (
	defaultBaseUrl = "https://wilayah.id/api"
	defaultTTL     = 24 * time.Hour
)

var (
	ErrInvalidProvinceCode = errors.New("kode provinsi harus 2 digit")
	ErrProvinceNotFound    = errors.New("provinsi tidak ditemukan")
	ProvinceCodePatern     = regexp.MustCompile(`^[0-9]{2}$`)
)

type wilayahAPIResponse struct {
	Data []RegionItem `json:"data"`
}

type CacheEntry struct {
	items     []RegionItem
	expiresAt time.Time
}

type Service struct {
	httpClient    *http.Client
	baseUrl       string
	ttl           time.Duration
	mu            sync.RWMutex
	provinces     *CacheEntry
	regenciesByID map[string]*CacheEntry
}

func NewService() *Service {
	return &Service{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseUrl:       defaultBaseUrl,
		ttl:           defaultTTL,
		regenciesByID: make(map[string]*CacheEntry),
	}
}

func (s *Service) fetchRegions(ctx context.Context, endpoint string) ([]RegionItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("build region request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "recruitment-erp-api/1.0")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request region provider: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrProvinceNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("region provider returned status %d", resp.StatusCode)
	}

	var payload wilayahAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode region response: %w", err)
	}

	if payload.Data == nil {
		return []RegionItem{}, nil
	}

	return payload.Data, nil
}

func (s *Service) ListProvinces(ctx context.Context) ([]RegionItem, error) {
	s.mu.RLock()
	if s.provinces != nil && time.Now().Before(s.provinces.expiresAt) {
		cached := s.provinces.items
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	items, err := s.fetchRegions(ctx, fmt.Sprintf("%s/provinces.json", s.baseUrl))
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.provinces = &CacheEntry{
		items:     slices.Clone(items),
		expiresAt: time.Now().Add(s.ttl),
	}
	s.mu.Unlock()

	return items, nil
}

func (s *Service) ListRegencies(ctx context.Context, provinceCode string) ([]RegionItem, error) {
	if !ProvinceCodePatern.MatchString(provinceCode) {
		return nil, ErrInvalidProvinceCode
	}

	s.mu.RLock()
	if entry, ok := s.regenciesByID[provinceCode]; ok && time.Now().Before(entry.expiresAt) {
		cached := entry.items
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	endpoint := fmt.Sprintf("%s/regencies/%s.json", s.baseUrl, provinceCode)
	items, err := s.fetchRegions(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.regenciesByID[provinceCode] = &CacheEntry{
		items:     slices.Clone(items),
		expiresAt: time.Now().Add(s.ttl),
	}

	s.mu.Unlock()

	return items, nil
}
