package offlineauth

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/client"
	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

const product = "facesign"

type License struct {
	path string
	hash string
	key  ed25519.PrivateKey
	pins []ed25519.PublicKey
}

func Open(dataPath, publicKeys string, createIdentity bool) (*License, error) {
	var pins []ed25519.PublicKey
	if strings.TrimSpace(publicKeys) != "" {
		for _, encoded := range strings.Split(publicKeys, ",") {
			key, err := protocol.Decode(strings.TrimSpace(encoded), ed25519.PublicKeySize)
			if err != nil {
				return nil, fmt.Errorf("FACESIGN_OFFLINE_PUBLIC_KEYS 格式无效: %w", err)
			}
			pins = append(pins, ed25519.PublicKey(key))
		}
		if len(pins) > protocol.MaxOfflineKeys {
			return nil, fmt.Errorf("最多支持 %d 把离线验签公钥", protocol.MaxOfflineKeys)
		}
	}
	dir := filepath.Join(filepath.Dir(dataPath), "check-pass")
	path := filepath.Join(dir, "facesign.cplic")
	identity := filepath.Join(dir, "device.identity")
	if _, err := os.Lstat(identity); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("已有离线授权但设备身份无法读取，请恢复该安装的设备身份")
		}
		if !createIdentity {
			return nil, errors.New("缺少设备身份，请先运行 --offline-request 导出授权申请")
		}
	}
	hash, err := client.SystemDeviceHash(product)
	if err != nil {
		return nil, fmt.Errorf("读取设备指纹失败: %w", err)
	}
	key, err := client.LoadOrCreateIdentity(identity)
	if err != nil {
		return nil, fmt.Errorf("读取设备身份失败: %w", err)
	}
	return &License{path: path, hash: hash, key: key, pins: pins}, nil
}

func (l *License) Request() ([]byte, error) {
	request, err := protocol.CreateOfflineRequest(product, l.hash, l.key)
	if err != nil {
		return nil, err
	}
	return []byte(request), nil
}

func (l *License) ExportRequest(path string) error {
	request, err := l.Request()
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err := writeAndClose(file, request); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}

func (l *License) Import(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > protocol.MaxOfflineFileSize {
		return time.Time{}, errors.New("请选择有效的 .cplic 授权文件")
	}
	src, err := os.Open(path)
	if err != nil {
		return time.Time{}, err
	}
	data, err := io.ReadAll(io.LimitReader(src, protocol.MaxOfflineFileSize+1))
	if err = errors.Join(err, src.Close()); err != nil {
		return time.Time{}, err
	}
	temp, err := os.CreateTemp(filepath.Dir(l.path), ".license-*.tmp")
	if err != nil {
		return time.Time{}, err
	}
	defer os.Remove(temp.Name())
	if err := writeAndClose(temp, data); err != nil {
		return time.Time{}, err
	}
	guard, err := l.guard(temp.Name())
	if err != nil {
		return time.Time{}, err
	}
	grant, err := guard.Check()
	if err != nil {
		return time.Time{}, err
	}
	if err := os.Rename(temp.Name(), l.path); err != nil {
		return time.Time{}, err
	}
	return time.Unix(grant.ExpiresAt, 0), nil
}

func writeAndClose(file *os.File, data []byte) error {
	_, err := file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}

func (l *License) Guard() (*client.OfflineGuard, error) {
	return l.guard(l.path)
}

func (l *License) guard(path string) (*client.OfflineGuard, error) {
	if len(l.pins) == 0 {
		return client.NewOfflineGuard(path, product, l.hash, l.key, nil)
	}
	return client.NewOfflineGuardWithServerKeys(path, product, l.hash, l.key, l.pins)
}

// Protect checks before routing a request to any application or authentication handler.
func Protect(guard *client.OfflineGuard, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := guard.Check(); err != nil {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "FaceSign 离线授权已失效或无法读取，请联系管理员续期。", http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Watch rechecks a running service even when it is idle.
func Watch(ctx context.Context, guard *client.OfflineGuard, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := guard.Check(); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
