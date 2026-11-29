package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const maxGroupSize = 5 // включая создателя

type GroupMember struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Group struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	CreatedAt time.Time     `json:"createdAt"`
	Members   []GroupMember `json:"members"`
}

// StudentByEmail ищет именно студента (преподаватели в группы не добавляются).
func (s *Store) StudentByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select id, name, email, role, password_hash from users
		 where lower(email) = lower($1) and role = 'student'`, email))
}

// StudentsByEmails возвращает студентов с указанными email (в нижнем регистре).
func (s *Store) StudentsByEmails(ctx context.Context, emails []string) ([]User, error) {
	rows, err := s.pool.Query(ctx,
		`select id, name, email, role, password_hash from users
		 where lower(email) = any($1) and role = 'student' order by lower(email)`, emails)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) CreateGroup(ctx context.Context, name, ownerID string, memberIDs []string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into student_groups (name, created_by) values ($1, $2) returning id`,
		name, ownerID).Scan(&id); err != nil {
		return "", err
	}
	for i, uid := range append([]string{ownerID}, memberIDs...) {
		if _, err := tx.Exec(ctx,
			`insert into student_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			id, uid, i); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
}

func (s *Store) GroupsForUser(ctx context.Context, userID string) ([]Group, error) {
	rows, err := s.pool.Query(ctx, `
		select g.id, g.name, g.created_at, u.id, u.name, lower(u.email)
		from student_groups g
		join student_group_members m on m.group_id = g.id
		join users u on u.id = m.user_id
		where g.id in (select group_id from student_group_members where user_id = $1)
		order by g.created_at desc, g.id, m.position`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []Group{}
	idx := map[string]int{}
	for rows.Next() {
		var g Group
		var m GroupMember
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt, &m.ID, &m.Name, &m.Email); err != nil {
			return nil, err
		}
		i, ok := idx[g.ID]
		if !ok {
			g.Members = []GroupMember{}
			groups = append(groups, g)
			i = len(groups) - 1
			idx[g.ID] = i
		}
		groups[i].Members = append(groups[i].Members, m)
	}
	return groups, rows.Err()
}

func (a *API) lookupStudent(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	u, err := a.store.StudentByEmail(r.Context(), email)
	if errors.Is(err, ErrNotFound) || (err == nil && u.ID == me.ID) {
		writeError(w, http.StatusNotFound, "студент с таким email не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, GroupMember{ID: u.ID, Name: u.Name, Email: strings.ToLower(u.Email)})
}

func (a *API) listGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.GroupsForUser(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type createGroupRequest struct {
	Name         string   `json:"name"`
	MemberEmails []string `json:"memberEmails"`
}

func (a *API) createGroup(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req createGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название группы должно содержать от 1 до 80 символов")
		return
	}
	if len(req.MemberEmails) > maxGroupSize-1 {
		writeError(w, http.StatusBadRequest, "в группе может быть не больше 5 человек, включая создателя")
		return
	}

	seen := map[string]bool{strings.ToLower(me.Email): true}
	emails := make([]string, 0, len(req.MemberEmails))
	for _, e := range req.MemberEmails {
		e = strings.ToLower(strings.TrimSpace(e))
		switch {
		case e == "":
			writeError(w, http.StatusBadRequest, "email участника не может быть пустым")
			return
		case seen[e]:
			writeError(w, http.StatusBadRequest, "email участников не должны повторяться и совпадать с вашим")
			return
		}
		seen[e] = true
		emails = append(emails, e)
	}

	var ids []string
	if len(emails) > 0 {
		found, err := a.store.StudentsByEmails(r.Context(), emails)
		if err != nil {
			serverError(w, err)
			return
		}
		if len(found) != len(emails) {
			writeError(w, http.StatusBadRequest, "один или несколько адресов не принадлежат аккаунтам студентов")
			return
		}
		for _, u := range found {
			ids = append(ids, u.ID)
		}
	}

	id, err := a.store.CreateGroup(r.Context(), name, me.ID, ids)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}
