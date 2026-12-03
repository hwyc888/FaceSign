package licensing

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"

	checkpass "github.com/hwyc888/FaceSign/internal/checkpasssdk/client"
	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

const productNamespace = "facesign"

type sessionClient interface {
	Allowed() bool
	Status() (protocol.SessionResult, time.Duration)
	Activate(context.Context, string) (protocol.SessionResult, error)
	Heartbeat(context.Context) (protocol.SessionResult, error)
	Release(context.Context) error
	CloseIdleConnections()
}

type clientFactory func(string, crypto.Signer) (sessionClient, error)

type Status struct {
	Mode                  string `json:"mode"`
	Allowed               bool   `json:"allowed"`
	Remembered            bool   `json:"remembered"`
	LicenseMode           string `json:"license_mode,omitempty"`
	ExpiresAt             int64  `json:"expires_at,omitempty"`
	RemainingSeconds      int64  `json:"remaining_seconds"`
	LeaseRemainingSeconds int64  `json:"lease_remaining_seconds"`
	HeartbeatAfterSeconds int64  `json:"heartbeat_after_seconds,omitempty"`
	Message               string `json:"message,omitempty"`
}

type Manager struct {
	opMu sync.Mutex
	mu   sync.RWMutex

	keyPath   string
	deviceHash string
	deviceKey ed25519.PrivateKey
	factory   clientFactory

	client     sessionClient
	cardKey    string
	remembered bool
	lastError  string
	wasAllowed bool

	ctx    context.Context
	cancel context.CancelFunc
	started bool
	wake    chan struct{}
	locked  chan struct{}
}

func Open(dataPath string) (*Manager, error) {
	if strings.TrimSpace(dataPath) == "" {
		return nil, errors.New("未配置 FaceSign 数据库路径，无法建立授权设备身份")
	}
	licenseDir := filepath.Join(filepath.Dir(dataPath), "check-pass")
	if err := ensurePrivateDirectory(licenseDir); err != nil {
		return nil, fmt.Errorf("创建授权数据目录失败：%w", err)
	}
	deviceHash, err := checkpass.SystemDeviceHash(productNamespace)
	if err != nil {
		return nil, fmt.Errorf("读取授权设备指纹失败：%w", err)
	}
	deviceKey, err := checkpass.LoadOrCreateIdentity(filepath.Join(licenseDir, "device.identity"))
	if err != nil {
		return nil, fmt.Errorf("读取或创建授权设备身份失败：%w", err)
	}
	keyPath := filepath.Join(licenseDir, "license.key")
	cardKey, remembered, loadErr := loadCardKey(keyPath)
	manager := newManager(keyPath, deviceHash, deviceKey, cardKey, remembered,
		func(hash string, key crypto.Signer) (sessionClient, error) {
			return checkpass.NewHosted(hash, key)
		})
	if loadErr != nil {
		manager.lastError = "本地认证码无法读取，请重新输入认证码并保存：" + loadErr.Error()
	}
	return manager, nil
}

func newManager(keyPath, deviceHash string, deviceKey ed25519.PrivateKey, cardKey string, remembered bool, factory clientFactory) *Manager {
	return &Manager{
		keyPath: keyPath, deviceHash: deviceHash, deviceKey: deviceKey, factory: factory,
		cardKey: cardKey, remembered: remembered,
		wake: make(chan struct{}, 1), locked: make(chan struct{}, 1),
	}
}

func (manager *Manager) Start(parent context.Context) error {
	if parent == nil {
		parent = context.Background()
	}
	manager.mu.Lock()
	if manager.started {
		manager.mu.Unlock()
		return nil
	}
	manager.ctx, manager.cancel = context.WithCancel(parent)
	manager.started = true
	key, remembered := manager.cardKey, manager.remembered
	ctx := manager.ctx
	manager.mu.Unlock()

	if key != "" {
		activationCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := manager.Activate(activationCtx, key, remembered)
		cancel()
		if err != nil {
			manager.setError(err)
		}
	}
	manager.noteAllowed(manager.allowedNow())
	go manager.run(ctx)
	return nil
}

func (manager *Manager) Allowed() bool {
	allowed := manager.allowedNow()
	manager.noteAllowed(allowed)
	return allowed
}

func (manager *Manager) allowedNow() bool {
	manager.mu.RLock()
	current := manager.client
	manager.mu.RUnlock()
	return current != nil && current.Allowed()
}

func (manager *Manager) Status() Status {
	manager.mu.RLock()
	current, remembered, lastError := manager.client, manager.remembered, manager.lastError
	manager.mu.RUnlock()
	status := Status{Mode: "online", Remembered: remembered, Message: lastError}
	if current != nil {
		result, leaseRemaining := current.Status()
		status.Allowed = current.Allowed()
		status.LicenseMode = result.Mode
		status.ExpiresAt = result.ExpiresAt
		status.RemainingSeconds = result.RemainingSeconds
		status.LeaseRemainingSeconds = int64(leaseRemaining / time.Second)
		status.HeartbeatAfterSeconds = result.HeartbeatAfter
	}
	manager.noteAllowed(status.Allowed)
	if !status.Allowed && status.Message == "" {
		status.Message = "尚未激活，或本地授权租约已过期；请联网重新验证认证码"
	}
	return status
}

func (manager *Manager) Activate(ctx context.Context, key string, remember bool) error {
	key = strings.TrimSpace(key)
	if err := validateCardKey(key); err != nil {
		return err
	}
	manager.opMu.Lock()
	defer manager.opMu.Unlock()

	manager.mu.RLock()
	current, currentKey := manager.client, manager.cardKey
	manager.mu.RUnlock()
	if current != nil && current.Allowed() && currentKey == key {
		if _, err := current.Heartbeat(ctx); err == nil && current.Allowed() {
			_ = manager.finishActivation(key, remember)
			return nil
		} else if current.Allowed() {
			manager.setError(err)
			return fmt.Errorf("授权服务器暂时无法完成重新验证：%w", err)
		}
	}
	if current != nil && current.Allowed() && currentKey != key {
		// Release invalidates the local lease before attempting the network call.
		_ = current.Release(ctx)
	}
	newClient, err := manager.factory(manager.deviceHash, manager.deviceKey)
	if err != nil {
		manager.setError(err)
		return fmt.Errorf("创建 Check Pass 客户端失败：%w", err)
	}
	if _, err := newClient.Activate(ctx, key); err != nil {
		newClient.CloseIdleConnections()
		manager.setError(err)
		return err
	}

	manager.mu.Lock()
	oldClient := manager.client
	manager.client = newClient
	manager.cardKey = key
	manager.mu.Unlock()
	if oldClient != nil && oldClient != newClient {
		oldClient.CloseIdleConnections()
	}
	if err := manager.finishActivation(key, remember); err != nil {
		// The session remains valid in memory, but the UI reports that the
		// requested local persistence did not complete.
		manager.setError(fmt.Errorf("授权已生效，但本地认证码保存状态需要检查：%w", err))
	}
	manager.noteAllowed(newClient.Allowed())
	manager.signalWake()
	return nil
}

func (manager *Manager) finishActivation(key string, remember bool) error {
	var persistErr error
	if remember {
		persistErr = saveCardKey(manager.keyPath, key)
	} else {
		persistErr = deleteCardKey(manager.keyPath)
	}
	manager.mu.Lock()
	manager.cardKey = key
	if persistErr == nil {
		manager.remembered = remember
		manager.lastError = ""
	} else {
		manager.lastError = "授权已生效，但本地认证码保存失败；本次运行仍可使用，重启后可能需要重新输入"
	}
	manager.mu.Unlock()
	return persistErr
}

func (manager *Manager) CheckEntry(ctx context.Context) error {
	manager.opMu.Lock()
	defer manager.opMu.Unlock()
	manager.mu.RLock()
	current := manager.client
	manager.mu.RUnlock()
	if current == nil || !current.Allowed() {
		manager.noteAllowed(false)
		return errors.New("授权已过期或尚未激活，不能打开此功能")
	}
	if _, err := current.Heartbeat(ctx); err != nil {
		manager.setError(err)
		manager.noteAllowed(current.Allowed())
		return fmt.Errorf("打开此功能前的授权复核失败：%w", err)
	}
	if !current.Allowed() {
		manager.noteAllowed(false)
		return errors.New("授权复核完成前租约已到期，请重新激活")
	}
	manager.clearError()
	return nil
}

func (manager *Manager) Forget(ctx context.Context) error {
	manager.opMu.Lock()
	defer manager.opMu.Unlock()
	manager.mu.RLock()
	current := manager.client
	manager.mu.RUnlock()
	if current != nil {
		_ = current.Release(ctx)
		current.CloseIdleConnections()
	}
	err := deleteCardKey(manager.keyPath)
	manager.mu.Lock()
	manager.client = nil
	manager.cardKey = ""
	manager.remembered = false
	if err != nil {
		manager.lastError = "无法清除本地认证码：" + err.Error()
	} else {
		manager.lastError = "本地认证码已清除"
	}
	manager.mu.Unlock()
	manager.noteAllowed(false)
	manager.signalWake()
	return err
}

func (manager *Manager) Locked() <-chan struct{} { return manager.locked }

func (manager *Manager) Close() {
	manager.mu.Lock()
	cancel := manager.cancel
	current := manager.client
	manager.client = nil
	manager.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	manager.opMu.Lock()
	if current != nil {
		ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
		_ = current.Release(ctx)
		stop()
		current.CloseIdleConnections()
	}
	manager.opMu.Unlock()
}

func (manager *Manager) run(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		manager.mu.RLock()
		current, key, remembered := manager.client, manager.cardKey, manager.remembered
		manager.mu.RUnlock()
		if current != nil && current.Allowed() {
			result, remaining := current.Status()
			interval := 15 * time.Second
			if result.HeartbeatAfter > 0 {
				interval = time.Duration(result.HeartbeatAfter) * time.Second
			}
			if remaining > 0 && interval >= remaining {
				interval = remaining / 2
			}
			if interval < time.Second {
				interval = time.Second
			}
			ready, elapsed := manager.waitForTimer(ctx, interval)
			if !ready {
				return
			}
			if !elapsed {
				// A key change or successful activation only resets the timer;
				// it must not trigger a second heartbeat immediately.
				continue
			}
			manager.opMu.Lock()
			manager.mu.RLock()
			sameClient := manager.client == current
			manager.mu.RUnlock()
			var err error
			if sameClient && current.Allowed() {
				_, err = current.Heartbeat(ctx)
			}
			manager.opMu.Unlock()
			if err != nil {
				manager.setError(err)
				manager.noteAllowed(current.Allowed())
			} else if sameClient {
				manager.clearError()
				manager.noteAllowed(current.Allowed())
			}
			continue
		}

		manager.noteAllowed(false)
		if key != "" {
			retryCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := manager.Activate(retryCtx, key, remembered)
			cancel()
			if err == nil {
				continue
			}
			manager.setError(err)
		}
		if !manager.wait(ctx, retryDelay(manager.Status().Message)) {
			return
		}
	}
}

func (manager *Manager) waitForTimer(ctx context.Context, delay time.Duration) (ready, elapsed bool) {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false, false
	case <-manager.wake:
		return true, false
	case <-timer.C:
		return true, true
	}
}

func (manager *Manager) wait(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-manager.wake:
		return true
	case <-timer.C:
		return true
	}
}

func retryDelay(message string) time.Duration {
	switch {
	case strings.Contains(message, "session_active"):
		return 15 * time.Second
	case strings.Contains(message, "disabled"):
		return time.Minute
	default:
		return 30 * time.Second
	}
}

func (manager *Manager) signalWake() {
	select {
	case manager.wake <- struct{}{}:
	default:
	}
}

func (manager *Manager) noteAllowed(allowed bool) {
	manager.mu.Lock()
	if manager.wasAllowed && !allowed {
		select {
		case manager.locked <- struct{}{}:
		default:
		}
	}
	manager.wasAllowed = allowed
	manager.mu.Unlock()
}

func (manager *Manager) setError(err error) {
	if err == nil {
		return
	}
	manager.mu.Lock()
	manager.lastError = err.Error()
	manager.mu.Unlock()
}

func (manager *Manager) clearError() {
	manager.mu.Lock()
	manager.lastError = ""
	manager.mu.Unlock()
}

func validateCardKey(key string) error {
	if len(key) < 4 || len(key) > 256 {
		return errors.New("认证码长度无效")
	}
	for _, char := range key {
		if unicode.IsControl(char) {
			return errors.New("认证码包含不允许的控制字符")
		}
	}
	return nil
}
