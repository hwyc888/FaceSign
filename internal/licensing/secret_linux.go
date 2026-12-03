//go:build linux

package licensing

import (
	"errors"
	"os"
	"syscall"
)

func protectSecret(secret []byte) ([]byte, string, error) {
	if len(secret) == 0 {
		return nil, "", errors.New("本地认证码不能为空")
	}
	return append([]byte(nil), secret...), "linux-owner-file", nil
}

func unprotectSecret(protected []byte, protection string) ([]byte, error) {
	if protection != "linux-owner-file" || len(protected) == 0 {
		return nil, errors.New("本地认证码保护方式不符合预期")
	}
	return append([]byte(nil), protected...), nil
}

func checkCardKeyPermissions(information os.FileInfo) error {
	stat, valid := information.Sys().(*syscall.Stat_t)
	if information.Mode().Perm()&0077 != 0 || !valid || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("Linux 本地认证码文件必须归当前用户所有，且权限为 600")
	}
	return nil
}

func secureDirectory(path string) error {
	if err := os.Chmod(path, 0700); err != nil {
		return err
	}
	information, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat, valid := information.Sys().(*syscall.Stat_t)
	if !information.IsDir() || information.Mode()&os.ModeSymlink != 0 ||
		information.Mode().Perm()&0077 != 0 || !valid || stat.Uid != uint32(os.Geteuid()) {
		return errors.New("Linux 授权目录必须归当前用户所有，且权限为 700")
	}
	return nil
}

func replaceCardKeyFile(source, destination string) error {
	return os.Rename(source, destination)
}
