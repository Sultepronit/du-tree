package scanner

import (
	"context"
	"du-tree/internal/models"
	"sync"
)

// type basicNode struct {
// 	ID       int64
// 	Parent   *basicNode
// 	Name     string
// 	Type     string
// 	Size     int64
// 	ScanTime int64
// 	ModTime  int64
// 	notFound bool // dirs only?..
// }

// type dirInfo struct {
// 	ChildrenIds []int64
// 	Locked      int
// 	Temp        int8
// }

// type scanData2 struct {
// 	rootDev uint64

// 	scanMu sync.RWMutex
// 	nodes  map[int64]*basicNode
// 	dirs   map[int64]*dirInfo

// 	inodesMu  sync.RWMutex
// 	devInodes map[uint64]map[uint64]string

// 	viewMu     sync.RWMutex
// 	request    models.Request
// 	cancel     context.CancelFunc
// 	isCanceled bool
// 	hasStem    bool
// 	viewTree   *viewNode
// }

// type dirNode2 struct {
// 	n *basicNode
// 	d *dirInfo
// }

type fileNode3 struct {
	ID       int64
	Parent   *dirNode3 // dirs only?..
	Name     string
	Type     string
	Size     int64
	ScanTime int64
	ModTime  int64
	// notFound bool // dirs only?..
}

type dirNode3 struct {
	ID          int64
	Parent      *dirNode3
	Name        string
	Size        int64
	ScanTime    int64
	ModTime     int64
	notFound    bool
	ChildrenIds []int64
	Locked      int
	Temp        int8
}

type scanData3 struct {
	rootDev uint64

	scanMu sync.RWMutex
	dirs   map[int64]*dirNode3
	files  map[int64]*fileNode3

	inodesMu  sync.RWMutex
	devInodes map[uint64]map[uint64]string

	viewMu     sync.RWMutex
	request    models.Request
	cancel     context.CancelFunc
	isCanceled bool
	hasStem    bool
	viewTree   *viewNode
}
