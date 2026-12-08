package httpapi

import (
	"net/http"

	"backend/internal/store"
)

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()

	authed := func(h http.HandlerFunc) http.Handler { return a.requireAuth(h) }
	teacher := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(store.RoleTeacher, h)) }
	student := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(store.RoleStudent, h)) }

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Аутентификация и профиль
	mux.HandleFunc("POST /api/auth/register", a.register)
	mux.HandleFunc("POST /api/auth/login", a.login)
	mux.Handle("GET /api/me", authed(a.me))
	mux.Handle("PUT /api/me/profile", student(a.updateProfile))
	mux.Handle("GET /api/me/achievements", student(a.myAchievements))
	mux.Handle("GET /api/me/bonus-shop", student(a.myBonusShop))
	mux.Handle("POST /api/me/bonus-requests", student(a.createMyBonusRequest))
	mux.Handle("PUT /api/me/teacher-profile", teacher(a.updateTeacherProfile))
	mux.Handle("POST /api/me/password", authed(a.changePassword))
	mux.Handle("POST /api/students/{id}/password-reset", teacher(a.resetStudentPassword))

	// GitHub: статус интеграции, привязка аккаунта студента
	mux.Handle("GET /api/github/status", authed(a.githubStatus))
	mux.Handle("POST /api/github/link", student(a.startGitHubLink))
	mux.HandleFunc("GET /api/github/callback", a.githubCallback) // возврат из браузера: без заголовка Authorization
	mux.HandleFunc("POST /api/github/webhook", a.githubWebhook)  // от GitHub: проверяется подпись, не токен

	// Студенты
	mux.Handle("GET /api/students", teacher(a.listStudents))
	mux.Handle("GET /api/students/lookup", student(a.lookupStudent))

	// Команды (студенты); /api/groups — прежние имена маршрутов
	mux.Handle("GET /api/teams", student(a.listTeams))
	mux.Handle("POST /api/teams", student(a.createTeam))
	mux.Handle("GET /api/teams/{id}/github", student(a.getTeamGitHub))
	mux.Handle("GET /api/teams/{id}/readme", student(a.getTeamReadme))
	mux.Handle("GET /api/teams/{id}/board", student(a.getTeamBoard))
	mux.Handle("PUT /api/teams/{id}/board", student(a.saveTeamBoard))
	mux.Handle("POST /api/teams/{id}/repo", student(a.createTeamRepo))
	mux.Handle("POST /api/teams/{id}/repo/invites", student(a.resendTeamInvites))
	mux.Handle("GET /api/groups", student(a.listTeams))
	mux.Handle("POST /api/groups", student(a.createTeam))

	// Учебные группы и команды (преподаватели); /api/teacher/groups — прежние имена
	mux.Handle("GET /api/teacher/study-groups", teacher(a.listTeacherStudyGroups))
	mux.Handle("POST /api/teacher/study-groups", teacher(a.createStudyGroup))
	mux.Handle("PUT /api/teacher/study-groups/{id}", teacher(a.updateStudyGroup))
	mux.Handle("DELETE /api/teacher/study-groups/{id}", teacher(a.deleteStudyGroup))
	mux.Handle("GET /api/teacher/teams", teacher(a.listTeacherTeams))
	mux.Handle("PUT /api/teacher/teams/{id}/leader", teacher(a.setTeamLeader))
	mux.Handle("GET /api/teacher/teams/github", teacher(a.listTeacherTeamsGitHub))
	mux.Handle("GET /api/teacher/teams/contribution", teacher(a.listTeacherContributions))
	mux.Handle("GET /api/teacher/teams/{id}/commits", teacher(a.listTeacherTeamCommits))
	mux.Handle("POST /api/teacher/teams/{id}/commits/sync", teacher(a.syncTeacherTeamCommits))
	mux.Handle("GET /api/teacher/teams/{id}/board", teacher(a.getTeacherTeamBoard))
	mux.Handle("GET /api/teacher/teams/{id}/readme", teacher(a.getTeacherTeamReadme))
	mux.Handle("GET /api/teacher/groups", teacher(a.listTeacherStudyGroups))
	mux.Handle("POST /api/teacher/groups", teacher(a.createStudyGroup))
	mux.Handle("PUT /api/teacher/groups/{id}", teacher(a.updateStudyGroup))
	mux.Handle("DELETE /api/teacher/groups/{id}", teacher(a.deleteStudyGroup))

	// Чат
	mux.Handle("GET /api/chat/messages", authed(a.listChatMessages))
	mux.Handle("POST /api/chat/messages", authed(a.createChatMessage))
	mux.Handle("GET /api/chat/unread", authed(a.listUnreadChatMessages))

	// Модули и вложения
	mux.Handle("GET /api/modules", authed(a.listModules))
	mux.Handle("GET /api/modules/{id}", authed(a.getModule))
	mux.Handle("POST /api/modules/{id}/view", student(a.recordModuleView))
	mux.Handle("POST /api/modules/{id}/attachments/{aid}/complete", student(a.recordVideoCompletion))
	mux.Handle("POST /api/modules", teacher(a.createModule))
	mux.Handle("PUT /api/modules/{id}", teacher(a.updateModule))
	mux.Handle("DELETE /api/modules/{id}", teacher(a.deleteModule))
	mux.Handle("POST /api/modules/{id}/move", teacher(a.moveModule))
	mux.Handle("POST /api/modules/{id}/attachments", teacher(a.uploadAttachment))
	mux.Handle("POST /api/modules/{id}/links", teacher(a.addVideoLink))
	mux.Handle("DELETE /api/modules/{id}/attachments/{aid}", teacher(a.deleteAttachment))
	// Без заголовка Authorization (<video src> его не шлёт): доступ по подписанной ссылке.
	mux.HandleFunc("GET /api/files/{id}", a.serveFile)

	// Журнал оценок: преподаватель ведёт по группам, студент видит только свои
	mux.Handle("GET /api/journal/groups", teacher(a.listJournalGroups))
	mux.Handle("GET /api/journal/groups/{id}", teacher(a.getJournalGroup))
	mux.Handle("PUT /api/journal/scores", teacher(a.setJournalScore))
	mux.Handle("GET /api/journal/my", student(a.myJournal))
	mux.Handle("GET /api/teacher/bonus-requests", teacher(a.teacherBonusRequests))
	mux.Handle("POST /api/teacher/bonus-requests/{id}/review", teacher(a.reviewTeacherBonusRequest))

	// Задания
	// Учебная неделя: дата начала семестра задаётся преподавателем
	mux.Handle("GET /api/semester", authed(a.getSemester))
	mux.Handle("PUT /api/semester", teacher(a.setSemester))

	// Сдача проектов командами и проверка преподавателем
	mux.Handle("GET /api/submissions", student(a.mySubmissions))
	mux.Handle("PUT /api/tasks/{id}/submission", student(a.submitWork))
	mux.Handle("GET /api/teacher/submissions", teacher(a.listTeacherSubmissions))
	mux.Handle("GET /api/teacher/submissions/pending", teacher(a.pendingSubmissions))
	mux.Handle("GET /api/teacher/notifications", teacher(a.teacherNotifications))

	// ИИ-помощник: черновик командного проекта
	mux.Handle("GET /api/teacher/ai/status", teacher(a.aiStatus))
	mux.Handle("POST /api/teacher/ai/project-draft", teacher(a.aiProjectDraft))
	mux.Handle("PUT /api/teacher/submissions/{id}/review", teacher(a.reviewSubmission))

	mux.Handle("GET /api/tasks", authed(a.listTasks))
	mux.Handle("POST /api/tasks/{id}/start", student(a.recordTaskStart))
	mux.Handle("POST /api/tasks", teacher(a.createTask))
	mux.Handle("PUT /api/tasks/{id}", teacher(a.updateTask))
	mux.Handle("DELETE /api/tasks/{id}", teacher(a.deleteTask))

	return mux
}
