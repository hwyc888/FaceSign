package licensing

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

type cardKeyFile struct {
	Version    int    `json:"version"`
	Protection string `json:"protection"`
	Value      string `json:"value"`
}

func ensurePrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	return secureDirectory(path)
}

func loadCardKey(path string) (string, bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() || info.Size() > 8192 {
		return "", false, errors.New("本地认证码必须是小型普通文件，不能是符号链接")
	}
	if err := checkCardKeyPermissions(info); err != nil {
		return "", false, err
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return "", false, err
	}
	var stored cardKeyFile
	if err := json.Unmarshal(encoded, &stored); err != nil || stored.Version != 1 || stored.Value == "" {
		return "", false, errors.New("本地认证码文件格式无效")
	}
	protected, err := base64.RawURLEncoding.Strict().DecodeString(stored.Value)
	if err != nil || protocol.Encode(protected) != stored.Value {
		return "", false, errors.New("本地认证码编码无效")
	}
	plain, err := unprotectSecret(protected, stored.Protection)
	if err != nil {
		return "", false, fmt.Errorf("解锁本地认证码失败：%w", err)
	}
	key := strings.TrimSpace(string(plain))
	if err := validateCardKey(key); err != nil {
		return "", false, err
	}
	return key, true, nil
}

func saveCardKey(path, key string) error {
	if err := validateCardKey(key); err != nil {
		return err
	}
	protected, protection, err := protectSecret([]byte(key))
	if err != nil {
		return fmt.Errorf("保护本地认证码失败：%w", err)
	}
	encoded, err := json.Marshal(cardKeyFile{
		Version: 1, Protection: protection, Value: protocol.Encode(protected),
	})
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := ensurePrivateDirectory(dir); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".license-key-*.tmp")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(encoded); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return replaceCardKeyFile(tempPath, path)
}

func deleteCardKey(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
