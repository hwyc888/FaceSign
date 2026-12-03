//go:build windows

package licensing

import (
	"errors"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

func protectSecret(secret []byte) ([]byte, string, error) {
	if len(secret) == 0 {
		return nil, "", errors.New("本地认证码不能为空")
	}
	input := windows.DataBlob{Size: uint32(len(secret)), Data: &secret[0]}
	var output windows.DataBlob
	if err := windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		return nil, "", err
	}
	runtime.KeepAlive(secret)
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...), "windows-dpapi-user", nil
}

func unprotectSecret(protected []byte, protection string) ([]byte, error) {
	if protection != "windows-dpapi-user" || len(protected) == 0 {
		return nil, errors.New("本地认证码保护方式不符合预期")
	}
	input := windows.DataBlob{Size: uint32(len(protected)), Data: &protected[0]}
	var output windows.DataBlob
	if err := windows.CryptUnprotectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		return nil, err
	}
	runtime.KeepAlive(protected)
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...), nil
}

func checkCardKeyPermissions(information os.FileInfo) error {
	if !information.Mode().IsRegular() {
		return errors.New("Windows 本地认证码必须是普通文件")
	}
	return nil
}

func secureDirectory(path string) error {
	information, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !information.IsDir() || information.Mode()&os.ModeSymlink != 0 {
		return errors.New("Windows 授权目录必须是普通目录")
	}
	return nil
}

func replaceCardKeyFile(source, destination string) error {
	return windows.MoveFileEx(source, destination, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
