//go:build !linux && !windows

package licensing

import (
	"errors"
	"os"
)

func protectSecret([]byte) ([]byte, string, error) {
	return nil, "", errors.New("当前操作系统不支持安全保存 Check Pass 认证码")
}

func unprotectSecret([]byte, string) ([]byte, error) {
	return nil, errors.New("当前操作系统不支持安全读取 Check Pass 认证码")
}

func checkCardKeyPermissions(os.FileInfo) error { return nil }
func secureDirectory(string) error { return nil }
func replaceCardKeyFile(string, string) error { return errors.New("当前操作系统不支持保存 Check Pass 认证码") }
