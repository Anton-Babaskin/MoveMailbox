package jobs

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
	"github.com/Anton-Babaskin/MoveMailbox/internal/redact"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"

	PhaseQueued     = "queued"
	PhaseConnecting = "connecting"
	PhasePreparing  = "preparing"
	PhaseScanning   = "scanning"
	PhaseCopying    = "copying"
	PhaseVerifying  = "verifying"
	PhaseCompleted  = "completed"
	PhaseCancelled  = "cancelled"
	PhaseFailed     = "failed"
)

var (
	ErrJobNotFound            = errors.New("задание не найдено")
	ErrJobFinished            = errors.New("задание уже завершено")
	ErrManagerShuttingDown    = errors.New("менеджер заданий завершает работу")
	ErrJobLimitReached        = errors.New("достигнут лимит заданий")
	ErrOwnerJobLimitReached   = errors.New("достигнут лимит активных заданий для этой сессии")
	ErrOwnerRequired          = errors.New("не указан владелец задания")
	ErrEngineUnavailable      = errors.New("движок миграции недоступен")
	ErrPersistenceUnavailable = errors.New("хранилище истории недоступно")
	ErrStopUnconfirmed        = errors.New("worker не подтвердил остановку; повторите после восстановления связи")
)

const (
	defaultMaxJobs           = 256
	defaultCompletedTTL      = 24 * time.Hour
	defaultEventHistoryLimit = 256
	defaultSubscriberBuffer  = 32
	viewEventHistoryLimit    = 160
	defaultPersistInterval   = time.Second
	storeOperationTimeout    = 5 * time.Second
	maxEventMessageLength    = 4096
	maxCurrentFolderLength   = 1024
	maxEndpointDisplayLength = 2048
)

// Config controls concurrency and bounded job history. Zero values select
// conservative defaults. A negative CompletedTTL disables TTL eviction.
type Config struct {
	MaxConcurrent     int
	MaxJobs           int
	CompletedTTL      time.Duration
	EventHistoryLimit int
	SubscriberBuffer  int
	CleanupInterval   time.Duration
	PersistInterval   time.Duration
	MaxActivePerOwner int
}

type View struct {
	migrator.ProgressCounters
	ID            string           `json:"id"`
	Status        Status           `json:"status"`
	Engine        string           `json:"engine"`
	Source        string           `json:"source"`
	Destination   string           `json:"destination"`
	Phase         string           `json:"phase,omitempty"`
	CurrentFolder string           `json:"currentFolder,omitempty"`
	Progress      int              `json:"progress"`
	Transferred   int64            `json:"transferred"`
	Skipped       int64            `json:"skipped"`
	Bytes         int64            `json:"bytes"`
	Error         string           `json:"error,omitempty"`
	CreatedAt     time.Time        `json:"createdAt"`
	StartedAt     *time.Time       `json:"startedAt,omitempty"`
	FinishedAt    *time.Time       `json:"finishedAt,omitempty"`
	Sequence      uint64           `json:"sequence"`
	RecentEvents  []migrator.Event `json:"recentEvents,omitempty"`
}

// StreamEvent associates an event with a monotonically increasing per-job
// sequence. Clients can reconnect with SubscribeFrom and their Last-Event-ID.
// A gap is represented by Event.Type == "gap"; Sequence then identifies the
// last event which is no longer available for replay.
type StreamEvent struct {
	Sequence uint64         `json:"sequence"`
	Event    migrator.Event `json:"event"`
}

type record struct {
	view          View
	ownerID       string
	request       migrator.Request
	context       context.Context
	cancel        context.CancelFunc
	history       []StreamEvent
	subscribers   map[*subscriber]struct{}
	lastPersisted time.Time
}

type subscriber struct {
	jobID  string
	after  uint64
	stream chan StreamEvent
	legacy chan migrator.Event
	notify chan struct{}
	done   chan struct{}
	once   sync.Once
}

type Manager struct {
	mu sync.RWMutex

	engine migrator.Engine
	jobs   map[string]*record
	// reserved maps the ID of a job still being handed to the worker to its
	// owner. It counts against both quotas but is not visible to clients.
	reserved map[string]string
	queue    chan struct{}

	maxJobs           int
	completedTTL      time.Duration
	eventHistoryLimit int
	subscriberBuffer  int
	cleanupInterval   time.Duration
	persistInterval   time.Duration
	maxActivePerOwner int
	store             Store
	worker            MigrationWorker
	storeErr          error
	storeClosed       bool

	ctx          context.Context
	cancel       context.CancelFunc
	shuttingDown bool
	wg           sync.WaitGroup
	now          func() time.Time
}

func NewManager(engine migrator.Engine, maxConcurrent int) *Manager {
	return NewManagerWithConfig(engine, Config{MaxConcurrent: maxConcurrent})
}

func NewManagerWithConfig(engine migrator.Engine, config Config) *Manager {
	manager, err := NewManagerWithStore(engine, config, memoryStore{})
	if err != nil {
		panic(err)
	}
	return manager
}

// NewManagerWithStore restores credential-free local history before accepting
// work. Non-terminal jobs cannot resume because direct mode never persists a
// migration request.
func NewManagerWithStore(engine migrator.Engine, config Config, store Store) (*Manager, error) {
	return newManager(engine, nil, config, store)
}

// NewManagerWithWorker enables durable encrypted request envelopes and runs
// migrations outside the API process. The engine remains available to the API
// for connection tests and folder discovery.
func NewManagerWithWorker(engine migrator.Engine, worker MigrationWorker, config Config, store Store) (*Manager, error) {
	if worker == nil {
		return nil, errors.New("migration worker is required")
	}
	return newManager(engine, worker, config, store)
}

func newManager(engine migrator.Engine, worker MigrationWorker, config Config, store Store) (*Manager, error) {
	if config.MaxConcurrent < 1 {
		config.MaxConcurrent = 1
	}
	if config.MaxJobs < 1 {
		config.MaxJobs = defaultMaxJobs
	}
	if config.CompletedTTL == 0 {
		config.CompletedTTL = defaultCompletedTTL
	}
	if config.EventHistoryLimit < 1 {
		config.EventHistoryLimit = defaultEventHistoryLimit
	}
	if config.SubscriberBuffer < 1 {
		config.SubscriberBuffer = defaultSubscriberBuffer
	}
	if config.CleanupInterval <= 0 {
		config.CleanupInterval = cleanupInterval(config.CompletedTTL)
	}
	if config.PersistInterval <= 0 {
		config.PersistInterval = defaultPersistInterval
	}
	if store == nil {
		store = memoryStore{}
	}

	ctx, cancel := context.WithCancel(context.Background())
	manager := &Manager{
		engine:            engine,
		jobs:              make(map[string]*record),
		reserved:          make(map[string]string),
		queue:             make(chan struct{}, config.MaxConcurrent),
		maxJobs:           config.MaxJobs,
		completedTTL:      config.CompletedTTL,
		eventHistoryLimit: config.EventHistoryLimit,
		subscriberBuffer:  config.SubscriberBuffer,
		cleanupInterval:   config.CleanupInterval,
		persistInterval:   config.PersistInterval,
		maxActivePerOwner: config.MaxActivePerOwner,
		store:             store,
		worker:            worker,
		ctx:               ctx,
		cancel:            cancel,
		now:               time.Now,
	}
	loadContext, loadCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
	snapshots, err := store.Load(loadContext)
	loadCancel()
	if err != nil {
		cancel()
		if worker != nil {
			_ = worker.Close()
		}
		_ = store.Close()
		return nil, fmt.Errorf("%w: %v", ErrPersistenceUnavailable, err)
	}
	resumeIDs, err := manager.restore(snapshots)
	if err != nil {
		cancel()
		if worker != nil {
			_ = worker.Close()
		}
		_ = store.Close()
		return nil, err
	}
	manager.wg.Add(1)
	go manager.cleanupLoop()
	for _, id := range resumeIDs {
		manager.wg.Add(1)
		go manager.run(manager.jobs[id].context, id)
	}
	return manager, nil
}

func (m *Manager) Start(request migrator.Request) (View, error) {
	return m.start("", request)
}

// StartFor creates a job owned by an opaque authenticated session identifier.
// Ownership is persisted separately from credentials and never appears in the
// public job view.
func (m *Manager) StartFor(ownerID string, request migrator.Request) (View, error) {
	ownerID = strings.TrimSpace(ownerID)
	if ownerID == "" || len(ownerID) > 256 {
		return View{}, ErrOwnerRequired
	}
	return m.start(ownerID, request)
}

func (m *Manager) start(ownerID string, request migrator.Request) (View, error) {
	if err := request.Validate(); err != nil {
		return View{}, err
	}
	m.mu.RLock()
	shuttingDown := m.shuttingDown
	m.mu.RUnlock()
	if shuttingDown {
		return View{}, ErrManagerShuttingDown
	}
	if m.engine == nil || !m.engine.Available() {
		return View{}, ErrEngineUnavailable
	}

	m.mu.Lock()
	if m.shuttingDown {
		m.mu.Unlock()
		return View{}, ErrManagerShuttingDown
	}
	m.evictLocked(m.now(), true)
	if len(m.jobs)+len(m.reserved) >= m.maxJobs {
		if m.storeErr != nil {
			storeErr := m.storeErr
			m.mu.Unlock()
			return View{}, fmt.Errorf("%w: %v", ErrPersistenceUnavailable, storeErr)
		}
		m.mu.Unlock()
		return View{}, ErrJobLimitReached
	}
	if m.maxActivePerOwner > 0 {
		active := 0
		for _, existing := range m.jobs {
			if existing.ownerID == ownerID && !terminal(existing.view.Status) {
				active++
			}
		}
		for _, reservedOwner := range m.reserved {
			if reservedOwner == ownerID {
				active++
			}
		}
		if active >= m.maxActivePerOwner {
			m.mu.Unlock()
			return View{}, ErrOwnerJobLimitReached
		}
	}

	now := m.now()
	jobID := m.uniqueIDLocked()
	// Shutdown waits for this admission, then for the run goroutine it becomes.
	m.wg.Add(1)
	if m.worker != nil {
		m.reserved[jobID] = ownerID
		m.mu.Unlock()
		err := m.prepare(jobID, request)
		clearRequest(&request)
		m.mu.Lock()
		delete(m.reserved, jobID)
		if m.shuttingDown {
			err = ErrManagerShuttingDown
		}
		if err != nil {
			m.mu.Unlock()
			m.abandonAdmission(jobID)
			return View{}, err
		}
	}
	ctx, cancel := context.WithCancel(m.ctx)
	view := View{
		ID:          jobID,
		Status:      StatusQueued,
		Engine:      m.engine.Name(),
		Source:      request.Source.Username + " @ " + request.Source.Host,
		Destination: request.Destination.Username + " @ " + request.Destination.Host,
		Phase:       PhaseQueued,
		CreatedAt:   now,
	}
	record := &record{
		view:        view,
		ownerID:     ownerID,
		request:     request,
		context:     ctx,
		cancel:      cancel,
		subscribers: make(map[*subscriber]struct{}),
	}
	m.jobs[view.ID] = record
	// The owner and snapshot must be durable before run activates the job.
	if err := m.persistLocked(record, true); err != nil {
		delete(m.jobs, view.ID)
		m.mu.Unlock()
		cancel()
		m.abandonAdmission(view.ID)
		return View{}, err
	}
	m.mu.Unlock()

	go m.run(ctx, view.ID)
	return view, nil
}

// prepare hands the credentials to the worker. It must be called without m.mu:
// the worker can be remote and slow, and every other request needs that lock.
func (m *Manager) prepare(jobID string, request migrator.Request) error {
	ctx, cancel := context.WithTimeout(m.ctx, storeOperationTimeout)
	defer cancel()
	if err := m.worker.Prepare(ctx, jobID, request); err != nil {
		return fmt.Errorf("%w: %v", ErrPersistenceUnavailable, err)
	}
	return nil
}

// abandonAdmission ends an admission that did not become a job. A failed Prepare
// may still have reached the worker, so staged credentials are always removed.
// If the worker cannot be reached, they stay inactive and expire there.
func (m *Manager) abandonAdmission(jobID string) {
	defer m.wg.Done()
	if m.worker == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeOperationTimeout)
	defer cancel()
	_ = m.worker.Delete(ctx, jobID)
}

func (m *Manager) Get(id string) (View, bool) {
	return m.get("", id, false)
}

func (m *Manager) GetFor(ownerID, id string) (View, bool) {
	return m.get(strings.TrimSpace(ownerID), id, true)
}

func (m *Manager) get(ownerID, id string, enforceOwner bool) (View, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evictLocked(m.now(), false)
	record, ok := m.jobs[id]
	if !ok || (enforceOwner && (ownerID == "" || record.ownerID != ownerID)) {
		return View{}, false
	}
	return cloneView(record.view), true
}

func (m *Manager) List() []View {
	return m.list("", false)
}

func (m *Manager) ListFor(ownerID string) []View {
	return m.list(strings.TrimSpace(ownerID), true)
}

func (m *Manager) list(ownerID string, enforceOwner bool) []View {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evictLocked(m.now(), false)
	views := make([]View, 0, len(m.jobs))
	for _, record := range m.jobs {
		if enforceOwner && (ownerID == "" || record.ownerID != ownerID) {
			continue
		}
		views = append(views, cloneView(record.view))
	}
	sort.Slice(views, func(i, j int) bool { return views[i].CreatedAt.After(views[j].CreatedAt) })
	return views
}

// StorageStatus reports whether credential-free history persistence is healthy.
func (m *Manager) StorageStatus() (kind string, healthy bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.store.Kind(), m.storeErr == nil
}

// Ready reports persistent-state and lifecycle readiness, not queue capacity.
// Callers must also check the configured engine/remote worker. This is a point-
// in-time diagnostic, not a reservation for a subsequent Start call.
func (m *Manager) Ready() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return !m.shuttingDown && !m.storeClosed && m.storeErr == nil
}

// ExecutionMode distinguishes the local in-process engine from the encrypted
// isolated-worker path used by public deployments.
func (m *Manager) ExecutionMode() string {
	if reporter, ok := m.worker.(interface{ ExecutionMode() string }); ok {
		return reporter.ExecutionMode()
	}
	if m.worker != nil {
		return "isolated-worker"
	}
	return "in-process"
}

func (m *Manager) Cancel(id string) error {
	return m.cancelJob("", id, false)
}

func (m *Manager) CancelFor(ownerID, id string) error {
	return m.cancelJob(strings.TrimSpace(ownerID), id, true)
}

func (m *Manager) cancelJob(ownerID, id string, enforceOwner bool) error {
	m.mu.Lock()
	record, ok := m.jobs[id]
	if !ok || (enforceOwner && (ownerID == "" || record.ownerID != ownerID)) {
		m.mu.Unlock()
		return ErrJobNotFound
	}
	if terminal(record.view.Status) {
		m.mu.Unlock()
		return ErrJobFinished
	}
	if m.workerSurvivesShutdown() {
		// Do not report a successful stop until the independent worker has
		// durably accepted it. On network failure leave the job observable.
		m.mu.Unlock()
		cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
		err := m.worker.Delete(cleanupContext, id)
		cleanupCancel()
		if err != nil {
			return fmt.Errorf("%w: %v", ErrStopUnconfirmed, err)
		}
		m.mu.Lock()
		record, ok = m.jobs[id]
		if !ok || terminal(record.view.Status) {
			m.mu.Unlock()
			return nil
		}
	}
	cancel := record.cancel
	m.finishLocked(record, StatusCancelled, migrator.Result{}, "Миграция отменена")
	m.mu.Unlock()
	cancel()
	if m.worker != nil {
		cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
		_ = m.worker.Delete(cleanupContext, id)
		cleanupCancel()
	}
	return nil
}

// Subscribe is retained for compatibility. New SSE endpoints should use
// SubscribeFrom so they can expose sequence IDs and resume with Last-Event-ID.
// If a slow subscriber falls behind the bounded history, it receives an
// explicit event with Type "gap" instead of losing events silently.
func (m *Manager) Subscribe(id string) (<-chan migrator.Event, func(), bool) {
	subscriber, ok := m.addSubscriber(id, 0, false)
	if !ok {
		channel := make(chan migrator.Event)
		close(channel)
		return channel, func() {}, false
	}
	go m.deliver(subscriber)
	return subscriber.legacy, func() { m.removeSubscriber(subscriber) }, true
}

// SubscribeFrom replays retained events whose sequence is greater than
// afterSequence, then continues streaming live events. Event sequences are
// monotonically increasing within a job.
func (m *Manager) SubscribeFrom(id string, afterSequence uint64) (<-chan StreamEvent, func(), bool) {
	return m.subscribeFrom("", id, afterSequence, false)
}

func (m *Manager) SubscribeFromFor(ownerID, id string, afterSequence uint64) (<-chan StreamEvent, func(), bool) {
	return m.subscribeFrom(strings.TrimSpace(ownerID), id, afterSequence, true)
}

func (m *Manager) subscribeFrom(ownerID, id string, afterSequence uint64, enforceOwner bool) (<-chan StreamEvent, func(), bool) {
	subscriber, ok := m.addSubscriberFor(ownerID, id, afterSequence, true, enforceOwner)
	if !ok {
		channel := make(chan StreamEvent)
		close(channel)
		return channel, func() {}, false
	}
	go m.deliver(subscriber)
	return subscriber.stream, func() { m.removeSubscriber(subscriber) }, true
}

// Shutdown rejects new work and waits for manager-owned goroutines. Local work
// is cancelled and deleted; durable remote jobs are detached so a restarted
// API can reconnect to them. It is safe to call more than once.
func (m *Manager) Shutdown(ctx context.Context) error {
	cleanupIDs := make([]string, 0)
	preserveRemoteJobs := m.workerSurvivesShutdown()
	m.mu.Lock()
	if !m.shuttingDown {
		m.shuttingDown = true
		for id, record := range m.jobs {
			if !terminal(record.view.Status) {
				record.cancel()
				if preserveRemoteJobs {
					clearRequest(&record.request)
					_ = m.persistLocked(record, true)
				} else {
					cleanupIDs = append(cleanupIDs, id)
					m.finishLocked(record, StatusCancelled, migrator.Result{}, "Миграция отменена: приложение завершает работу")
				}
			} else {
				clearRequest(&record.request)
			}
		}
		m.cancel()
	}
	m.mu.Unlock()
	if m.worker != nil {
		for _, id := range cleanupIDs {
			cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
			_ = m.worker.Delete(cleanupContext, id)
			cleanupCancel()
		}
	}

	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		m.mu.Lock()
		if m.storeClosed {
			m.mu.Unlock()
			return nil
		}
		m.storeClosed = true
		store := m.store
		m.mu.Unlock()
		var closeErrors []error
		if err := store.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("%w: %v", ErrPersistenceUnavailable, err))
		}
		if m.worker != nil {
			if err := m.worker.Close(); err != nil {
				closeErrors = append(closeErrors, fmt.Errorf("close migration worker: %w", err))
			}
		}
		return errors.Join(closeErrors...)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *Manager) run(ctx context.Context, id string) {
	defer m.wg.Done()

	select {
	case m.queue <- struct{}{}:
		defer func() { <-m.queue }()
	case <-ctx.Done():
		if m.shuttingDownWithDurableWorker() {
			return
		}
		m.finish(id, StatusCancelled, migrator.Result{}, "Миграция отменена")
		return
	}

	now := m.now()
	m.mu.Lock()
	record, ok := m.jobs[id]
	if !ok || terminal(record.view.Status) || ctx.Err() != nil {
		m.mu.Unlock()
		return
	}
	record.view.Status = StatusRunning
	record.view.Phase = PhasePreparing
	record.view.StartedAt = &now
	request := record.request
	clearRequest(&record.request)
	_ = m.persistLocked(record, true)
	m.mu.Unlock()
	defer clearRequest(&request)

	m.publish(id, migrator.Event{Type: "status", Phase: PhasePreparing, Message: "Миграция запущена", Timestamp: now})
	var result migrator.Result
	var err error
	if m.worker != nil {
		defer func() {
			if m.shuttingDownWithDurableWorker() {
				return
			}
			if m.workerSurvivesShutdown() {
				m.mu.Lock()
				record, exists := m.jobs[id]
				durable := exists && terminal(record.view.Status) && m.persistLocked(record, true) == nil
				m.mu.Unlock()
				if !durable {
					return
				}
			}
			cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
			_ = m.worker.Delete(cleanupContext, id)
			cleanupCancel()
		}()
		result, err = m.worker.Run(ctx, id, func(event migrator.Event) {
			m.publish(id, event)
		})
	} else {
		result, err = m.engine.Migrate(ctx, request, func(event migrator.Event) {
			event.Message = request.Redact(event.Message)
			event.CurrentFolder = request.Redact(event.CurrentFolder)
			m.publish(id, event)
		})
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			if m.shuttingDownWithDurableWorker() {
				return
			}
			m.finish(id, StatusCancelled, result, "Миграция отменена")
			return
		}
		m.finish(id, StatusFailed, result, request.Redact(err.Error()))
		return
	}
	m.finish(id, StatusCompleted, result, "")
}

func (m *Manager) workerSurvivesShutdown() bool {
	survivor, ok := m.worker.(ShutdownSurvivor)
	return ok && survivor.SurvivesManagerShutdown()
}

func (m *Manager) shuttingDownWithDurableWorker() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.shuttingDown && m.workerSurvivesShutdown()
}

func (m *Manager) publish(id string, event migrator.Event) {
	event = cloneEvent(event)
	if event.Timestamp.IsZero() {
		event.Timestamp = m.now()
	}
	event.Message = truncateUTF8(event.Message, maxEventMessageLength)
	event.CurrentFolder = truncateUTF8(event.CurrentFolder, maxCurrentFolderLength)
	m.mu.Lock()
	defer m.mu.Unlock()
	record, ok := m.jobs[id]
	if !ok || terminal(record.view.Status) {
		return
	}
	event.Phase = normalizePhase(event.Phase, record.view.Status)
	if event.Phase != "" {
		record.view.Phase = event.Phase
	}
	if event.CurrentFolder != "" {
		record.view.CurrentFolder = event.CurrentFolder
	}
	if event.Progress > 0 {
		record.view.Progress = clampProgress(event.Progress)
	}
	if event.Transferred > 0 {
		record.view.Transferred = event.Transferred
	}
	if event.Skipped > 0 {
		record.view.Skipped = event.Skipped
	}
	if event.Bytes > 0 {
		record.view.Bytes = event.Bytes
	}
	if event.CountersUpdated {
		record.view.ProgressCounters = event.ProgressCounters.Clone()
	}
	m.appendEventLocked(record, event)
}

func (m *Manager) finish(id string, status Status, result migrator.Result, errorMessage string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	record, ok := m.jobs[id]
	if !ok || terminal(record.view.Status) {
		return
	}
	m.finishLocked(record, status, result, errorMessage)
}

func (m *Manager) finishLocked(record *record, status Status, result migrator.Result, errorMessage string) {
	if status != StatusCompleted {
		// An interrupted run may end without a result, or with an older one. Keep
		// the observed partial copy instead of reporting that nothing was copied.
		result.Transferred = max(result.Transferred, record.view.Transferred)
		result.Skipped = max(result.Skipped, record.view.Skipped)
		result.Bytes = max(result.Bytes, record.view.Bytes)
	}
	now := m.now()
	record.view.Status = status
	clearRequest(&record.request)
	record.view.FinishedAt = &now
	record.view.Transferred = result.Transferred
	record.view.Skipped = result.Skipped
	record.view.Bytes = result.Bytes
	record.view.Error = errorMessage
	record.view.Error = truncateUTF8(record.view.Error, maxEventMessageLength)
	// No time prediction remains live after failure, cancellation or success.
	// Retain the last observed remaining count; never infer that success copied
	// every source message (dry runs and folder-only runs can also succeed).
	record.view.ETASeconds = nil
	switch status {
	case StatusCompleted:
		record.view.Progress = 100
		record.view.Phase = PhaseCompleted
	case StatusCancelled:
		record.view.Phase = PhaseCancelled
	case StatusFailed:
		record.view.Phase = PhaseFailed
	}
	event := migrator.Event{
		ProgressCounters: record.view.ProgressCounters.Clone(),
		CountersUpdated:  true,
		Type:             "finished",
		Phase:            record.view.Phase,
		Progress:         record.view.Progress,
		Transferred:      result.Transferred,
		Skipped:          result.Skipped,
		Bytes:            result.Bytes,
		Message:          record.view.Error,
		Timestamp:        now,
	}
	m.appendEventLocked(record, event)
	_ = m.persistLocked(record, true)
}

func (m *Manager) appendEventLocked(record *record, event migrator.Event) {
	m.appendEventStateLocked(record, event)
	_ = m.persistLocked(record, false)
	for subscriber := range record.subscribers {
		select {
		case subscriber.notify <- struct{}{}:
		default:
		}
	}
}

func (m *Manager) appendEventStateLocked(record *record, event migrator.Event) {
	record.view.Sequence++
	envelope := StreamEvent{Sequence: record.view.Sequence, Event: event}
	record.history = append(record.history, envelope)
	if len(record.history) > m.eventHistoryLimit {
		record.history = append([]StreamEvent(nil), record.history[len(record.history)-m.eventHistoryLimit:]...)
	}
	record.view.RecentEvents = append(record.view.RecentEvents, event)
	if len(record.view.RecentEvents) > viewEventHistoryLimit {
		record.view.RecentEvents = append([]migrator.Event(nil), record.view.RecentEvents[len(record.view.RecentEvents)-viewEventHistoryLimit:]...)
	}
}

func (m *Manager) addSubscriber(id string, after uint64, stream bool) (*subscriber, bool) {
	return m.addSubscriberFor("", id, after, stream, false)
}

func (m *Manager) addSubscriberFor(ownerID, id string, after uint64, stream, enforceOwner bool) (*subscriber, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.shuttingDown {
		return nil, false
	}
	record, ok := m.jobs[id]
	if !ok || (enforceOwner && (ownerID == "" || record.ownerID != ownerID)) {
		return nil, false
	}
	subscriber := &subscriber{
		jobID:  id,
		after:  after,
		notify: make(chan struct{}, 1),
		done:   make(chan struct{}),
	}
	if stream {
		subscriber.stream = make(chan StreamEvent, m.subscriberBuffer)
	} else {
		subscriber.legacy = make(chan migrator.Event, m.subscriberBuffer)
	}
	record.subscribers[subscriber] = struct{}{}
	m.wg.Add(1)
	return subscriber, true
}

func (m *Manager) deliver(subscriber *subscriber) {
	defer m.wg.Done()
	defer func() {
		m.detachSubscriber(subscriber)
		if subscriber.stream != nil {
			close(subscriber.stream)
		}
		// Keep legacy channels open after the producer exits. The original
		// API never closed them and older consumers may omit receive-ok checks.
	}()

	cursor := subscriber.after
	for {
		events, finished, exists := m.eventsAfter(subscriber.jobID, cursor)
		if !exists {
			return
		}
		for _, event := range events {
			if !m.sendToSubscriber(subscriber, event) {
				return
			}
			cursor = event.Sequence
		}
		if finished {
			if subscriber.stream != nil {
				return
			}
			// The legacy API historically kept SSE connections open until the
			// caller unsubscribed. Preserve that behavior because older callers
			// may not check the channel's receive-ok value.
			select {
			case <-subscriber.done:
				return
			case <-m.ctx.Done():
				return
			}
		}
		select {
		case <-subscriber.notify:
		case <-subscriber.done:
			return
		case <-m.ctx.Done():
			return
		}
	}
}

func (m *Manager) eventsAfter(id string, after uint64) ([]StreamEvent, bool, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	record, ok := m.jobs[id]
	if !ok {
		return nil, true, false
	}
	finished := terminal(record.view.Status)
	if len(record.history) == 0 {
		return nil, finished, true
	}
	oldest := record.history[0].Sequence
	events := make([]StreamEvent, 0, len(record.history)+1)
	if after > record.view.Sequence {
		events = append(events, StreamEvent{
			Sequence: record.view.Sequence,
			Event: migrator.Event{
				Type:      "gap",
				Message:   "Указанная позиция потока недоступна; обновите состояние из snapshot",
				Timestamp: m.now(),
			},
		})
		after = record.view.Sequence
	}
	if after+1 < oldest {
		gapEnd := oldest - 1
		events = append(events, StreamEvent{
			Sequence: gapEnd,
			Event: migrator.Event{
				Type:      "gap",
				Message:   fmt.Sprintf("События %d–%d больше недоступны; обновите состояние из snapshot", after+1, gapEnd),
				Timestamp: m.now(),
			},
		})
		after = gapEnd
	}
	for _, event := range record.history {
		if event.Sequence > after {
			event.Event = cloneEvent(event.Event)
			events = append(events, event)
		}
	}
	return events, finished, true
}

func (m *Manager) sendToSubscriber(subscriber *subscriber, event StreamEvent) bool {
	if subscriber.stream != nil {
		select {
		case subscriber.stream <- event:
			return true
		case <-subscriber.done:
			return false
		case <-m.ctx.Done():
			return false
		}
	}
	select {
	case subscriber.legacy <- event.Event:
		return true
	case <-subscriber.done:
		return false
	case <-m.ctx.Done():
		return false
	}
}

func (m *Manager) removeSubscriber(subscriber *subscriber) {
	subscriber.once.Do(func() { close(subscriber.done) })
	m.detachSubscriber(subscriber)
}

func (m *Manager) detachSubscriber(subscriber *subscriber) {
	m.mu.Lock()
	if record, ok := m.jobs[subscriber.jobID]; ok {
		delete(record.subscribers, subscriber)
	}
	m.mu.Unlock()
}

func (m *Manager) restore(snapshots []Snapshot) ([]string, error) {
	now := m.now()
	resumeIDs := make([]string, 0)
	for _, snapshot := range snapshots {
		view := cloneView(snapshot.View)
		ownerID := strings.TrimSpace(snapshot.OwnerID)
		if len(ownerID) > 256 {
			return nil, fmt.Errorf("%w: задание %q имеет неверного владельца", ErrPersistenceUnavailable, view.ID)
		}
		if strings.TrimSpace(view.ID) == "" || view.CreatedAt.IsZero() || !knownStatus(view.Status) {
			return nil, fmt.Errorf("%w: повреждена запись задания %q", ErrPersistenceUnavailable, view.ID)
		}
		if terminal(view.Status) && view.FinishedAt == nil {
			return nil, fmt.Errorf("%w: завершённое задание %q не имеет времени завершения", ErrPersistenceUnavailable, view.ID)
		}
		if view.FinishedAt != nil && view.FinishedAt.Before(view.CreatedAt) {
			return nil, fmt.Errorf("%w: задание %q имеет неверные временные метки", ErrPersistenceUnavailable, view.ID)
		}
		if _, duplicate := m.jobs[view.ID]; duplicate {
			return nil, fmt.Errorf("%w: повторяется идентификатор задания %q", ErrPersistenceUnavailable, view.ID)
		}
		history := append([]StreamEvent(nil), snapshot.History...)
		if len(history) > m.eventHistoryLimit {
			history = append([]StreamEvent(nil), history[len(history)-m.eventHistoryLimit:]...)
		}
		if len(view.RecentEvents) > viewEventHistoryLimit {
			view.RecentEvents = append([]migrator.Event(nil), view.RecentEvents[len(view.RecentEvents)-viewEventHistoryLimit:]...)
		}
		view.Source = truncateUTF8(view.Source, maxEndpointDisplayLength)
		view.Destination = truncateUTF8(view.Destination, maxEndpointDisplayLength)
		view.CurrentFolder = truncateUTF8(view.CurrentFolder, maxCurrentFolderLength)
		view.Error = truncateUTF8(view.Error, maxEventMessageLength)
		for index := range view.RecentEvents {
			view.RecentEvents[index] = sanitizeStoredEvent(view.RecentEvents[index])
		}
		previousSequence := uint64(0)
		for index := range history {
			if history[index].Sequence == 0 || history[index].Sequence <= previousSequence {
				return nil, fmt.Errorf("%w: задание %q имеет неверную последовательность событий", ErrPersistenceUnavailable, view.ID)
			}
			previousSequence = history[index].Sequence
			history[index].Event = sanitizeStoredEvent(history[index].Event)
		}
		if len(history) > 0 && history[len(history)-1].Sequence > view.Sequence {
			view.Sequence = history[len(history)-1].Sequence
		}
		jobContext, jobCancel := context.WithCancel(m.ctx)
		record := &record{
			view:          view,
			ownerID:       ownerID,
			history:       history,
			context:       jobContext,
			cancel:        jobCancel,
			subscribers:   make(map[*subscriber]struct{}),
			lastPersisted: now,
		}
		m.jobs[view.ID] = record
		if !terminal(view.Status) {
			if m.worker != nil {
				recoveryContext, recoveryCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
				recoverable, recoveryErr := m.worker.Recoverable(recoveryContext, view.ID)
				recoveryCancel()
				if recoveryErr != nil {
					return nil, fmt.Errorf("%w: cannot inspect credential envelope for job %q: %v", ErrPersistenceUnavailable, view.ID, recoveryErr)
				}
				if recoverable {
					record.view.Status = StatusQueued
					record.view.Phase = PhaseQueued
					record.view.StartedAt = nil
					record.view.Error = ""
					record.view.FinishedAt = nil
					resumeIDs = append(resumeIDs, view.ID)
					if err := m.persistLocked(record, true); err != nil {
						return nil, err
					}
					continue
				}
			}
			record.view.Status = StatusFailed
			record.view.Phase = PhaseFailed
			record.view.Error = "Миграция прервана перезапуском приложения; защищённые данные задания недоступны"
			record.view.FinishedAt = &now
			m.appendEventStateLocked(record, migrator.Event{
				Type:      "finished",
				Phase:     PhaseFailed,
				Progress:  record.view.Progress,
				Message:   record.view.Error,
				Timestamp: now,
			})
			if err := m.persistLocked(record, true); err != nil {
				return nil, err
			}
		}
	}
	m.evictLocked(now, false)
	if m.storeErr != nil {
		return nil, fmt.Errorf("%w: %v", ErrPersistenceUnavailable, m.storeErr)
	}
	for len(m.jobs) > m.maxJobs {
		before := len(m.jobs)
		m.evictLocked(now, true)
		if len(m.jobs) == before {
			return nil, fmt.Errorf("%w: невозможно применить лимит сохранённой истории", ErrPersistenceUnavailable)
		}
	}
	return resumeIDs, nil
}

func (m *Manager) persistLocked(record *record, force bool) error {
	now := m.now()
	if !force && !record.lastPersisted.IsZero() && now.Sub(record.lastPersisted) < m.persistInterval {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), storeOperationTimeout)
	err := m.store.Save(ctx, cloneSnapshot(record.ownerID, record.view, record.history))
	cancel()
	if err != nil {
		m.storeErr = err
		return fmt.Errorf("%w: %v", ErrPersistenceUnavailable, err)
	}
	record.lastPersisted = now
	m.storeErr = nil
	return nil
}

func (m *Manager) deleteStoredLocked(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), storeOperationTimeout)
	err := m.store.Delete(ctx, id)
	cancel()
	if err != nil {
		m.storeErr = err
		return err
	}
	m.storeErr = nil
	return nil
}

func (m *Manager) cleanupLoop() {
	defer m.wg.Done()
	ticker := time.NewTicker(m.cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if m.worker != nil {
				cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
				_, _ = m.worker.CleanupExpired(cleanupContext)
				cleanupCancel()
			}
			m.mu.Lock()
			m.evictLocked(m.now(), false)
			m.mu.Unlock()
		case <-m.ctx.Done():
			return
		}
	}
}

func (m *Manager) evictLocked(now time.Time, makeRoom bool) {
	type candidate struct {
		id       string
		finished time.Time
		expired  bool
	}
	candidates := make([]candidate, 0)
	for id, record := range m.jobs {
		if !terminal(record.view.Status) || record.view.FinishedAt == nil {
			continue
		}
		expired := m.completedTTL > 0 && !record.view.FinishedAt.Add(m.completedTTL).After(now)
		candidates = append(candidates, candidate{id: id, finished: *record.view.FinishedAt, expired: expired})
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].finished.Before(candidates[j].finished) })
	for _, candidate := range candidates {
		if candidate.expired || (makeRoom && len(m.jobs)+len(m.reserved) >= m.maxJobs) {
			m.removeRecordLocked(candidate.id)
		}
	}
}

func (m *Manager) removeRecordLocked(id string) bool {
	record, ok := m.jobs[id]
	if !ok {
		return false
	}
	if err := m.deleteStoredLocked(id); err != nil {
		return false
	}
	clearRequest(&record.request)
	if m.worker != nil {
		cleanupContext, cleanupCancel := context.WithTimeout(context.Background(), storeOperationTimeout)
		_ = m.worker.Delete(cleanupContext, id)
		cleanupCancel()
	}
	record.cancel()
	for subscriber := range record.subscribers {
		subscriber.once.Do(func() { close(subscriber.done) })
	}
	delete(m.jobs, id)
	return true
}

func knownStatus(status Status) bool {
	switch status {
	case StatusQueued, StatusRunning, StatusCompleted, StatusFailed, StatusCancelled:
		return true
	default:
		return false
	}
}

func truncateUTF8(value string, limit int) string {
	if limit < 1 || len(value) <= limit {
		return value
	}
	return redact.Truncate(value, limit) + "…"
}

func sanitizeStoredEvent(event migrator.Event) migrator.Event {
	event = cloneEvent(event)
	event.Message = truncateUTF8(event.Message, maxEventMessageLength)
	event.CurrentFolder = truncateUTF8(event.CurrentFolder, maxCurrentFolderLength)
	event.Progress = clampProgress(event.Progress)
	return event
}

func (m *Manager) uniqueIDLocked() string {
	for {
		id := newID()
		_, exists := m.jobs[id]
		_, reserved := m.reserved[id]
		if !exists && !reserved {
			return id
		}
	}
}

func cloneView(view View) View {
	view.ProgressCounters = view.ProgressCounters.Clone()
	view.RecentEvents = append([]migrator.Event(nil), view.RecentEvents...)
	for index := range view.RecentEvents {
		view.RecentEvents[index] = cloneEvent(view.RecentEvents[index])
	}
	return view
}

func clearRequest(request *migrator.Request) {
	request.Source.Password = ""
	request.Destination.Password = ""
}

func terminal(status Status) bool {
	return status == StatusCompleted || status == StatusFailed || status == StatusCancelled
}

func normalizePhase(phase string, status Status) string {
	switch phase {
	case PhaseQueued, PhaseConnecting, PhasePreparing, PhaseScanning, PhaseCopying, PhaseVerifying, PhaseCompleted, PhaseCancelled, PhaseFailed:
		return phase
	case "Подключение":
		return PhaseConnecting
	case "Подготовка":
		return PhasePreparing
	case "Сканирование":
		return PhaseScanning
	case "Копирование", "Копирование папок":
		return PhaseCopying
	case "Проверка":
		return PhaseVerifying
	case "":
		return ""
	default:
		if status == StatusRunning {
			return PhasePreparing
		}
		return phase
	}
}

func clampProgress(progress int) int {
	if progress < 0 {
		return 0
	}
	if progress > 100 {
		return 100
	}
	return progress
}

func cleanupInterval(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return time.Hour
	}
	interval := ttl / 2
	if interval > time.Minute {
		return time.Minute
	}
	if interval < time.Millisecond {
		return time.Millisecond
	}
	return interval
}

func newID() string {
	data := make([]byte, 8)
	if _, err := rand.Read(data); err != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(data)
}
