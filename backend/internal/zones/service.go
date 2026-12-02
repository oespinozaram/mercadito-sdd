// Package zones administra las zonas (municipios) y sus vecinas (FR-003, FR-024, FR-045).
package zones

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"gorm.io/gorm"
)

const cacheKey = "zones:all"

type Service struct {
	DB    *gorm.DB
	Cache *cache.Cache
}

// View es la zona tal como la ve la API.
type View struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Active      bool   `json:"active"`
	NeighborIDs []int  `json:"neighborIds"`
	UserCount   *int64 `json:"userCount,omitempty"`
}

func (s *Service) load(ctx context.Context) ([]View, error) {
	var zs []Zone
	if err := s.DB.WithContext(ctx).Order("name").Find(&zs).Error; err != nil {
		return nil, err
	}
	var ns []ZoneNeighbor
	if err := s.DB.WithContext(ctx).Find(&ns).Error; err != nil {
		return nil, err
	}
	nb := map[int][]int{}
	for _, n := range ns {
		nb[n.ZoneID] = append(nb[n.ZoneID], n.NeighborID)
	}
	out := make([]View, 0, len(zs))
	for _, z := range zs {
		ids := nb[z.ID]
		if ids == nil {
			ids = []int{}
		}
		out = append(out, View{ID: z.ID, Name: z.Name, Active: z.Active, NeighborIDs: ids})
	}
	return out, nil
}

// List devuelve todas las zonas (cacheado). Con onlyActive filtra las disponibles para registro.
func (s *Service) List(ctx context.Context, onlyActive bool) ([]View, error) {
	all, err := cache.GetOrSetJSON(ctx, s.Cache, cacheKey, 24*time.Hour, func() ([]View, error) { return s.load(ctx) })
	if err != nil || !onlyActive {
		return all, err
	}
	out := []View{}
	for _, z := range all {
		if z.Active {
			out = append(out, z)
		}
	}
	return out, nil
}

// WithNeighbors devuelve la zona y sus vecinas: el filtro inicial de un usuario (001, FR-024).
func (s *Service) WithNeighbors(ctx context.Context, id int) ([]int, error) {
	all, err := s.List(ctx, false)
	if err != nil {
		return nil, err
	}
	for _, z := range all {
		if z.ID == id {
			return append([]int{id}, z.NeighborIDs...), nil
		}
	}
	return []int{id}, nil
}

// ListAdmin agrega el número de usuarios por zona (sin caché).
func (s *Service) ListAdmin(ctx context.Context) ([]View, error) {
	vs, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		ZoneID int
		N      int64
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT zone_id, count(*) AS n FROM users WHERE zone_id IS NOT NULL GROUP BY zone_id`).Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := map[int]int64{}
	for _, r := range rows {
		counts[r.ZoneID] = r.N
	}
	for i := range vs {
		n := counts[vs[i].ID]
		vs[i].UserCount = &n
	}
	return vs, nil
}

func (s *Service) invalidate(ctx context.Context) { s.Cache.Delete(ctx, cacheKey) }

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if l := len([]rune(name)); l < 2 || l > 80 {
		return "", httpx.InvalidField("name", "El nombre debe tener de 2 a 80 caracteres.")
	}
	return name, nil
}

func (s *Service) Create(ctx context.Context, name string) (*View, error) {
	name, err := cleanName(name)
	if err != nil {
		return nil, err
	}
	z := Zone{Name: name, Active: true}
	if err := s.DB.WithContext(ctx).Create(&z).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, httpx.InvalidField("name", "Ya existe una zona con ese nombre.")
		}
		return nil, err
	}
	s.invalidate(ctx)
	return &View{ID: z.ID, Name: z.Name, Active: z.Active, NeighborIDs: []int{}}, nil
}

func (s *Service) Update(ctx context.Context, id int, name *string, active *bool) error {
	var z Zone
	if err := s.DB.WithContext(ctx).First(&z, id).Error; err != nil {
		return httpx.Err("NOT_FOUND")
	}
	if name != nil {
		n, err := cleanName(*name)
		if err != nil {
			return err
		}
		z.Name = n
	}
	if active != nil {
		z.Active = *active
	}
	if err := s.DB.WithContext(ctx).Save(&z).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return httpx.InvalidField("name", "Ya existe una zona con ese nombre.")
		}
		return err
	}
	s.invalidate(ctx)
	return nil
}

// SetNeighbors reemplaza las vecinas guardando ambas direcciones (relación recíproca).
func (s *Service) SetNeighbors(ctx context.Context, id int, neighborIDs []int) error {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&Zone{}).Where("id = ?", id).Count(&n).Error; err != nil || n == 0 {
			return httpx.Err("NOT_FOUND")
		}
		if err := tx.Where("zone_id = ? OR neighbor_id = ?", id, id).Delete(&ZoneNeighbor{}).Error; err != nil {
			return err
		}
		seen := map[int]bool{}
		for _, nid := range neighborIDs {
			if nid == id || seen[nid] {
				continue
			}
			seen[nid] = true
			var c int64
			if err := tx.Model(&Zone{}).Where("id = ?", nid).Count(&c).Error; err != nil || c == 0 {
				return httpx.InvalidField("neighborIds", "Una de las zonas vecinas no existe.")
			}
			if err := tx.Create(&[]ZoneNeighbor{{ZoneID: id, NeighborID: nid}, {ZoneID: nid, NeighborID: id}}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.invalidate(ctx)
	}
	return err
}

// Delete solo permite borrar zonas sin usuarios.
func (s *Service) Delete(ctx context.Context, id int) error {
	var n int64
	if err := s.DB.WithContext(ctx).Table("users").Where("zone_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return httpx.Err("ZONE_HAS_USERS")
	}
	res := s.DB.WithContext(ctx).Delete(&Zone{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	s.invalidate(ctx)
	return nil
}

// IsActive dice si una zona existe y está disponible para registro.
func (s *Service) IsActive(ctx context.Context, id int) bool {
	var n int64
	s.DB.WithContext(ctx).Model(&Zone{}).Where("id = ? AND active", id).Count(&n)
	return n > 0
}
