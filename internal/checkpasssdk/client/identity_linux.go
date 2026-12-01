package client

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"syscall"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func protectSeed(seed []byte) ([]byte, string, error) {
	return seed, "linux-owner-file", nil
}

func unprotectSeed(protected []byte, protection string) ([]byte, error) {
	if protection != "linux-owner-file" {
		return nil, errors.New("设备身份的保护方式不符合预期")
	}
	return protected, nil
}

func checkIdentityPermissions(information os.FileInfo) error {
	stat, valid := information.Sys().(*syscall.Stat_t)
	if information.Mode().Perm()&0077 != 0 || !valid || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("设备身份文件必须归当前用户所有，且权限为 600")
	}
	return nil
}

func decodeProtectedSeed(value string) ([]byte, error) {
	return base64.RawURLEncoding.Strict().DecodeString(value)
}

// SystemDeviceHash namespaces the OS installation identity for your product.
// A cloned machine-id can still be duplicated; the enrolled key adds possession.
func SystemDeviceHash(product string) (string, error) {
	if strings.TrimSpace(product) == "" {
		return "", errors.New("必须提供产品命名空间")
	}
	encoded, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", err
	}
	identifier := strings.ToLower(strings.TrimSpace(string(encoded)))
	if !protocol.IsHex(identifier, 16) || identifier == strings.Repeat("0", 32) {
		return "", errors.New("machine-id 缺失或无效")
	}
	return protocol.Hash([]byte(product + ":v1:linux:" + identifier)), nil
}
