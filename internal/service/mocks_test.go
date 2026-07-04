package service

import (
	"context"
	"errors"
	"time"

	"taskmanager/internal/domain"
	"taskmanager/internal/repository"
)

// --- mockUserRepository ---

type mockUserRepository struct {
	users     map[int64]*domain.User
	byEmail   map[string]*domain.User
	nextID    int64
	createErr error
	getErr    error
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:   make(map[int64]*domain.User),
		byEmail: make(map[string]*domain.User),
		nextID:  1,
	}
}

func (m *mockUserRepository) Create(_ context.Context, u *domain.User) (int64, error) {
	if m.createErr != nil {
		return 0, m.createErr
	}
	if _, exists := m.byEmail[u.Email]; exists {
		return 0, repository.ErrDuplicate
	}
	id := m.nextID
	m.nextID++
	stored := *u
	stored.ID = id
	m.users[id] = &stored
	m.byEmail[u.Email] = &stored
	return id, nil
}

func (m *mockUserRepository) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	u, ok := m.byEmail[email]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

func (m *mockUserRepository) GetByID(_ context.Context, id int64) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return u, nil
}

// --- mockTeamRepository ---

type mockTeamRepository struct {
	teams            map[int64]*domain.Team
	memberships      map[string]*domain.TeamMember // key: teamID:userID
	nextTeamID       int64
	nextMemberID     int64
	createErr        error
	addMemberErr     error
	listForUserErr   error
	getMembershipErr error
	isMemberErr      error
	getByIDErr       error
}

func newMockTeamRepository() *mockTeamRepository {
	return &mockTeamRepository{
		teams:        make(map[int64]*domain.Team),
		memberships:  make(map[string]*domain.TeamMember),
		nextTeamID:   1,
		nextMemberID: 1,
	}
}

func membershipKey(teamID, userID int64) string {
	return keyOf(teamID) + ":" + keyOf(userID)
}

func keyOf(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	pos := len(buf)
	for v > 0 {
		pos--
		buf[pos] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func (m *mockTeamRepository) CreateWithOwner(_ context.Context, name string, ownerID int64) (*domain.Team, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	id := m.nextTeamID
	m.nextTeamID++
	team := &domain.Team{ID: id, Name: name, CreatedBy: ownerID, CreatedAt: time.Now()}
	m.teams[id] = team

	memberID := m.nextMemberID
	m.nextMemberID++
	m.memberships[membershipKey(id, ownerID)] = &domain.TeamMember{
		ID: memberID, TeamID: id, UserID: ownerID, Role: domain.RoleOwner, JoinedAt: time.Now(),
	}

	return team, nil
}

func (m *mockTeamRepository) GetByID(_ context.Context, id int64) (*domain.Team, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	t, ok := m.teams[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return t, nil
}

func (m *mockTeamRepository) ListForUser(_ context.Context, userID int64) ([]domain.Team, error) {
	if m.listForUserErr != nil {
		return nil, m.listForUserErr
	}
	var result []domain.Team
	for _, mem := range m.memberships {
		if mem.UserID == userID {
			if t, ok := m.teams[mem.TeamID]; ok {
				result = append(result, *t)
			}
		}
	}
	return result, nil
}

func (m *mockTeamRepository) GetMembership(_ context.Context, teamID, userID int64) (*domain.TeamMember, error) {
	if m.getMembershipErr != nil {
		return nil, m.getMembershipErr
	}
	mem, ok := m.memberships[membershipKey(teamID, userID)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return mem, nil
}

func (m *mockTeamRepository) AddMember(_ context.Context, teamID, userID int64, role domain.TeamRole) error {
	if m.addMemberErr != nil {
		return m.addMemberErr
	}
	key := membershipKey(teamID, userID)
	if _, exists := m.memberships[key]; exists {
		return repository.ErrDuplicate
	}
	memberID := m.nextMemberID
	m.nextMemberID++
	m.memberships[key] = &domain.TeamMember{ID: memberID, TeamID: teamID, UserID: userID, Role: role, JoinedAt: time.Now()}
	return nil
}

func (m *mockTeamRepository) IsMember(_ context.Context, teamID, userID int64) (bool, error) {
	if m.isMemberErr != nil {
		return false, m.isMemberErr
	}
	_, ok := m.memberships[membershipKey(teamID, userID)]
	return ok, nil
}

// --- mockTaskRepository ---

type mockTaskRepository struct {
	tasks             map[int64]*domain.Task
	history           []domain.TaskHistory
	nextTaskID        int64
	nextHistID        int64
	updateErr         error
	getByIDErr        error
	getByIDFailOnCall int
	getByIDCalls      int
	listErr           error
	addHistErr        error
	listHistErr       error
}

func newMockTaskRepository() *mockTaskRepository {
	return &mockTaskRepository{
		tasks:      make(map[int64]*domain.Task),
		nextTaskID: 1,
		nextHistID: 1,
	}
}

func (m *mockTaskRepository) Create(_ context.Context, t *domain.Task) (int64, error) {
	id := m.nextTaskID
	m.nextTaskID++
	stored := *t
	stored.ID = id
	stored.CreatedAt = time.Now()
	stored.UpdatedAt = time.Now()
	m.tasks[id] = &stored
	return id, nil
}

func (m *mockTaskRepository) GetByID(_ context.Context, id int64) (*domain.Task, error) {
	m.getByIDCalls++
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	if m.getByIDFailOnCall != 0 && m.getByIDCalls == m.getByIDFailOnCall {
		return nil, errors.New("mock: injected failure on GetByID")
	}
	t, ok := m.tasks[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copyT := *t
	return &copyT, nil
}

func (m *mockTaskRepository) Update(_ context.Context, t *domain.Task) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, ok := m.tasks[t.ID]; !ok {
		return repository.ErrNotFound
	}
	stored := *t
	stored.UpdatedAt = time.Now()
	m.tasks[t.ID] = &stored
	return nil
}

func (m *mockTaskRepository) List(_ context.Context, f repository.TaskFilter) ([]domain.Task, int64, error) {
	if m.listErr != nil {
		return nil, 0, m.listErr
	}
	var filtered []domain.Task
	for _, t := range m.tasks {
		if t.TeamID != f.TeamID {
			continue
		}
		if f.Status != "" && string(t.Status) != f.Status {
			continue
		}
		if f.AssigneeID != nil && (t.AssigneeID == nil || *t.AssigneeID != *f.AssigneeID) {
			continue
		}
		filtered = append(filtered, *t)
	}
	return filtered, int64(len(filtered)), nil
}

func (m *mockTaskRepository) AddHistory(_ context.Context, h *domain.TaskHistory) error {
	if m.addHistErr != nil {
		return m.addHistErr
	}
	id := m.nextHistID
	m.nextHistID++
	stored := *h
	stored.ID = id
	stored.CreatedAt = time.Now()
	m.history = append(m.history, stored)
	return nil
}

func (m *mockTaskRepository) ListHistory(_ context.Context, taskID int64) ([]domain.TaskHistory, error) {
	if m.listHistErr != nil {
		return nil, m.listHistErr
	}
	var result []domain.TaskHistory
	for _, h := range m.history {
		if h.TaskID == taskID {
			result = append(result, h)
		}
	}
	return result, nil
}

// --- mockCommentRepository ---

type mockCommentRepository struct {
	comments  map[int64][]domain.TaskComment
	nextID    int64
	createErr error
	listErr   error
}

func newMockCommentRepository() *mockCommentRepository {
	return &mockCommentRepository{comments: make(map[int64][]domain.TaskComment), nextID: 1}
}

func (m *mockCommentRepository) Create(_ context.Context, c *domain.TaskComment) (int64, error) {
	if m.createErr != nil {
		return 0, m.createErr
	}
	id := m.nextID
	m.nextID++
	stored := *c
	stored.ID = id
	stored.CreatedAt = time.Now()
	m.comments[c.TaskID] = append(m.comments[c.TaskID], stored)
	return id, nil
}

func (m *mockCommentRepository) ListByTask(_ context.Context, taskID int64) ([]domain.TaskComment, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.comments[taskID], nil
}

// --- mockAnalyticsRepository ---

type mockAnalyticsRepository struct {
	stats           []domain.TeamStats
	topCreators     []domain.TopCreator
	issues          []domain.IntegrityIssue
	lastReferenceAt time.Time
	lastTeamID      *int64
}

func (m *mockAnalyticsRepository) TeamStats(_ context.Context) ([]domain.TeamStats, error) {
	return m.stats, nil
}

func (m *mockAnalyticsRepository) TopCreators(_ context.Context, referenceDate time.Time, teamID *int64) ([]domain.TopCreator, error) {
	m.lastReferenceAt = referenceDate
	m.lastTeamID = teamID
	return m.topCreators, nil
}

func (m *mockAnalyticsRepository) IntegrityIssues(_ context.Context) ([]domain.IntegrityIssue, error) {
	return m.issues, nil
}

// --- mockEmailSender ---

type mockEmailSender struct {
	err   error
	calls int
}

func (m *mockEmailSender) SendInvite(_ context.Context, _, _ string) error {
	m.calls++
	return m.err
}

// --- mockTaskCache (no-op, always miss) ---

type mockTaskCache struct {
	store map[string]cachedEntry
}

type cachedEntry struct {
	tasks []domain.Task
	total int64
}

func newMockTaskCache() *mockTaskCache {
	return &mockTaskCache{store: make(map[string]cachedEntry)}
}

func (m *mockTaskCache) cacheKey(f repository.TaskFilter) string {
	assignee := "any"
	if f.AssigneeID != nil {
		assignee = keyOf(*f.AssigneeID)
	}
	return keyOf(f.TeamID) + "|" + f.Status + "|" + assignee + "|" + keyOf(int64(f.Page)) + "|" + keyOf(int64(f.PageSize))
}

func (m *mockTaskCache) GetList(_ context.Context, f repository.TaskFilter) ([]domain.Task, int64, bool) {
	entry, ok := m.store[m.cacheKey(f)]
	if !ok {
		return nil, 0, false
	}
	return entry.tasks, entry.total, true
}

func (m *mockTaskCache) SetList(_ context.Context, f repository.TaskFilter, tasks []domain.Task, total int64) {
	m.store[m.cacheKey(f)] = cachedEntry{tasks: tasks, total: total}
}

func (m *mockTaskCache) InvalidateTeam(_ context.Context, teamID int64) {
	prefix := keyOf(teamID) + "|"
	for k := range m.store {
		if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
			delete(m.store, k)
		}
	}
}
