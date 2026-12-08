package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Role string

const (
	RoleStudent Role = "student"
	RoleTeacher Role = "teacher"
)

type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         Role   `json:"role"`
	Nickname     string `json:"nickname"`
	Bio          string `json:"bio"`
	StudyGroup   string `json:"studyGroup"`
	Direction    string `json:"direction"`
	GroupID      string `json:"groupId,omitempty"`
	GroupName    string `json:"groupName,omitempty"`
	GitHubLogin  string `json:"githubLogin"`
	Position     string `json:"position"`   // должность / специализация (преподаватель)
	Department   string `json:"department"` // кафедра / дисциплина (преподаватель)
	Contacts     string `json:"contacts"`   // как связаться: Telegram, часы консультаций (преподаватель)
	PasswordHash string `json:"-"`
}

// userCols — список колонок в порядке, ожидаемом scanUser.
const userCols = `id, name, email, role, nickname, bio,
	coalesce((
		select sg.name
		from study_group_members m
		join study_groups sg on sg.id = m.group_id
		where m.user_id = users.id
	), '') as study_group,
	direction, password_hash,
	coalesce((select login from github_accounts ga where ga.user_id = users.id), '') as github_login,
	job_title, department, contacts`

func (s *Store) CreateUser(ctx context.Context, name, email, hash string, role Role) (User, error) {
	u := User{Name: name, Email: email, Role: role}
	err := s.pool.QueryRow(ctx,
		`insert into users (name, email, password_hash, role) values ($1, $2, $3, $4) returning id`,
		name, email, hash, string(role)).Scan(&u.ID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailTaken
	}
	return u, err
}

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Nickname, &u.Bio, &u.StudyGroup, &u.Direction, &u.PasswordHash, &u.GitHubLogin,
		&u.Position, &u.Department, &u.Contacts)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select `+userCols+` from users where lower(email) = lower($1)`, email))
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select `+userCols+` from users where id::text = $1`, id))
}

func (s *Store) ListByRole(ctx context.Context, role Role) ([]User, error) {
	rows, err := s.pool.Query(ctx,
		`select `+userCols+` from users where role = $1 order by name`, string(role))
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

func (s *Store) ListStudents(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, `
		select u.id, u.name, u.email, u.role, u.nickname, u.bio, coalesce(g.name, ''),
		       u.direction, u.password_hash, coalesce(m.group_id::text, ''), coalesce(g.name, ''),
		       coalesce((select ga.login from github_accounts ga where ga.user_id = u.id), '')
		from users u
		left join study_group_members m on m.user_id = u.id
		left join study_groups g on g.id = m.group_id
		where u.role = 'student'
		order by lower(u.name), u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	students := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Email, &u.Role, &u.Nickname, &u.Bio, &u.StudyGroup,
			&u.Direction, &u.PasswordHash, &u.GroupID, &u.GroupName, &u.GitHubLogin,
		); err != nil {
			return nil, err
		}
		students = append(students, u)
	}
	return students, rows.Err()
}

type Profile struct {
	Name      string
	Nickname  string
	Bio       string
	Direction string
}

func (s *Store) UpdateProfile(ctx context.Context, id string, p Profile) (User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	u, err := scanUser(tx.QueryRow(ctx,
		`update users set name = $2, nickname = $3, bio = $4, direction = $5
		 where id::text = $1 returning `+userCols,
		id, p.Name, p.Nickname, p.Bio, p.Direction))
	if err != nil {
		return User{}, err
	}
	if err := awardProfileAchievement(ctx, tx, id); err != nil {
		return User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return u, nil
}

// TeacherProfile — редактируемые поля профиля преподавателя.
type TeacherProfile struct {
	Name       string
	Nickname   string
	Position   string
	Department string
	Contacts   string
	Bio        string
}

func (s *Store) UpdateTeacherProfile(ctx context.Context, id string, p TeacherProfile) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`update users set name = $2, nickname = $3, job_title = $4, department = $5,
		        contacts = $6, bio = $7
		 where id::text = $1 and role = 'teacher' returning `+userCols,
		id, p.Name, p.Nickname, p.Position, p.Department, p.Contacts, p.Bio))
}

// SetPassword сохраняет новый хеш пароля пользователя.
func (s *Store) SetPassword(ctx context.Context, id, hash string) error {
	tag, err := s.pool.Exec(ctx, `update users set password_hash = $2 where id::text = $1`, id, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// IsStudent сообщает, что пользователь существует и он студент.
func (s *Store) IsStudent(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx,
		`select exists (select 1 from users where id::text = $1 and role = 'student')`, id).Scan(&ok)
	return ok, err
}

func (s *Store) StudentByEmail(ctx context.Context, email, userID string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx,
		`select `+userCols+` from users
		 where lower(email) = lower($1)
		   and role = 'student'
		   and users.id::text <> $2`, email, userID))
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
