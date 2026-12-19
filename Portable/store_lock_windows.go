package main

import (
	"errors"
	"syscall"
)

// Opening without sharing excludes other writers until this handle closes.
// Open reparse points themselves and reject them before touching any target.
func lockSyncFile(path string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	const sharingViolation syscall.Errno = 32 // ERROR_SHARING_VIOLATION
	if errors.Is(err, sharingViolation) {
		return nil, errSyncBusy
	}
	if err != nil {
		return nil, err
	}
	var info syscall.ByHandleFileInformation
	err = syscall.GetFileInformationByHandle(h, &info)
	if err == nil && info.FileAttributes&(syscall.FILE_ATTRIBUTE_REPARSE_POINT|syscall.FILE_ATTRIBUTE_DIRECTORY) != 0 {
		err = errors.New("invalid sync lock")
	}
	if err != nil {
		syscall.CloseHandle(h)
		return nil, err
	}
	return func() { syscall.CloseHandle(h) }, nil
}
