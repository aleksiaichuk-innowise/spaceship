package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/aleksiaichuk-innowise/spaceship/internal/domain"
	mysqlrepo "github.com/aleksiaichuk-innowise/spaceship/internal/repository/mysql"
)

func newTestSpaceshipService() (*SpaceshipService, *mockSpaceshipRepo, *mockArmamentRepo) {
	shipRepo := new(mockSpaceshipRepo)
	armRepo := new(mockArmamentRepo)
	svc := NewSpaceshipService(shipRepo, armRepo)
	return svc, shipRepo, armRepo
}

func TestSpaceshipService_List(t *testing.T) {
	filter := domain.SpaceshipFilter{Status: "operational", Page: 1, PerPage: 20}
	expected := []domain.Spaceship{{ID: 1, Name: "Devastator", Status: domain.StatusOperational}}

	tests := []struct {
		name      string
		setup     func(*mockSpaceshipRepo)
		filter    domain.SpaceshipFilter
		wantShips []domain.Spaceship
		wantTotal int
		wantErrIs error
	}{
		{
			name: "returns ships and total from repository",
			setup: func(r *mockSpaceshipRepo) {
				r.On("List", mock.Anything, filter).Return(expected, 1, nil)
			},
			filter:    filter,
			wantShips: expected,
			wantTotal: 1,
		},
		{
			name: "wraps repository error",
			setup: func(r *mockSpaceshipRepo) {
				r.On("List", mock.Anything, mock.Anything).
					Return([]domain.Spaceship(nil), 0, assert.AnError)
			},
			wantErrIs: assert.AnError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, shipRepo, _ := newTestSpaceshipService()
			tt.setup(shipRepo)

			ships, total, err := svc.List(t.Context(), tt.filter)

			if tt.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErrIs)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantShips, ships)
			assert.Equal(t, tt.wantTotal, total)
			shipRepo.AssertExpectations(t)
		})
	}
}

func TestSpaceshipService_Get(t *testing.T) {
	ship := &domain.Spaceship{ID: 1, Name: "Devastator", Status: domain.StatusOperational}
	armament := []domain.Armament{{Title: "Turbo Laser", Qty: 60}}

	tests := []struct {
		name         string
		setup        func(*mockSpaceshipRepo, *mockArmamentRepo)
		id           int64
		wantShip     *domain.Spaceship
		wantArmament []domain.Armament
		wantErrIs    error
		wantErrNot   error
		assertMocks  func(*testing.T, *mockArmamentRepo)
	}{
		{
			name: "returns spaceship with armament populated",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo) {
				r.On("FindByID", mock.Anything, int64(1)).Return(ship, nil)
				a.On("ListBySpaceshipID", mock.Anything, int64(1)).Return(armament, nil)
			},
			id:           1,
			wantShip:     ship,
			wantArmament: armament,
		},
		{
			name: "returns ErrSpaceshipNotFound when repository reports not found",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo) {
				r.On("FindByID", mock.Anything, int64(999)).
					Return((*domain.Spaceship)(nil), mysqlrepo.ErrNotFound)
			},
			id:        999,
			wantErrIs: ErrSpaceshipNotFound,
			assertMocks: func(t *testing.T, a *mockArmamentRepo) {
				a.AssertNotCalled(t, "ListBySpaceshipID")
			},
		},
		{
			name: "propagates unexpected repository error",
			setup: func(r *mockSpaceshipRepo, _ *mockArmamentRepo) {
				r.On("FindByID", mock.Anything, int64(1)).
					Return((*domain.Spaceship)(nil), assert.AnError)
			},
			id:         1,
			wantErrIs:  assert.AnError,
			wantErrNot: ErrSpaceshipNotFound,
		},
		{
			name: "returns error when armament lookup fails",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo) {
				r.On("FindByID", mock.Anything, int64(1)).Return(ship, nil)
				a.On("ListBySpaceshipID", mock.Anything, int64(1)).
					Return([]domain.Armament(nil), assert.AnError)
			},
			id:        1,
			wantErrIs: assert.AnError, // <-- Добавлено
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, shipRepo, armRepo := newTestSpaceshipService()
			tt.setup(shipRepo, armRepo)

			result, err := svc.Get(t.Context(), tt.id)

			if tt.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErrIs)
			} else if tt.wantErrNot != nil {
				require.Error(t, err)
				assert.NotErrorIs(t, err, tt.wantErrNot)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantShip.ID, result.ID)
				assert.Equal(t, tt.wantShip.Name, result.Name)
				if tt.wantArmament != nil {
					assert.Equal(t, tt.wantArmament, result.Armament)
				}
			}

			if tt.assertMocks != nil {
				tt.assertMocks(t, armRepo)
			}
		})
	}
}

func TestSpaceshipService_Create(t *testing.T) {
	shipWithArmament := &domain.Spaceship{
		Name:     "Devastator",
		Status:   domain.StatusOperational,
		Armament: []domain.Armament{{Title: "Turbo Laser", Qty: 60}},
	}
	shipWithoutArmament := &domain.Spaceship{
		Name:   "Devastator",
		Status: domain.StatusOperational,
	}

	tests := []struct {
		name        string
		setup       func(*mockSpaceshipRepo, *mockArmamentRepo, *domain.Spaceship)
		ship        *domain.Spaceship
		wantID      int64
		wantErr     bool
		assertMocks func(*testing.T, *mockSpaceshipRepo, *mockArmamentRepo)
	}{
		{
			name: "creates spaceship and its armament",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo, s *domain.Spaceship) {
				r.On("Create", mock.Anything, *s).Return(int64(1), nil)
				a.On("ReplaceForSpaceship", mock.Anything, int64(1), s.Armament).Return(nil)
			},
			ship:   shipWithArmament,
			wantID: 1,
		},
		{
			name: "skips armament call when armament list is empty",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo, s *domain.Spaceship) {
				r.On("Create", mock.Anything, *s).Return(int64(1), nil)
			},
			ship:   shipWithoutArmament,
			wantID: 1,
			assertMocks: func(t *testing.T, _ *mockSpaceshipRepo, a *mockArmamentRepo) {
				a.AssertNotCalled(t, "ReplaceForSpaceship")
			},
		},
		{
			name: "returns error when spaceship creation fails",
			setup: func(r *mockSpaceshipRepo, _ *mockArmamentRepo, s *domain.Spaceship) {
				r.On("Create", mock.Anything, *s).Return(int64(0), assert.AnError)
			},
			ship:    shipWithoutArmament,
			wantErr: true,
			assertMocks: func(t *testing.T, _ *mockSpaceshipRepo, a *mockArmamentRepo) {
				a.AssertNotCalled(t, "ReplaceForSpaceship")
			},
		},
		{
			name: "leaves spaceship row created even if armament creation fails",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo, s *domain.Spaceship) {
				r.On("Create", mock.Anything, *s).Return(int64(1), nil)
				a.On("ReplaceForSpaceship", mock.Anything, int64(1), s.Armament).
					Return(assert.AnError)
			},
			ship:    shipWithArmament,
			wantErr: true,
			assertMocks: func(t *testing.T, r *mockSpaceshipRepo, _ *mockArmamentRepo) {
				r.AssertNotCalled(t, "Delete")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, shipRepo, armRepo := newTestSpaceshipService()
			tt.setup(shipRepo, armRepo, tt.ship)

			id, err := svc.Create(t.Context(), tt.ship)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantID, id)
			}

			if tt.assertMocks != nil {
				tt.assertMocks(t, shipRepo, armRepo)
			}
		})
	}
}

func TestSpaceshipService_Update(t *testing.T) {
	ship := &domain.Spaceship{
		Name:     "Devastator",
		Status:   domain.StatusOperational,
		Armament: []domain.Armament{{Title: "Ion Cannon", Qty: 10}},
	}
	shipNoArmament := &domain.Spaceship{
		Name:   "Devastator",
		Status: domain.StatusOperational,
	}

	tests := []struct {
		name        string
		setup       func(*mockSpaceshipRepo, *mockArmamentRepo, int64, *domain.Spaceship)
		id          int64
		ship        *domain.Spaceship
		wantErrIs   error
		assertMocks func(*testing.T, *mockArmamentRepo)
	}{
		{
			name: "updates spaceship and replaces armament",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo, id int64, s *domain.Spaceship) {
				r.On("Update", mock.Anything, id, *s).Return(nil)
				a.On("ReplaceForSpaceship", mock.Anything, id, s.Armament).Return(nil)
			},
			id:   1,
			ship: ship,
		},
		{
			name: "returns ErrSpaceshipNotFound when repository reports not found",
			setup: func(r *mockSpaceshipRepo, _ *mockArmamentRepo, id int64, s *domain.Spaceship) {
				r.On("Update", mock.Anything, id, *s).Return(mysqlrepo.ErrNotFound)
			},
			id:        999,
			ship:      shipNoArmament,
			wantErrIs: ErrSpaceshipNotFound,
			assertMocks: func(t *testing.T, a *mockArmamentRepo) {
				a.AssertNotCalled(t, "ReplaceForSpaceship")
			},
		},
		{
			name: "returns error when armament replace fails",
			setup: func(r *mockSpaceshipRepo, a *mockArmamentRepo, id int64, s *domain.Spaceship) {
				r.On("Update", mock.Anything, id, *s).Return(nil)
				a.On("ReplaceForSpaceship", mock.Anything, id, s.Armament).
					Return(assert.AnError)
			},
			id:        1,
			ship:      shipNoArmament,
			wantErrIs: assert.AnError, // <-- Добавлено
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, shipRepo, armRepo := newTestSpaceshipService()
			tt.setup(shipRepo, armRepo, tt.id, tt.ship)

			err := svc.Update(t.Context(), tt.id, tt.ship)

			if tt.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tt.assertMocks != nil {
				tt.assertMocks(t, armRepo)
			}
		})
	}
}

func TestSpaceshipService_Delete(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*mockSpaceshipRepo)
		id        int64
		wantErrIs error
	}{
		{
			name: "deletes spaceship",
			setup: func(r *mockSpaceshipRepo) {
				r.On("Delete", mock.Anything, int64(1)).Return(nil)
			},
			id: 1,
		},
		{
			name: "returns ErrSpaceshipNotFound when repository reports not found",
			setup: func(r *mockSpaceshipRepo) {
				r.On("Delete", mock.Anything, int64(999)).Return(mysqlrepo.ErrNotFound)
			},
			id:        999,
			wantErrIs: ErrSpaceshipNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, shipRepo, _ := newTestSpaceshipService()
			tt.setup(shipRepo)

			err := svc.Delete(t.Context(), tt.id)

			if tt.wantErrIs != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErrIs)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
