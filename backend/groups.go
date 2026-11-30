package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

const maxGroupSize = 5 // включая создателя

var (
	errDuplicateStudentIDs = errors.New("список студентов содержит пустые или повторяющиеся идентификаторы")
	errInvalidStudentIDs   = errors.New("один или несколько выбранных аккаунтов не являются студентами")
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
	Members   []GroupMember `json:"members"`
}

// StudentByEmail ищет именно студента (преподаватели в группы не добавляются).
func (s *Store) StudentByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select `+userCols+` from users
		 where lower(email) = lower($1) and role = 'student'`, email))
}

// StudentsByEmails возвращает студентов с указанными email (в нижнем регистре).
func (s *Store) StudentsByEmails(ctx context.Context, emails []string) ([]User, error) {
	rows, err := s.pool.Query(ctx,
		`select `+userCols+` from users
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

func (s *Store) StudentsByIDs(ctx context.Context, ids []string) ([]User, error) {
	rows, err := s.pool.Query(ctx,
		`select `+userCols+` from users
		 where id::text = any($1) and role = 'student' order by name, id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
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
			return "", groupMembershipError(err)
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

func (s *Store) TeacherGroupsForUser(ctx context.Context, teacherID string) ([]Group, error) {
	rows, err := s.pool.Query(ctx, `
		select id::text, name, created_at
		from student_groups
		where created_by = $1
		order by created_at desc, id`, teacherID)
	if err != nil {
		return nil, err
	}
	groups := []Group{}
	idx := map[string]int{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		g.Members = []GroupMember{}
		idx[g.ID] = len(groups)
		groups = append(groups, g)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return groups, nil
	}

	groupIDs := make([]string, len(groups))
	for i := range groups {
		groupIDs[i] = groups[i].ID
	}
	rows, err = s.pool.Query(ctx, `
		select m.group_id::text, u.id::text, u.name, lower(u.email)
		from student_group_members m
		join users u on u.id = m.user_id
		where m.group_id::text = any($1)
		order by m.group_id, m.position`, groupIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var groupID string
		var member GroupMember
		if err := rows.Scan(&groupID, &member.ID, &member.Name, &member.Email); err != nil {
			return nil, err
		}
		groups[idx[groupID]].Members = append(groups[idx[groupID]].Members, member)
	}
	return groups, rows.Err()
}

func (s *Store) CreateTeacherGroup(ctx context.Context, name, teacherID string, studentIDs []string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into student_groups (name, created_by) values ($1, $2) returning id`,
		name, teacherID).Scan(&id); err != nil {
		return "", err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into student_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			id, studentID, i); err != nil {
			return "", groupMembershipError(err)
		}
	}
	return id, tx.Commit(ctx)
}

func (s *Store) UpdateTeacherGroup(ctx context.Context, groupID, teacherID, name string, studentIDs []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`update student_groups set name = $1 where id::text = $2 and created_by::text = $3`,
		name, groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`delete from student_group_members where group_id::text = $1`, groupID); err != nil {
		return err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into student_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			groupID, studentID, i); err != nil {
			return groupMembershipError(err)
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteTeacherGroup(ctx context.Context, groupID, teacherID string) error {
	tag, err := s.pool.Exec(ctx,
		`delete from student_groups where id::text = $1 and created_by::text = $2`,
		groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func groupMembershipError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "student_group_members_user_unique_idx" {
		return ErrStudentAlreadyGrouped
	}
	return err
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
	if errors.Is(err, ErrStudentAlreadyGrouped) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) listTeacherGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.TeacherGroupsForUser(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type createTeacherGroupRequest struct {
	Name       string   `json:"name"`
	StudentIDs []string `json:"studentIds"`
}

func (a *API) createTeacherGroup(w http.ResponseWriter, r *http.Request) {
	var req createTeacherGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название группы должно содержать от 1 до 80 символов")
		return
	}

	studentIDs, err := a.resolveTeacherGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeTeacherGroupStudentError(w, err)
		return
	}

	id, err := a.store.CreateTeacherGroup(r.Context(), name, userFromContext(r.Context()).ID, studentIDs)
	if errors.Is(err, ErrStudentAlreadyGrouped) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) updateTeacherGroup(w http.ResponseWriter, r *http.Request) {
	var req createTeacherGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название группы должно содержать от 1 до 80 символов")
		return
	}
	studentIDs, err := a.resolveTeacherGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeTeacherGroupStudentError(w, err)
		return
	}
	err = a.store.UpdateTeacherGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
		name,
		studentIDs,
	)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "группа не найдена")
		return
	}
	if errors.Is(err, ErrStudentAlreadyGrouped) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": r.PathValue("id")})
}

func (a *API) deleteTeacherGroup(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteTeacherGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
	)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "группа не найдена")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) resolveTeacherGroupStudents(r *http.Request, input []string) ([]string, error) {
	seen := make(map[string]bool, len(input))
	ids := make([]string, 0, len(input))
	for _, id := range input {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			return nil, errDuplicateStudentIDs
		}
		seen[id] = true
		ids = append(ids, id)
	}
	students, err := a.store.StudentsByIDs(r.Context(), ids)
	if err != nil {
		return nil, err
	}
	if len(students) != len(ids) {
		return nil, errInvalidStudentIDs
	}
	resolvedIDs := make([]string, 0, len(students))
	for _, student := range students {
		resolvedIDs = append(resolvedIDs, student.ID)
	}
	return resolvedIDs, nil
}

func writeTeacherGroupStudentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errDuplicateStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errInvalidStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		serverError(w, err)
	}
}
