package storage

import (
	"context"
	"maps"
	"sync"

	service "example.com/tournaments/internal/tournament/services"
)

type Memory struct {
	mu    sync.Mutex
	next  int
	items map[int]*service.Tournament
}

// инициализировать память для хранения турниров там
func NewMemory() *Memory {
	return &Memory{
		items: make(map[int]*service.Tournament),
	}
}

// сохранить турнир в хранилище
func (m *Memory) SaveTournament(ctx context.Context, tr *service.Tournament) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	m.next += 1
	tr.ID = m.next
	m.items[tr.ID] = tr

	return tr.ID, nil
}

// получить инфу о турнире
func (m *Memory) Get(ctx context.Context, tournId int) (*service.Tournament, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tourn, ok := m.items[tournId]
	if !ok {
		return nil, service.ErrNotFound
	}

	result := *tourn
	result.Scores = maps.Clone(tourn.Scores)
	result.Places = maps.Clone(tourn.Places)

	return &result, nil
}

// все турниры клуба
func (m *Memory) List(ctx context.Context, clubID int) ([]service.Tournament, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	result := []service.Tournament{}

	for _, tourn := range m.items {
		if tourn.ClubID != clubID {
			continue
		}

		item := *tourn
		item.Scores = maps.Clone(tourn.Scores)
		item.Places = maps.Clone(tourn.Places)

		result = append(result, item)
	}

	return result, nil
}

// изменение турнира (принимает разные функции)
func (m *Memory) Update(ctx context.Context, id int, change func(*service.Tournament) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	tourn, ok := m.items[id]
	if !ok {
		return service.ErrNotFound
	}

	item := *tourn
	item.Scores = maps.Clone(tourn.Scores)
	item.Places = maps.Clone(tourn.Places)

	if err := change(&item); err != nil {
		return err
	}

	m.items[id] = &item
	return nil
}
