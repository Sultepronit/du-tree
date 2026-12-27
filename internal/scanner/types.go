package scanner

import (
	"context"
	"du-tree/internal/models"
	"sync"
)

// type dirDitails struct {
// 	ChildrenIds int64 `json:"childrenIds,omitempty"`
// 	Locked      int   `json:"locked,omitempty"`
// 	Temp        int8  `json:"temp,omitempty"`
// }

// type fileDetails struct {
// 	LinkPath    string `json:"linkPath,omitempty"`
// 	Nlink       uint64 `json:"nlink,omitempty"`
// 	IsNeglected bool   `json:"isNeglected,omitempty"`
// }

// type Node2 struct {
// 	Name     string `json:"name"`
// 	Type     string `json:"type"`
// 	Size     int64  `json:"size"`
// 	ScanTime int64  `json:"scanTime"`
// 	ModTime  int64  `json:"modTime"`
// 	dirDitails
// 	fileDetails
// }

type basicNode struct {
	ID       int64
	Parent   *basicNode
	Name     string
	Type     string
	Size     int64
	ScanTime int64
	ModTime  int64
	notFound bool // dirs only?..
}

type dirInfo struct {
	ChildrenIds []int64
	Locked      int
	Temp        int8
}

type scanData2 struct {
	rootDev uint64

	scanMu sync.RWMutex
	nodes  map[int64]*basicNode
	dirs   map[int64]*dirInfo

	inodesMu  sync.RWMutex
	devInodes map[uint64]map[uint64]string

	viewMu     sync.RWMutex
	request    models.Request
	cancel     context.CancelFunc
	isCanceled bool
	hasStem    bool
	viewTree   *viewNode
}

type dirNode2 struct {
	n *basicNode
	d *dirInfo
}
