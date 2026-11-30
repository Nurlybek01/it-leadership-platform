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

const maxTeamSize = 5 // включая создателя

var (
	errDuplicateStudentIDs = errors.New("список студентов содержит пустые или повторяющиеся идентификаторы")
	errInvalidStudentIDs   = errors.New("один или несколько выбранных аккаунтов не являются студентами")
	ErrStudentNotAssigned  = errors.New("студент не назначен в учебную группу")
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

func (s *Store) StudentByEmail(ctx context.Context, email, userID string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select `+userCols+` from users
		 where lower(email) = lower($1)
		   and role = 'student'
		   and users.id::text <> $2
		   and exists (
		     select 1
		     from study_group_members mine
		     join study_group_members theirs on theirs.group_id = mine.group_id
		     where mine.user_id::text = $2 and theirs.user_id = users.id
		   )`, email, userID))
}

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

func (s *Store) StudentsInSameStudyGroup(ctx context.Context, userID string, ids []string) ([]User, error) {
	rows, err := s.pool.Query(ctx,
		`select `+userCols+` from users
		 where id::text = any($1)
		   and role = 'student'
		   and exists (
		     select 1
		     from study_group_members mine
		     join study_group_members theirs on theirs.group_id = mine.group_id
		     where mine.user_id::text = $2 and theirs.user_id = users.id
		   )
		 order by name, id`, ids, userID)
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

func (s *Store) CreateTeam(ctx context.Context, name, ownerID string, memberIDs []string) (string, error) {
	var hasStudyGroup bool
	if err := s.pool.QueryRow(ctx,
		`select exists (select 1 from study_group_members where user_id::text = $1)`,
		ownerID,
	).Scan(&hasStudyGroup); err != nil {
		return "", err
	}
	if !hasStudyGroup {
		return "", ErrStudentNotAssigned
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into student_teams (name, created_by) values ($1, $2) returning id`,
		name, ownerID).Scan(&id); err != nil {
		return "", err
	}
	for i, uid := range append([]string{ownerID}, memberIDs...) {
		if _, err := tx.Exec(ctx,
			`insert into student_team_members (team_id, user_id, position) values ($1, $2, $3)`,
			id, uid, i); err != nil {
			return "", err
		}
	}
	return id, tx.Commit(ctx)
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
			&g.ID, &g.Name, &g.CreatedAt, &m.ID, &m.Name, &m.Email,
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

func (s *Store) TeamsForUser(ctx context.Context, userID string) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select t.id::text, t.name, t.created_at,
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from student_teams t
		left join student_team_members m on m.team_id = t.id
		left join users u on u.id = m.user_id
		where exists (
		  select 1 from student_team_members mine
		  where mine.team_id = t.id and mine.user_id = $1
		)
		order by t.created_at desc, t.id, m.position`, userID)
}

func (s *Store) TeamsForTeacher(ctx context.Context) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select t.id::text, t.name, t.created_at,
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from student_teams t
		left join student_team_members m on m.team_id = t.id
		left join users u on u.id = m.user_id
		order by t.created_at desc, t.id, m.position`)
}

func (s *Store) StudyGroupsForTeacher(ctx context.Context, teacherID string) ([]Group, error) {
	return s.groupsWithMembers(ctx, `
		select g.id::text, g.name, g.created_at,
		       coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(lower(u.email), '')
		from study_groups g
		left join study_group_members m on m.group_id = g.id
		left join users u on u.id = m.user_id
		where g.created_by = $1
		order by g.created_at desc, g.id, m.position`, teacherID)
}

func (s *Store) CreateStudyGroup(
	ctx context.Context,
	name, teacherID string,
	studentIDs []string,
) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var id string
	if err := tx.QueryRow(ctx,
		`insert into study_groups (name, created_by) values ($1, $2) returning id`,
		name, teacherID).Scan(&id); err != nil {
		return "", err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into study_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			id, studentID, i); err != nil {
			return "", studyGroupMembershipError(err)
		}
	}
	return id, tx.Commit(ctx)
}

func (s *Store) UpdateStudyGroup(
	ctx context.Context,
	groupID, teacherID, name string,
	studentIDs []string,
) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	tag, err := tx.Exec(ctx,
		`update study_groups set name = $1 where id::text = $2 and created_by::text = $3`,
		name, groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`delete from study_group_members where group_id::text = $1`, groupID); err != nil {
		return err
	}
	for i, studentID := range studentIDs {
		if _, err := tx.Exec(ctx,
			`insert into study_group_members (group_id, user_id, position) values ($1, $2, $3)`,
			groupID, studentID, i); err != nil {
			return studyGroupMembershipError(err)
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) DeleteStudyGroup(ctx context.Context, groupID, teacherID string) error {
	tag, err := s.pool.Exec(ctx,
		`delete from study_groups where id::text = $1 and created_by::text = $2`,
		groupID, teacherID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func studyGroupMembershipError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "study_group_members_user_unique_idx" {
		return ErrStudentAlreadyGrouped
	}
	return err
}

func (a *API) lookupStudent(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	u, err := a.store.StudentByEmail(r.Context(), email, me.ID)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "студент не найден в вашей учебной группе")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, GroupMember{ID: u.ID, Name: u.Name, Email: strings.ToLower(u.Email)})
}

func (a *API) listTeams(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.TeamsForUser(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

type createTeamRequest struct {
	Name         string   `json:"name"`
	MemberEmails []string `json:"memberEmails"`
}

func (a *API) createTeam(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	var req createTeamRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название команды должно содержать от 1 до 80 символов")
		return
	}
	if len(req.MemberEmails) > maxTeamSize-1 {
		writeError(w, http.StatusBadRequest, "в команде может быть не больше 5 человек, включая создателя")
		return
	}

	seen := map[string]bool{strings.ToLower(me.Email): true}
	emails := make([]string, 0, len(req.MemberEmails))
	for _, email := range req.MemberEmails {
		email = strings.ToLower(strings.TrimSpace(email))
		switch {
		case email == "":
			writeError(w, http.StatusBadRequest, "email участника не может быть пустым")
			return
		case seen[email]:
			writeError(w, http.StatusBadRequest, "email участников не должны повторяться и совпадать с вашим")
			return
		}
		seen[email] = true
		emails = append(emails, email)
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
		requestedIDs := make([]string, 0, len(found))
		for _, student := range found {
			requestedIDs = append(requestedIDs, student.ID)
		}
		classmates, err := a.store.StudentsInSameStudyGroup(r.Context(), me.ID, requestedIDs)
		if err != nil {
			serverError(w, err)
			return
		}
		if len(classmates) != len(requestedIDs) {
			writeError(w, http.StatusBadRequest, "в команду можно добавить только студентов из вашей учебной группы")
			return
		}
		for _, student := range classmates {
			ids = append(ids, student.ID)
		}
	}

	id, err := a.store.CreateTeam(r.Context(), name, me.ID, ids)
	if errors.Is(err, ErrStudentNotAssigned) {
		writeError(w, http.StatusForbidden, "создать команду можно после назначения в учебную группу")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) listTeacherStudyGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := a.store.StudyGroupsForTeacher(r.Context(), userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, groups)
}

func (a *API) listTeacherTeams(w http.ResponseWriter, r *http.Request) {
	teams, err := a.store.TeamsForTeacher(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teams)
}

type studyGroupRequest struct {
	Name       string   `json:"name"`
	StudentIDs []string `json:"studentIds"`
}

func (a *API) createStudyGroup(w http.ResponseWriter, r *http.Request) {
	var req studyGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название учебной группы должно содержать от 1 до 80 символов")
		return
	}

	studentIDs, err := a.resolveStudyGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeStudyGroupStudentError(w, err)
		return
	}

	id, err := a.store.CreateStudyGroup(
		r.Context(), name, userFromContext(r.Context()).ID, studentIDs,
	)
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

func (a *API) updateStudyGroup(w http.ResponseWriter, r *http.Request) {
	var req studyGroupRequest
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		writeError(w, http.StatusBadRequest, "название учебной группы должно содержать от 1 до 80 символов")
		return
	}
	studentIDs, err := a.resolveStudyGroupStudents(r, req.StudentIDs)
	if err != nil {
		writeStudyGroupStudentError(w, err)
		return
	}
	err = a.store.UpdateStudyGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
		name,
		studentIDs,
	)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "учебная группа не найдена")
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

func (a *API) deleteStudyGroup(w http.ResponseWriter, r *http.Request) {
	err := a.store.DeleteStudyGroup(
		r.Context(),
		r.PathValue("id"),
		userFromContext(r.Context()).ID,
	)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "учебная группа не найдена")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) resolveStudyGroupStudents(r *http.Request, input []string) ([]string, error) {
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

func writeStudyGroupStudentError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errDuplicateStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errInvalidStudentIDs):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		serverError(w, err)
	}
}
