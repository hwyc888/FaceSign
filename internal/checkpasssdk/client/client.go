// Package client implements Check Pass v2 proof-of-possession licensing.
// An application must gate protected work on Allowed; creating a Client alone
// does not protect application functionality.
package client

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type Config struct {
	BaseURL    string
	DeviceHash string
	// DeviceKey can be a software key or a hardware-backed Ed25519 crypto.Signer.
	DeviceKey crypto.Signer
	// ServerKeys is an out-of-band pin set. Never download it from an untrusted
	// server at first connection. Multiple pins support staged key rotation.
	ServerKeys map[string]ed25519.PublicKey
	RootCAs    *x509.CertPool
	// TLSServerPins optionally requires one of these base64url SHA-256 hashes
	// of the leaf certificate's SubjectPublicKeyInfo in addition to normal TLS validation.
	TLSServerPins []string
}

var errTLSServerIdentity = errors.New("TLS 服务器公钥与可信配置不匹配")

type Client struct {
	baseURL      string
	deviceHash   string
	publicKey    string
	deviceKey    crypto.Signer
	serverKeys   map[string]ed25519.PublicKey
	httpClient   *http.Client
	operations   sync.Mutex
	state        sync.RWMutex
	identifier   string
	token        string
	deadline     time.Time
	bootDeadline time.Duration
	bootClock    func() (time.Duration, error)
	result       protocol.SessionResult
}

type RemoteError struct {
	Status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (failure *RemoteError) Error() string {
	return fmt.Sprintf("授权错误 %s（HTTP %d）：%s", failure.Code, failure.Status, failure.Message)
}

func New(config Config) (*Client, error) {
	parsed, err := url.Parse(strings.TrimRight(config.BaseURL, "/"))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Path != "" ||
		parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return nil, errors.New("BaseURL 必须为 HTTPS 源地址")
	}
	address := net.ParseIP(parsed.Hostname())
	loopback := parsed.Hostname() == "localhost" || (address != nil && address.IsLoopback())
	if parsed.Scheme != "https" && !(parsed.Scheme == "http" && loopback) {
		return nil, errors.New("必须使用 HTTPS，仅开发环境的本机回环地址例外")
	}
	if !protocol.IsHex(config.DeviceHash, 32) || config.DeviceKey == nil {
		return nil, errors.New("必须提供 DeviceHash 和 DeviceKey")
	}
	if softwareKey, valid := config.DeviceKey.(ed25519.PrivateKey); valid && len(softwareKey) != ed25519.PrivateKeySize {
		return nil, errors.New("软件设备私钥长度无效")
	}
	devicePublicKey, valid := config.DeviceKey.Public().(ed25519.PublicKey)
	if !valid || len(devicePublicKey) != ed25519.PublicKeySize {
		return nil, errors.New("DeviceKey 必须是 Ed25519 签名器")
	}
	serverKeys := make(map[string]ed25519.PublicKey, len(config.ServerKeys))
	for keyID, publicKey := range config.ServerKeys {
		if len(publicKey) != ed25519.PublicKeySize || keyID != protocol.KeyID(publicKey) {
			return nil, errors.New("固定信任的服务器公钥无效")
		}
		serverKeys[keyID] = append(ed25519.PublicKey(nil), publicKey...)
	}
	if len(serverKeys) == 0 {
		return nil, errors.New("必须至少提供一个固定信任的服务器公钥")
	}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: config.RootCAs}
	if config.TLSServerPins != nil {
		if parsed.Scheme != "https" || len(config.TLSServerPins) == 0 || len(config.TLSServerPins) > 8 {
			return nil, errors.New("TLS 公钥校验需要 HTTPS 和 1 至 8 个可信指纹")
		}
		pins := make(map[[sha256.Size]byte]bool, len(config.TLSServerPins))
		for _, pin := range config.TLSServerPins {
			raw, err := protocol.Decode(pin, sha256.Size)
			if err != nil {
				return nil, errors.New("TLS 服务器公钥指纹格式无效")
			}
			pins[[sha256.Size]byte(raw)] = true
		}
		tlsConfig.VerifyConnection = func(state tls.ConnectionState) error {
			if len(state.VerifiedChains) != 0 && len(state.PeerCertificates) != 0 &&
				pins[sha256.Sum256(state.PeerCertificates[0].RawSubjectPublicKeyInfo)] {
				return nil
			}
			return errTLSServerIdentity
		}
	}
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSClientConfig:     tlsConfig,
		TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 5 * time.Second,
		IdleConnTimeout: 60 * time.Second, MaxIdleConns: 4, MaxIdleConnsPerHost: 2,
	}
	return &Client{
		baseURL: parsed.String(), deviceHash: config.DeviceHash,
		bootClock: elapsedSinceBoot,
		deviceKey: config.DeviceKey, publicKey: protocol.Encode(devicePublicKey), serverKeys: serverKeys,
		httpClient: &http.Client{Transport: transport, Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

// Allowed requires both an in-process monotonic deadline and a suspend-inclusive
// OS boot-clock deadline. Neither is restored from disk or based on local dates.
func (client *Client) Allowed() bool {
	client.state.RLock()
	defer client.state.RUnlock()
	bootTime, err := client.bootClock()
	return err == nil && !client.deadline.IsZero() && time.Now().Before(client.deadline) && bootTime < client.bootDeadline
}

func (client *Client) invalidate() {
	client.state.Lock()
	defer client.state.Unlock()
	client.deadline = time.Time{}
	client.bootDeadline = 0
}

// Status intentionally never exposes the bearer session token.
func (client *Client) Status() (protocol.SessionResult, time.Duration) {
	client.state.RLock()
	defer client.state.RUnlock()
	bootTime, err := client.bootClock()
	if err != nil {
		return client.result, 0
	}
	return client.result, max(time.Duration(0), min(time.Until(client.deadline), client.bootDeadline-bootTime))
}

func (client *Client) Activate(ctx context.Context, key string) (protocol.SessionResult, error) {
	client.operations.Lock()
	defer client.operations.Unlock()
	if client.token != "" {
		return protocol.SessionResult{}, errors.New("此客户端已有会话；请先释放，再重新激活")
	}
	return client.execute(ctx, "activate", key)
}

func (client *Client) Heartbeat(ctx context.Context) (protocol.SessionResult, error) {
	client.operations.Lock()
	defer client.operations.Unlock()
	if client.token == "" {
		return protocol.SessionResult{}, errors.New("请先激活，再发送心跳")
	}
	return client.execute(ctx, "heartbeat", "")
}

// Release stops local authorization before any network activity, even if the
// server is unavailable. A lost release can be retried with a fresh challenge.
func (client *Client) Release(ctx context.Context) error {
	client.operations.Lock()
	defer client.operations.Unlock()
	client.invalidate()
	if client.token == "" {
		return nil
	}
	_, err := client.execute(ctx, "release", "")
	return err
}

func (client *Client) CloseIdleConnections() { client.httpClient.CloseIdleConnections() }

func (client *Client) post(ctx context.Context, path string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := client.httpClient.Do(request)
	if err != nil {
		// net/http errors include the URL, not the secret-bearing request body.
		return err
	}
	defer response.Body.Close()
	encoded, err := io.ReadAll(io.LimitReader(response.Body, 16385))
	if err != nil {
		return err
	}
	if len(encoded) > 16384 {
		return errors.New("授权响应超出大小限制")
	}
	if response.StatusCode != http.StatusOK {
		var envelope struct {
			Error RemoteError `json:"error"`
		}
		if err := json.Unmarshal(encoded, &envelope); err != nil || envelope.Error.Code == "" {
			return &RemoteError{Status: response.StatusCode, Code: "http_error", Message: "授权服务返回了非预期的 HTTP 响应"}
		}
		envelope.Error.Status = response.StatusCode
		return &envelope.Error
	}
	if err := json.Unmarshal(encoded, output); err != nil {
		return errors.New("授权响应的 JSON 无效")
	}
	return nil
}

func (client *Client) execute(ctx context.Context, action, key string) (protocol.SessionResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	startedAt := time.Now()
	startedBootTime, err := client.bootClock()
	if err != nil {
		client.invalidate()
		return protocol.SessionResult{}, fmt.Errorf("读取包含休眠时间的时钟失败：%w", err)
	}
	operation := protocol.Operation{Version: protocol.Version, Action: action, Key: key,
		DeviceHash: client.deviceHash, PublicKey: client.publicKey, RequestNonce: protocol.NewNonce()}
	if action != "activate" {
		operation.LicenseID, operation.SessionToken = client.identifier, client.token
	}
	var challenge protocol.Challenge
	if err := client.post(ctx, "/api/v2/challenge", operation, &challenge); err != nil {
		return protocol.SessionResult{}, client.handleError(err)
	}
	if !protocol.IsHex(challenge.ID, 32) {
		client.invalidate()
		return protocol.SessionResult{}, errors.New("服务器挑战无效")
	}
	request := protocol.Request{ChallengeID: challenge.ID, Operation: operation}
	signature, err := client.deviceKey.Sign(rand.Reader, protocol.RequestMessage(request), crypto.Hash(0))
	if err != nil {
		client.invalidate()
		return protocol.SessionResult{}, fmt.Errorf("签署设备证明失败：%w", err)
	}
	request.Signature = protocol.Encode(signature)
	var receipt protocol.SignedReceipt
	if err := client.post(ctx, "/api/v2/execute", request, &receipt); err != nil {
		return protocol.SessionResult{}, client.handleError(err)
	}
	publicKey := client.serverKeys[receipt.KeyID]
	result, err := protocol.VerifyReceipt(publicKey, request, receipt)
	if err != nil {
		client.invalidate()
		return protocol.SessionResult{}, err
	}
	if err := validateResult(operation, result); err != nil {
		client.invalidate()
		return protocol.SessionResult{}, err
	}
	// Subtract one second for the server's integer Unix timestamp resolution.
	// Starting before BOTH round trips also conservatively accounts for latency.
	leaseDuration := time.Duration(max(int64(0), result.LeaseUntil-result.ServerTime-1)) * time.Second
	deadline := startedAt.Add(leaseDuration)
	client.state.Lock()
	if action == "activate" {
		client.identifier, client.token = result.LicenseID, result.SessionToken
	}
	if action == "release" {
		client.identifier, client.token, client.deadline = "", "", time.Time{}
		client.bootDeadline = 0
	} else {
		client.deadline = deadline
		client.bootDeadline = startedBootTime + leaseDuration
	}
	result.SessionToken = ""
	client.result = result
	client.state.Unlock()
	if action != "release" && !client.Allowed() {
		return result, errors.New("已验证的租约在传输期间已耗尽；未授予本地使用权限")
	}
	return result, nil
}

func (client *Client) handleError(err error) error {
	var certificateError *tls.CertificateVerificationError
	if errors.Is(err, errTLSServerIdentity) || errors.As(err, &certificateError) {
		client.invalidate()
		return err
	}
	var remote *RemoteError
	if errors.As(err, &remote) && remote.Status >= 400 && remote.Status < 500 {
		client.invalidate()
		if remote.Code == "invalid_session" || remote.Code == "disabled" || remote.Code == "expired" {
			client.token, client.identifier = "", ""
		}
	}
	// Transport/5xx failures cannot extend the existing monotonic deadline.
	return err
}

func validateResult(operation protocol.Operation, result protocol.SessionResult) error {
	validMode := result.Mode == "activation" || result.Mode == "fixed" || result.Mode == "usage" || result.Mode == "permanent"
	if !protocol.IsHex(result.LicenseID, 32) || !validMode || result.ServerTime <= 0 || result.RemainingSeconds < 0 {
		return errors.New("签名授权字段无效")
	}
	if operation.Action == "activate" {
		if !protocol.IsHex(result.SessionToken, 32) {
			return errors.New("激活回执缺少会话令牌")
		}
	} else if result.LicenseID != operation.LicenseID || result.SessionToken != "" {
		return errors.New("回执会话与请求不匹配")
	}
	if operation.Action == "release" {
		if result.LeaseUntil != 0 {
			return errors.New("释放回执未结束租约")
		}
		return nil
	}
	leaseSeconds := result.LeaseUntil - result.ServerTime
	if leaseSeconds <= 0 || leaseSeconds > protocol.MaximumLeaseSeconds || result.HeartbeatAfter < 1 ||
		result.HeartbeatAfter > 20 || (result.ExpiresAt != 0 && result.LeaseUntil > result.ExpiresAt) ||
		(result.Mode == "usage" && leaseSeconds > result.RemainingSeconds) {
		return errors.New("签名租约的边界无效")
	}
	return nil
}
