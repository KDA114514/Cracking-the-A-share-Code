package str

import "strings"

var (
	HasPrefix  = strings.HasPrefix
	HasSuffix  = strings.HasSuffix
	Contains   = strings.Contains
	Split      = strings.Split
	ReplaceAll = strings.ReplaceAll
	Count      = strings.Count
	Join       = strings.Join
	NewReader  = strings.NewReader
	TrimPrefix = strings.TrimPrefix
	TrimSuffix = strings.TrimSuffix
	TrimSpace  = strings.TrimSpace
	Index      = strings.Index
	Title      = strings.Title
	ToUpper    = strings.ToUpper
	ToLower    = strings.ToLower

	IsBegin = strings.HasPrefix

	IsEnd = strings.HasSuffix
)
