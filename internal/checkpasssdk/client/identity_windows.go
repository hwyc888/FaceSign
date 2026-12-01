package client

import (
	"encoding/base64"
	"errors"
	"os"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/hwyc888/FaceSign/internal/checkpasssdk/protocol"
)

func protectSeed(seed []byte) ([]byte, string, error) {
	input := windows.DataBlob{Size: uint32(len(seed)), Data: &seed[0]}
	var output windows.DataBlob
	if err := windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		return nil, "", err
	}
	runtime.KeepAlive(seed)
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	return append([]byte(nil), unsafe.Slice(output.Data, int(output.Size))...), "windows-dpapi-user", nil
}

func unprotectSeed(protected []byte, protection string) ([]byte, error) {
	if protection != "windows-dpapi-user" || len(protected) == 0 {
		return nil, errors.New("设备身份的保护方式不符合预期")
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

func checkIdentityPermissions(information os.FileInfo) error {
	// Windows protection comes from per-user DPAPI, not POSIX mode bits.
	return nil
}

func decodeProtectedSeed(value string) ([]byte, error) {
	return base64.RawURLEncoding.Strict().DecodeString(value)
}

func SystemDeviceHash(product string) (string, error) {
	if strings.TrimSpace(product) == "" {
		return "", errors.New("必须提供产品命名空间")
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return "", err
	}
	defer key.Close()
	identifier, _, err := key.GetStringValue("MachineGuid")
	if err != nil || strings.TrimSpace(identifier) == "" {
		return "", errors.New("无法读取 Windows MachineGuid")
	}
	identifier = strings.ToLower(strings.TrimSpace(identifier))
	return protocol.Hash([]byte(product + ":v1:windows:" + identifier)), nil
}
