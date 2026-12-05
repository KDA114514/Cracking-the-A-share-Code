package str

import (
	"strings"
	"unsafe"
)

func Pointer(s string) *string {
	return &s
}

func Bytes(s *string) *[]byte {
	return (*[]byte)(unsafe.Pointer(s))
}

func Reverse(str string) string {
	str1 := []rune(str)
	str2 := []rune(str)
	n := len(str1)
	for i := 0; i < n; i++ {
		str1[i] = str2[n-i-1]
	}
	return string(str1)
}

func HasRepeat(str string) bool {
	m := make(map[int32]bool)
	for _, v := range str {
		if m[v] {
			return true
		}
		m[v] = true
	}
	return false
}

func CropFirst(str, crop string, retain ...bool) string {
	n := strings.Index(str, crop)
	if n >= 0 {
		if len(retain) > 0 && !retain[0] {
			return str[n+len(crop):]
		}
		return str[n:]
	}
	return str
}

func CropLast(str, crop string, retain ...bool) string {
	n := strings.LastIndex(str, crop)
	if n+len(crop) <= len(str) && n >= 0 {
		if len(retain) > 0 && !retain[0] {
			return str[:n]
		}
		return str[:n+len(crop)]
	}
	return str
}

func GetLine(s string, idx int) string {
	return GetSplit(s, "\n", idx)
}

func GetSplit(s, sep string, idx int) string {
	list := strings.SplitN(s, sep, idx)
	if len(list) > idx {
		return list[idx]
	}
	return ""
}

func FindCommon(stringsArray ...[]string) (commonStrings []string) {
	if len(stringsArray) == 0 {
		return nil
	} else if len(stringsArray) == 1 {
		return stringsArray[0]
	}
	commonStringsSet := make([]string, 0)
	hash := make(map[string]bool)
	for _, s := range stringsArray[0] {
		hash[s] = true
	}
	for _, s := range stringsArray[1] {
		if _, ok := hash[s]; ok {
			commonStringsSet = append(commonStringsSet, s)
		}
	}
	stringsArray = append([][]string{commonStringsSet}, stringsArray[2:]...)
	return FindCommon(stringsArray...)
}

func MustSplitN(s, sep string, idx int) string {
	list := strings.SplitN(s, sep, idx+2)
	if len(list) > idx && idx >= 0 {
		return list[idx]
	}
	return ""
}
