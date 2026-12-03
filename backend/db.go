package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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
	direction, password_hash`

var (
	ErrEmailTaken            = errors.New("email уже зарегистрирован")
	ErrNotFound              = errors.New("не найдено")
	ErrStudentAlreadyGrouped = errors.New("один или несколько студентов уже состоят в другой группе")
)

const schema = `
create table if not exists users (
  id            uuid primary key default gen_random_uuid(),
  name          text not null check (char_length(btrim(name)) between 1 and 100),
  email         text not null,
  password_hash text not null,
  role          text not null check (role in ('student', 'teacher')),
  created_at    timestamptz not null default now()
);
create unique index if not exists users_email_lower_idx on users (lower(email));
alter table users add column if not exists nickname    text not null default '';
alter table users add column if not exists bio         text not null default '';
alter table users add column if not exists study_group text not null default '';
alter table users add column if not exists direction   text not null default '';

create table if not exists student_groups (
  id         uuid primary key default gen_random_uuid(),
  name       text not null check (char_length(btrim(name)) between 1 and 80),
  created_by uuid not null references users(id) on delete cascade,
  created_at timestamptz not null default now()
);
create table if not exists student_group_members (
  group_id uuid not null references student_groups(id) on delete cascade,
  user_id  uuid not null references users(id) on delete cascade,
  position int  not null,
  primary key (group_id, user_id)
);
create index if not exists student_group_members_user_idx on student_group_members (user_id);

create table if not exists chat_messages (
  id         uuid primary key default gen_random_uuid(),
  group_id   uuid references student_groups(id) on delete cascade,
  sender_id  uuid not null references users(id) on delete cascade,
  content    text not null check (char_length(btrim(content)) between 1 and 4000),
  created_at timestamptz not null default now()
);
create index if not exists chat_messages_group_created_idx
  on chat_messages (group_id, created_at, id);

create table if not exists chat_reads (
  user_id                uuid not null references users(id) on delete cascade,
  room_id                text not null,
  last_read_at           timestamptz not null,
  last_read_message_id   uuid not null,
  primary key (user_id, room_id)
);

create table if not exists study_groups (
  id         uuid primary key default gen_random_uuid(),
  name       text not null check (char_length(btrim(name)) between 1 and 80),
  created_by uuid not null references users(id) on delete cascade,
  created_at timestamptz not null default now()
);
create table if not exists study_group_members (
  group_id uuid not null references study_groups(id) on delete cascade,
  user_id  uuid not null references users(id) on delete cascade,
  position int  not null,
  primary key (group_id, user_id)
);
create index if not exists study_group_members_user_idx
  on study_group_members (user_id);

create table if not exists student_teams (
  id         uuid primary key default gen_random_uuid(),
  name       text not null check (char_length(btrim(name)) between 1 and 80),
  created_by uuid not null references users(id) on delete cascade,
  created_at timestamptz not null default now()
);
create table if not exists student_team_members (
  team_id uuid not null references student_teams(id) on delete cascade,
  user_id uuid not null references users(id) on delete cascade,
  position int not null,
  primary key (team_id, user_id)
);
create index if not exists student_team_members_user_idx
  on student_team_members (user_id);
alter table student_teams
  add column if not exists leader_id uuid references users(id) on delete set null;

alter table chat_messages
  add column if not exists team_id uuid references student_teams(id) on delete cascade;
create index if not exists chat_messages_team_created_idx
  on chat_messages (team_id, created_at, id);

create table if not exists schema_migrations (
  name       text primary key,
  applied_at timestamptz not null default now()
);
do $migration$
begin
  if not exists (
    select 1 from schema_migrations where name = 'split_study_groups_and_teams_v1'
  ) then
    insert into study_groups (id, name, created_by, created_at)
    select g.id, g.name, g.created_by, g.created_at
    from student_groups g
    join users creator on creator.id = g.created_by
    where creator.role = 'teacher'
    on conflict (id) do nothing;
    insert into study_group_members (group_id, user_id, position)
    select m.group_id, m.user_id, m.position
    from student_group_members m
    join student_groups g on g.id = m.group_id
    join users creator on creator.id = g.created_by
    where creator.role = 'teacher'
    on conflict (group_id, user_id) do nothing;

    insert into student_teams (id, name, created_by, created_at)
    select g.id, g.name, g.created_by, g.created_at
    from student_groups g
    join users creator on creator.id = g.created_by
    where creator.role = 'student'
    on conflict (id) do nothing;
    insert into student_team_members (team_id, user_id, position)
    select m.group_id, m.user_id, m.position
    from student_group_members m
    join student_groups g on g.id = m.group_id
    join users creator on creator.id = g.created_by
    where creator.role = 'student'
    on conflict (team_id, user_id) do nothing;

    update chat_messages cm
    set team_id = g.id
    from student_groups g
    join users creator on creator.id = g.created_by
    where cm.group_id = g.id
      and creator.role = 'student'
      and cm.team_id is null;

    insert into schema_migrations (name)
    values ('split_study_groups_and_teams_v1');
  end if;
end;
$migration$;
`

type Store struct{ pool *pgxpool.Pool }

func openStore(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	if _, err := pool.Exec(ctx, schema+modulesSchema+tasksSchema); err != nil {
		pool.Close()
		return nil, err
	}
	if err := ensureSingleGroupMembership(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	if err := ensureSingleStudyGroupMembership(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	s := &Store{pool: pool}
	if err := s.seedTasksAfterModules(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { s.pool.Close() }

func ensureSingleStudyGroupMembership(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `lock table study_group_members in share row exclusive mode`); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
		select user_id::text, string_agg(group_id::text, ', ' order by group_id)
		from study_group_members
		group by user_id
		having count(*) > 1
		order by user_id`)
	if err != nil {
		return err
	}
	conflicts := []string{}
	for rows.Next() {
		var userID, groupIDs string
		if err := rows.Scan(&userID, &groupIDs); err != nil {
			rows.Close()
			return err
		}
		conflicts = append(conflicts, fmt.Sprintf("user %s: groups %s", userID, groupIDs))
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return fmt.Errorf(
			"students already belong to multiple study groups; resolve these memberships before startup: %s",
			strings.Join(conflicts, "; "),
		)
	}
	if _, err := tx.Exec(ctx, `
		create unique index if not exists study_group_members_user_unique_idx
		on study_group_members (user_id)`); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func ensureSingleGroupMembership(ctx context.Context, pool *pgxpool.Pool) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, `lock table student_group_members in share row exclusive mode`); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
		select user_id::text, string_agg(group_id::text, ', ' order by group_id)
		from student_group_members
		group by user_id
		having count(*) > 1
		order by user_id`)
	if err != nil {
		return err
	}
	conflicts := []string{}
	for rows.Next() {
		var userID, groupIDs string
		if err := rows.Scan(&userID, &groupIDs); err != nil {
			rows.Close()
			return err
		}
		conflicts = append(conflicts, fmt.Sprintf("user %s: groups %s", userID, groupIDs))
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return fmt.Errorf(
			"students already belong to multiple groups; resolve these memberships before startup: %s",
			strings.Join(conflicts, "; "),
		)
	}
	if _, err := tx.Exec(ctx, `
		create unique index if not exists student_group_members_user_unique_idx
		on student_group_members (user_id)`); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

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
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Nickname, &u.Bio, &u.StudyGroup, &u.Direction, &u.PasswordHash)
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
		       u.direction, u.password_hash, coalesce(m.group_id::text, ''), coalesce(g.name, '')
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
			&u.Direction, &u.PasswordHash, &u.GroupID, &u.GroupName,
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
	return scanUser(s.pool.QueryRow(ctx,
		`update users set name = $2, nickname = $3, bio = $4, direction = $5
		 where id::text = $1 returning `+userCols,
		id, p.Name, p.Nickname, p.Bio, p.Direction))
}
