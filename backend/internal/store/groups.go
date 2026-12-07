package store

import (
	"context"
	"time"
)

type GroupMember struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Group struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	CreatedAt time.Time     `json:"createdAt"`
	LeaderID  string        `json:"leaderId,omitempty"` // только у команд
	Members   []GroupMember `json:"members"`
}

func (s *Store) groupsWithMembers(ctx context.Context, query string, args ...any) ([]Group, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []Group{}
	idx := map[string]int{}
	for rows.Next() {
		var g Group
		var m GroupMember
		if err := rows.Scan(
			&g.ID, &g.Name, &g.CreatedAt, &g.LeaderID, &m.ID, &m.Name, &m.Email,
		); err != nil {
			return nil, err
		}
		i, ok := idx[g.ID]
		if !ok {
			g.Members = []GroupMember{}
			groups = append(groups, g)
			i = len(groups) - 1
			idx[g.ID] = i
		}
		if m.ID != "" {
			groups[i].Members = append(groups[i].Members, m)
		}
	}
	return groups, rows.Err()
}
