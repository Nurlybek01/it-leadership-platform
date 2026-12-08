import type { User } from '../../../../entities/user/model/types'
import { directionLabels } from '../../../../entities/user/model/directions'
import type { ModuleTask } from '../../../../entities/task/model/types'
import { formatDue, isOverdue } from '../../../../entities/task/model/types'
import type { Submission } from '../../../../entities/submission/model/types'
import { StatusChip } from '../../../../entities/submission/ui/StatusChip'
import { SemesterWeekCard } from '../../../../entities/semester/ui/SemesterWeekCard'
import { isCurrentWeek, useSemester } from '../../../../entities/semester/model/useSemester'
import { finalScore, formatScore, toScoreMap, type MyScore } from '../../../../entities/journal/model/types'
import { navigate } from '../../../../shared/lib/router'
import { useApiData } from '../../../../shared/lib/useApiData'
import { Icon, type IconName } from '../../../../shared/ui/Icon'
import { allBadges, getLevelInfo } from '../../achievements/model/achievements'
import { useAchievements } from '../../achievements/model/useAchievements'

type Team = { id: string; name: string; leaderId?: string; members: { id: string; name: string }[] }

function getInitials(name: string) {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part[0])
    .join('')
    .toLocaleUpperCase('ru')
}

const go = (path: string) => (event: { button: number; metaKey: boolean; ctrlKey: boolean; shiftKey: boolean; altKey: boolean; preventDefault: () => void }) => {
  if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
  event.preventDefault()
  navigate(path)
}

export function StudentHomePage({ user }: { user: User }) {
  const firstName = user.name.split(' ')[0]
  const { earnedBadges, totalXp, loading: achievementsLoading, error: achievementsError } = useAchievements()
  const recentBadges = earnedBadges.slice(-3).reverse()
  const { level, xpInLevel, xpForLevel } = getLevelInfo(totalXp)
  const { data: tasks } = useApiData<ModuleTask[]>('/api/tasks')
  const { data: submissions } = useApiData<Submission[]>('/api/submissions')
  const { data: myScores } = useApiData<MyScore[]>('/api/journal/my')
  const { data: teams } = useApiData<Team[]>('/api/teams')
  const { data: semester } = useSemester()

  const byTask = new Map((submissions ?? []).map((item) => [item.taskId, item]))
  const total = tasks?.length ?? 0
  const accepted = (submissions ?? []).filter((item) => item.status === 'accepted').length
  const scores = toScoreMap(myScores ?? [])
  const weekScores = (myScores ?? []).filter((score) => /^w\d+$/.test(score.slot))
  const average = weekScores.length
    ? weekScores.reduce((sum, score) => sum + score.score, 0) / weekScores.length
    : null
  const final = finalScore(scores)

  // Что делать сейчас: всё, что не принято, — сначала возвращённое, затем ближайшие сроки и текущая неделя.
  const rank = (task: ModuleTask) => {
    const status = byTask.get(task.id)?.status
    if (status === 'returned') return 0
    if (!status && isOverdue(task)) return 1
    if (!status && isCurrentWeek(semester, task.week)) return 2
    if (!status) return 3
    return 4 // сдано, ждёт проверки
  }
  const todo = (tasks ?? [])
    .filter((task) => byTask.get(task.id)?.status !== 'accepted')
    .sort((a, b) => rank(a) - rank(b) || (a.dueDate || '9999').localeCompare(b.dueDate || '9999') || a.week - b.week)
    .slice(0, 5)

  const stats = [
    { value: tasks && submissions ? `${accepted} из ${total}` : '…', label: 'Проектов принято', color: 'bg-success-500' },
    { value: myScores ? (average === null ? '—' : formatScore(average)) : '…', label: 'Средний балл за недели', color: 'bg-brand-500' },
    { value: myScores ? (final === null ? '—' : formatScore(final)) : '…', label: 'Итоговая оценка', color: 'bg-accent-500' },
    { value: achievementsLoading ? '…' : achievementsError ? '—' : String(earnedBadges.length), label: 'Получено достижений', color: 'bg-success-500' },
  ]

  return (
    <>
      <div>
        <p className="text-label font-bold uppercase text-brand-600">Личный кабинет студента</p>
        <h1 className="mt-3 font-display text-heading-xl font-bold tracking-tight text-ink-950 sm:text-display-md">Привет, {firstName}!</h1>
        <p className="mt-3 text-body-md text-ink-500">Что нужно сделать, твои оценки и команда — в одном месте.</p>
      </div>

      <SemesterWeekCard />

      <section className="relative mt-6 overflow-hidden rounded-xl bg-gradient-to-br from-brand-700 via-brand-600 to-accent-500 p-6 text-white shadow-[var(--shadow-card)] sm:p-8" aria-labelledby="student-profile-title">
        <div aria-hidden="true" className="absolute -right-12 -top-20 size-64 rounded-full border-[32px] border-white/10" />
        <div aria-hidden="true" className="absolute -bottom-28 right-1/4 size-56 rounded-full bg-white/10 blur-2xl" />
        <div className="relative flex flex-col gap-7 md:flex-row md:items-center md:justify-between">
          <div className="flex items-center gap-4">
            <div className="flex size-16 shrink-0 items-center justify-center rounded-xl border border-white/20 bg-white/15 font-display text-heading-lg font-bold shadow-inner sm:size-20 sm:text-display-md">
              {getInitials(user.name)}
            </div>
            <div className="min-w-0">
              <p className="text-label font-bold uppercase tracking-wider text-brand-100">Твой профиль</p>
              <h2 className="mt-1 truncate font-display text-heading-lg font-bold sm:text-heading-xl" id="student-profile-title">{user.name}</h2>
              <p className="mt-1 truncate text-body-sm text-white/75">{user.nickname ? `@${user.nickname} · ` : ''}{user.email}</p>
            </div>
          </div>
          <div className="grid gap-3 sm:grid-cols-2 md:min-w-[360px]">
            <ProfileDetail icon="users" label="Учебная группа" value={user.studyGroup || 'Не указана'} />
            <ProfileDetail icon="target" label="Направление в IT" value={user.direction ? (directionLabels[user.direction] ?? user.direction) : 'Не выбрано'} />
          </div>
        </div>
        <div className="relative mt-6 flex items-center gap-3 border-t border-white/15 pt-4">
          <span className="shrink-0 rounded-pill bg-white/15 px-3 py-1 text-body-xs font-bold">Уровень {achievementsLoading ? '…' : achievementsError ? '—' : level}</span>
          <div className="h-2 flex-1 overflow-hidden rounded-pill bg-white/15" role="progressbar" aria-label="Прогресс до следующего уровня" aria-valuemin={0} aria-valuemax={xpForLevel} aria-valuenow={xpInLevel}>
            <div className="h-full rounded-pill bg-white" style={{ width: `${(xpInLevel / xpForLevel) * 100}%` }} />
          </div>
          <span className="shrink-0 text-body-xs font-semibold tabular-nums">{achievementsLoading ? '…' : achievementsError ? '—' : `${totalXp} XP`}</span>
        </div>
        <p className="relative mt-4 text-body-sm leading-relaxed text-white/85">
          {user.bio || 'Расскажите о себе в профиле — нажмите на свою почту в правом верхнем углу.'}
        </p>
      </section>

      <section className="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-4" aria-label="Учебная статистика">
        {stats.map((stat) => (
          <article className="rounded-xl border border-[var(--color-border)] bg-white p-5 shadow-[var(--shadow-card)]" key={stat.label}>
            <div className={`size-2.5 rounded-full ${stat.color}`} />
            <p className="mt-5 text-data-xl font-bold text-ink-950">{stat.value}</p>
            <p className="mt-1 text-body-sm text-ink-500">{stat.label}</p>
          </article>
        ))}
      </section>

      <section className="mt-8 grid gap-6 lg:grid-cols-[1.4fr_0.8fr]" aria-label="Задачи и команда">
        <article className="rounded-xl border border-[var(--color-border)] bg-white p-6 shadow-[var(--shadow-card)] sm:p-8">
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <p className="text-label font-bold uppercase text-brand-600">Ближайшее</p>
              <h2 className="mt-2 text-heading-lg font-bold text-ink-950">Что нужно сделать</h2>
            </div>
            <a className="inline-flex items-center gap-1.5 text-body-xs font-semibold text-brand-700 hover:text-brand-900" href="/dashboard/projects" onClick={go('/dashboard/projects')}>
              Все проекты <Icon name="arrow" className="size-3.5" />
            </a>
          </div>

          {!tasks && <p className="mt-6 text-body-sm text-ink-500" role="status">Загружаем…</p>}
          {tasks && todo.length === 0 && (
            <p className="mt-6 rounded-lg bg-ink-50 p-4 text-body-sm text-ink-500">
              {total === 0 ? 'Преподаватель пока не опубликовал проекты.' : 'Все проекты приняты — отличная работа!'}
            </p>
          )}
          <ul className="mt-5 space-y-3">
            {todo.map((task) => {
              const submission = byTask.get(task.id)
              return (
                <li key={task.id}>
                  <a className="flex flex-wrap items-center gap-3 rounded-lg border border-[var(--color-border)] p-4 transition-shadow hover:shadow-[var(--shadow-card)]" href="/dashboard/projects" onClick={go('/dashboard/projects')}>
                    <span className="shrink-0 rounded-md bg-brand-50 px-2.5 py-1 text-[11px] font-bold text-brand-700">Неделя {task.week}</span>
                    <span className="min-w-0 flex-1 text-body-sm font-bold text-ink-900">{task.title}</span>
                    <StatusChip status={submission?.status} />
                    <span className={`shrink-0 text-body-xs font-semibold ${!submission && isOverdue(task) ? 'text-danger-600' : 'text-ink-500'}`}>
                      {task.dueDate ? (isOverdue(task) && !submission ? `просрочено · ${formatDue(task.dueDate)}` : `до ${formatDue(task.dueDate)}`) : 'без срока'}
                    </span>
                  </a>
                  {submission?.status === 'returned' && (
                    <p className="mt-1 px-1 text-body-xs text-warning-600">Вернули на доработку: {submission.reviewComment}</p>
                  )}
                </li>
              )
            })}
          </ul>
        </article>

        <div className="space-y-6">
          <article className="rounded-xl border border-[var(--color-border)] bg-white p-6 shadow-[var(--shadow-card)] sm:p-8">
            <p className="text-label font-bold uppercase text-brand-600">Твои успехи</p>
            <h2 className="mt-2 text-heading-lg font-bold text-ink-950">Достижения</h2>
            {achievementsError && <p className="mt-4 text-body-sm text-red-600" role="alert">Не удалось загрузить достижения: {achievementsError}</p>}
            <div className="mt-5 space-y-4">
              {achievementsLoading ? (
                <p className="text-body-sm text-ink-500" role="status">Загружаем достижения…</p>
              ) : recentBadges.map((badge) => (
                <div className="flex items-center gap-3" key={badge.id}>
                  <span className="flex size-10 shrink-0 items-center justify-center rounded-md text-white [&>svg]:size-5" style={{ backgroundColor: badge.colorInner }}>{badge.icon}</span>
                  <div className="min-w-0">
                    <h3 className="text-body-sm font-bold text-ink-800">{badge.title}</h3>
                    <p className="mt-0.5 text-body-xs leading-relaxed text-ink-500">{badge.description}</p>
                  </div>
                </div>
              ))}
              {!achievementsLoading && !achievementsError && recentBadges.length === 0 && <p className="text-body-sm text-ink-500">Пока нет достижений — всё впереди.</p>}
            </div>
            <div className="mt-6 rounded-lg bg-ink-50 p-3 text-body-xs leading-relaxed text-ink-500">Открыто {achievementsLoading ? '…' : achievementsError ? '—' : earnedBadges.length} из {allBadges.length} достижений. Полный список — во вкладке «Достижения».</div>
          </article>

          <article className="rounded-xl border border-[var(--color-border)] bg-white p-6 shadow-[var(--shadow-card)] sm:p-8">
          <p className="text-label font-bold uppercase text-brand-600">Работа в команде</p>
          <h2 className="mt-2 text-heading-lg font-bold text-ink-950">Моя команда</h2>
          {!teams && <p className="mt-5 text-body-sm text-ink-500" role="status">Загружаем…</p>}
          {teams && teams.length === 0 && (
            <>
              <p className="mt-5 text-body-sm text-ink-500">Вы пока не состоите в команде. Создайте её, чтобы сдавать проекты.</p>
              <a className="mt-4 inline-flex rounded-lg bg-brand-600 px-4 py-2.5 text-body-sm font-semibold text-white hover:bg-brand-700" href="/dashboard/team" onClick={go('/dashboard/team')}>Создать команду</a>
            </>
          )}
          <div className="mt-5 space-y-4">
            {teams?.map((team) => (
              <a className="block rounded-lg border border-[var(--color-border)] p-4 hover:shadow-[var(--shadow-card)]" href="/dashboard/team" key={team.id} onClick={go('/dashboard/team')}>
                <p className="text-body-md font-bold text-ink-900">{team.name}</p>
                <div className="mt-3 flex -space-x-2" aria-label={`${team.members.length} участников`}>
                  {team.members.map((member) => (
                    <span className="flex size-8 items-center justify-center rounded-full border-2 border-white bg-ink-100 text-[10px] font-bold text-ink-600" key={member.id} title={member.name}>
                      {getInitials(member.name)}
                    </span>
                  ))}
                </div>
                <p className="mt-3 text-body-xs text-ink-500">
                  {team.members.length} участн. · лидер: {team.members.find((m) => m.id === team.leaderId)?.name ?? 'не назначен'}
                </p>
              </a>
            ))}
          </div>
          </article>
        </div>
      </section>
    </>
  )
}

function ProfileDetail({ icon, label, value }: { icon: IconName; label: string; value: string }) {
  return (
    <div className="rounded-lg border border-white/15 bg-white/10 p-3.5">
      <div className="flex items-center gap-2 text-body-xs font-medium text-white/70"><Icon name={icon} className="size-4" />{label}</div>
      <p className="mt-2 text-body-sm font-bold text-white">{value}</p>
    </div>
  )
}
