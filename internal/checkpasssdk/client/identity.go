package client

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type identityFile struct {
	Version    int    `json:"version"`
	Protection string `json:"protection"`
	Seed       string `json:"seed"`
}

// LoadOrCreateIdentity never silently replaces an unreadable or corrupt identity.
// Losing this file requires an administrator-approved unbind and re-enrollment.
func LoadOrCreateIdentity(path string) (ed25519.PrivateKey, error) {
	if _, err := os.Lstat(path); err == nil {
		return loadIdentity(path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	protected, protection, err := protectSeed(privateKey.Seed())
	if err != nil {
		return nil, fmt.Errorf("保护设备身份失败：%w", err)
	}
	encoded, err := json.Marshal(identityFile{Version: 1, Protection: protection, Seed: protocol.Encode(protected)})
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return loadIdentity(path)
	}
	if err != nil {
		return nil, err
	}
	_, writeError := file.Write(encoded)
	if writeError == nil {
		writeError = file.Sync()
	}
	closeError := file.Close()
	if writeError != nil {
		return nil, writeError
	}
	if closeError != nil {
		return nil, closeError
	}
	return privateKey, nil
}

func loadIdentity(path string) (ed25519.PrivateKey, error) {
	information, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !information.Mode().IsRegular() || information.Size() > 16384 {
		return nil, errors.New("设备身份必须是小型普通文件，不能是符号链接")
	}
	if err := checkIdentityPermissions(information); err != nil {
		return nil, err
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var stored identityFile
	if err := json.Unmarshal(encoded, &stored); err != nil || stored.Version != 1 {
		return nil, errors.New("身份文件格式无效；不要通过删除文件来绕过登记")
	}
	protected, err := decodeProtectedSeed(stored.Seed)
	if err != nil {
		return nil, err
	}
	seed, err := unprotectSeed(protected, stored.Protection)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("当前操作系统用户无法解锁已有的设备身份")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}
