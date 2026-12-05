package store

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procReplaceFileW = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")

// replacefileIgnoreMergeErrors is REPLACEFILE_IGNORE_MERGE_ERRORS: a stream
// or attribute that cannot be carried over does not stop the save.
const replacefileIgnoreMergeErrors = 0x00000002

// replace puts the written file in the target's place. ReplaceFile keeps
// what belongs to the file rather than its content, such as alternate data
// streams and attributes, which a rename loses. A new file, or a replace the
// system refuses, is renamed into place instead.
func replace(temp, target string, exists bool) error {
	if exists && replaceFile(target, temp) == nil {
		return nil
	}
	return os.Rename(temp, target)
}

func replaceFile(replaced, replacement string) error {
	replacedPtr, err := windows.UTF16PtrFromString(replaced)
	if err != nil {
		return err
	}
	replacementPtr, err := windows.UTF16PtrFromString(replacement)
	if err != nil {
		return err
	}
	if err := procReplaceFileW.Find(); err != nil {
		return err
	}
	ok, _, callErr := procReplaceFileW.Call(
		uintptr(unsafe.Pointer(replacedPtr)),
		uintptr(unsafe.Pointer(replacementPtr)),
		0,
		replacefileIgnoreMergeErrors,
		0,
		0,
	)
	if ok == 0 {
		return callErr
	}
	return nil
}
