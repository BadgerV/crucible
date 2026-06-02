package postgres

import (
	"context"
	"fmt"

	"github.com/crucible/crucible/internal/domain/competency"
)

// MapRepo persists competency maps.
type MapRepo struct {
	*DB
}

// NewMapRepo creates a new MapRepo.
func NewMapRepo(db *DB) *MapRepo {
	return &MapRepo{db}
}

// GetActiveCuratedMap returns the single active curated competency map.
func (r *MapRepo) GetActiveCuratedMap(ctx context.Context) (*competency.CompetencyMap, error) {
	m := &competency.CompetencyMap{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, slug, name, description, map_type, is_active, created_at
		FROM competency_maps
		WHERE is_active = TRUE AND map_type = 'curated'
		LIMIT 1
	`).Scan(&m.ID, &m.Slug, &m.Name, &m.Description, &m.MapType, &m.IsActive, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get active curated map: %w", err)
	}
	return m, nil
}

// GetMapWithDomains loads a map with its full domain/category/skill tree.
func (r *MapRepo) GetMapWithDomains(ctx context.Context, mapID string) (*competency.CompetencyMap, error) {
	m, err := r.getMapByID(ctx, mapID)
	if err != nil {
		return nil, err
	}

	domains, err := r.getDomains(ctx, mapID)
	if err != nil {
		return nil, err
	}

	for i, d := range domains {
		cats, err := r.getCategories(ctx, d.ID)
		if err != nil {
			return nil, err
		}
		for j, c := range cats {
			skills, err := r.getSkills(ctx, c.ID)
			if err != nil {
				return nil, err
			}
			for k, s := range skills {
				levels, err := r.getLevels(ctx, s.ID)
				if err != nil {
					return nil, err
				}
				skills[k].Levels = levels
			}
			cats[j].Skills = skills
		}
		domains[i].Categories = cats
	}
	m.Domains = domains

	return m, nil
}

// GetSkillByID returns a single skill with its levels.
func (r *MapRepo) GetSkillByID(ctx context.Context, skillID string) (*competency.Skill, error) {
	s := &competency.Skill{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, category_id, slug, name, description, skill_type, session_type, max_level, sort_order, created_at
		FROM skills WHERE id = $1
	`, skillID).Scan(&s.ID, &s.CategoryID, &s.Slug, &s.Name, &s.Description, &s.SkillType, &s.SessionType, &s.MaxLevel, &s.SortOrder, &s.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get skill by id: %w", err)
	}

	levels, err := r.getLevels(ctx, s.ID)
	if err != nil {
		return nil, err
	}
	s.Levels = levels

	return s, nil
}

// ListMaps returns all competency maps ordered by creation date.
func (r *MapRepo) ListMaps(ctx context.Context) ([]competency.CompetencyMap, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, slug, name, description, map_type, is_active, created_at
		FROM competency_maps ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list maps: %w", err)
	}
	defer rows.Close()

	var maps []competency.CompetencyMap
	for rows.Next() {
		var m competency.CompetencyMap
		if err := rows.Scan(&m.ID, &m.Slug, &m.Name, &m.Description, &m.MapType, &m.IsActive, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan map: %w", err)
		}
		maps = append(maps, m)
	}
	return maps, rows.Err()
}

// EnrollUser creates or updates a user's enrollment in a map.
func (r *MapRepo) EnrollUser(ctx context.Context, userID, mapID string) error {
	_, err := r.Pool.Exec(ctx, `
		INSERT INTO user_maps (user_id, map_id, version)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, map_id) DO UPDATE SET version = user_maps.version + 1
	`, userID, mapID)
	if err != nil {
		return fmt.Errorf("enroll user: %w", err)
	}
	return nil
}

// GetUserMap returns the map enrollment for a user.
func (r *MapRepo) GetUserMap(ctx context.Context, userID string) (*competency.CompetencyMap, error) {
	m := &competency.CompetencyMap{}
	err := r.Pool.QueryRow(ctx, `
		SELECT cm.id, cm.slug, cm.name, cm.description, cm.map_type, cm.is_active, cm.created_at
		FROM competency_maps cm
		JOIN user_maps um ON um.map_id = cm.id
		WHERE um.user_id = $1
		ORDER BY um.created_at DESC
		LIMIT 1
	`, userID).Scan(&m.ID, &m.Slug, &m.Name, &m.Description, &m.MapType, &m.IsActive, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get user map: %w", err)
	}
	return m, nil
}

// --- private helpers ---

func (r *MapRepo) getMapByID(ctx context.Context, id string) (*competency.CompetencyMap, error) {
	m := &competency.CompetencyMap{}
	err := r.Pool.QueryRow(ctx, `
		SELECT id, slug, name, description, map_type, is_active, created_at
		FROM competency_maps WHERE id = $1
	`, id).Scan(&m.ID, &m.Slug, &m.Name, &m.Description, &m.MapType, &m.IsActive, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get map by id: %w", err)
	}
	return m, nil
}

func (r *MapRepo) getDomains(ctx context.Context, mapID string) ([]competency.Domain, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, map_id, slug, name, description, sort_order, created_at
		FROM map_domains WHERE map_id = $1 ORDER BY sort_order
	`, mapID)
	if err != nil {
		return nil, fmt.Errorf("get domains: %w", err)
	}
	defer rows.Close()

	var domains []competency.Domain
	for rows.Next() {
		var d competency.Domain
		if err := rows.Scan(&d.ID, &d.MapID, &d.Slug, &d.Name, &d.Description, &d.SortOrder, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan domain: %w", err)
		}
		domains = append(domains, d)
	}
	return domains, rows.Err()
}

func (r *MapRepo) getCategories(ctx context.Context, domainID string) ([]competency.Category, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, domain_id, slug, name, description, sort_order, created_at
		FROM skill_categories WHERE domain_id = $1 ORDER BY sort_order
	`, domainID)
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	defer rows.Close()

	var cats []competency.Category
	for rows.Next() {
		var c competency.Category
		if err := rows.Scan(&c.ID, &c.DomainID, &c.Slug, &c.Name, &c.Description, &c.SortOrder, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *MapRepo) getSkills(ctx context.Context, categoryID string) ([]competency.Skill, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, category_id, slug, name, description, skill_type, session_type, max_level, sort_order, created_at
		FROM skills WHERE category_id = $1 ORDER BY sort_order
	`, categoryID)
	if err != nil {
		return nil, fmt.Errorf("get skills: %w", err)
	}
	defer rows.Close()

	var skills []competency.Skill
	for rows.Next() {
		var s competency.Skill
		if err := rows.Scan(&s.ID, &s.CategoryID, &s.Slug, &s.Name, &s.Description, &s.SkillType, &s.SessionType, &s.MaxLevel, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan skill: %w", err)
		}
		skills = append(skills, s)
	}
	return skills, rows.Err()
}

func (r *MapRepo) getLevels(ctx context.Context, skillID string) ([]competency.SkillLevel, error) {
	rows, err := r.Pool.Query(ctx, `
		SELECT id, skill_id, level, description, created_at
		FROM skill_levels WHERE skill_id = $1 ORDER BY level
	`, skillID)
	if err != nil {
		return nil, fmt.Errorf("get levels: %w", err)
	}
	defer rows.Close()

	var levels []competency.SkillLevel
	for rows.Next() {
		var l competency.SkillLevel
		if err := rows.Scan(&l.ID, &l.SkillID, &l.Level, &l.Description, &l.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan level: %w", err)
		}
		levels = append(levels, l)
	}
	return levels, rows.Err()
}
