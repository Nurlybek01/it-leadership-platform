package store

// Схема БД. Применяется при каждом старте (всё идемпотентно: if not exists / do $migration$).
// Порядок важен: модули ссылаются на users, задания — на модули.
const schema = coreSchema + modulesSchema + tasksSchema + submissionsSchema + journalSchema + githubSchema + achievementsSchema + settingsSchema

const coreSchema = `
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
-- Поля профиля преподавателя.
alter table users add column if not exists job_title   text not null default '';
alter table users add column if not exists department  text not null default '';
alter table users add column if not exists contacts    text not null default '';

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

const modulesSchema = `
create table if not exists lecture_modules (
  id          uuid primary key default gen_random_uuid(),
  title       text not null check (char_length(btrim(title)) between 1 and 150),
  description text not null default '',
  content     text not null default '',
  position    int  not null default 0,
  published   boolean not null default false,
  created_by  uuid references users(id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create table if not exists module_attachments (
  id            uuid primary key default gen_random_uuid(),
  module_id     uuid not null references lecture_modules(id) on delete cascade,
  kind          text not null check (kind in ('video_file', 'video_link', 'file')),
  title         text not null,
  original_name text not null default '',
  stored_name   text not null default '',
  external_url  text not null default '',
  size          bigint not null default 0,
  position      int not null default 0,
  created_at    timestamptz not null default now()
);
create index if not exists module_attachments_module_idx on module_attachments (module_id);
create table if not exists app_meta (key text primary key);
`

const tasksSchema = `
create table if not exists module_tasks (
  id          uuid primary key default gen_random_uuid(),
  module_id   uuid not null references lecture_modules(id) on delete cascade,
  title       text not null check (char_length(btrim(title)) between 1 and 150),
  description text not null default '',
  week        int  not null default 1 check (week between 1 and 52),
  due_date    date,
  published   boolean not null default false,
  created_by  uuid references users(id) on delete set null,
  created_at  timestamptz not null default now(),
  updated_at  timestamptz not null default now()
);
create index if not exists module_tasks_module_idx on module_tasks (module_id);
`

// Журнал: фиксированная сетка оценок (недели, РК, экзамен), по строке на ячейку.
// Прежние таблицы journal_columns/journal_grades (свободные колонки) больше не
// используются, но намеренно не удаляются, чтобы не терять уже введённые оценки.
const journalSchema = `
create table if not exists journal_scores (
  student_id uuid not null references users(id) on delete cascade,
  slot       text not null check (slot ~ '^(w([1-9]|1[0-5])|rk1|rk2|exam)$'),
  score      int  not null check (score between 0 and 100),
  updated_at timestamptz not null default now(),
  primary key (student_id, slot)
);
`

// GitHub: привязанные аккаунты студентов и репозитории команд.
const githubSchema = `
create table if not exists github_accounts (
  user_id   uuid primary key references users(id) on delete cascade,
  github_id bigint not null unique,
  login     text   not null,
  linked_at timestamptz not null default now()
);
create table if not exists team_repos (
  team_id    uuid primary key references student_teams(id) on delete cascade,
  repo_name  text not null unique,
  created_by uuid references users(id) on delete set null,
  created_at timestamptz not null default now()
);
-- История коммитов репозитория команды (синхронизация и webhook push).
create table if not exists team_commits (
  id                  bigserial primary key,
  team_id             uuid not null references student_teams(id) on delete cascade,
  repo_name           text not null,
  sha                 text not null,
  message             text not null default '',
  author_github_login text not null default '',
  author_name         text not null default '',
  author_email        text not null default '',
  student_id          uuid references users(id) on delete set null,
  branch              text not null default '',
  additions           int  not null default 0,
  deletions           int  not null default 0,
  files_changed       jsonb not null default '[]',
  details_loaded      boolean not null default false,
  html_url            text not null default '',
  committed_at        timestamptz not null,
  unique (repo_name, sha)
);
create index if not exists team_commits_team_idx
  on team_commits (team_id, committed_at desc);
-- Kanban-доска команды: вся доска одним документом; version защищает от потери правок
-- при одновременном редактировании участниками.
create table if not exists team_boards (
  team_id    uuid primary key references student_teams(id) on delete cascade,
  columns    jsonb not null default '[]',
  version    int not null default 1,
  updated_at timestamptz not null default now(),
  updated_by uuid references users(id) on delete set null
);
`

// Общие настройки платформы (ключ — значение), например дата начала семестра.
const settingsSchema = `
create table if not exists app_settings (
  key   text primary key,
  value text not null
);
`

// Сдача проекта командой: одна запись на пару «проект — команда». Преподаватель принимает
// работу или возвращает её на доработку с комментарием; повторная сдача снова ставит
// статус submitted.
const submissionsSchema = `
create table if not exists task_submissions (
  id             uuid primary key default gen_random_uuid(),
  task_id        uuid not null references module_tasks(id) on delete cascade,
  team_id        uuid not null references student_teams(id) on delete cascade,
  submitted_by   uuid references users(id) on delete set null,
  url            text not null default '',
  comment        text not null default '',
  status         text not null default 'submitted' check (status in ('submitted', 'accepted', 'returned')),
  review_comment text not null default '',
  reviewed_at    timestamptz,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  unique (task_id, team_id)
);
create index if not exists task_submissions_team_idx on task_submissions (team_id);
`

const achievementsSchema = `
create table if not exists student_achievements (
  user_id   uuid not null references users(id) on delete cascade,
  badge_id  text not null,
  points    int not null default 0 check (points >= 0),
  earned_at timestamptz not null default now(),
  primary key (user_id, badge_id)
);
create table if not exists student_downloaded_attachments (
  user_id        uuid not null references users(id) on delete cascade,
  attachment_id  uuid not null references module_attachments(id) on delete cascade,
  downloaded_at  timestamptz not null default now(),
  primary key (user_id, attachment_id)
);
create table if not exists student_module_views (
  user_id    uuid not null references users(id) on delete cascade,
  module_id  uuid not null references lecture_modules(id) on delete cascade,
  viewed_at  timestamptz not null default now(),
  primary key (user_id, module_id)
);
create table if not exists student_task_starts (
  user_id    uuid not null references users(id) on delete cascade,
  task_id    uuid not null references module_tasks(id) on delete cascade,
  started_at timestamptz not null default now(),
  primary key (user_id, task_id)
);
alter table student_achievements
  add column if not exists points int not null default 0;
update student_achievements
set points = case badge_id
  when 'intro' then 50
  when 'first-lecture' then 50
  when 'team-builder' then 100
  when 'collector' then 75
  when 'collection' then 250
  when 'master' then 500
  when 'all-lectures' then 200
  when 'cinema' then 75
  when 'theory-practice' then 100
  else points
end
where points = 0;

create table if not exists student_bonus_requests (
  id          uuid primary key default gen_random_uuid(),
  student_id  uuid not null references users(id) on delete cascade,
  kind        text not null check (kind in ('absence', 'score_bonus', 'retake')),
  target      text not null,
  amount      int not null check (amount > 0),
  cost        int not null check (cost > 0),
  status      text not null default 'pending'
              check (status in ('pending', 'approved', 'rejected')),
  reviewed_by uuid references users(id) on delete set null,
  review_note text not null default '',
  reviewed_at timestamptz,
  created_at  timestamptz not null default now()
);
create index if not exists student_bonus_requests_student_idx
  on student_bonus_requests (student_id, created_at desc);
create index if not exists student_bonus_requests_pending_idx
  on student_bonus_requests (status, created_at)
  where status = 'pending';
`
