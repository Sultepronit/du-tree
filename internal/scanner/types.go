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
	ChildrenIds []int64
	Locked      int
	Temp        int8
	notFound    bool
}

type DirNode struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Size          int64  `json:"size"`
	ModTime       int64  `json:"modTime"`
	ScanTime      int64  `json:"scanTime"`
	ChildrenCount int    `json:"childrenCount"`
	Locked        int    `json:"locked,omitempty"`
	Temp          int8   `json:"temp,omitempty"`
	NotFound      bool   `json:"notFound,omitempty"`
}

type FileNode struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Size        int64  `json:"size"`
	ModTime     int64  `json:"modTime"`
	ScanTime    int64  `json:"scanTime"`
	LinkPath    string `json:"linkPath,omitempty"`
	Nlink       uint64 `json:"nlink,omitempty"`
	IsNeglected bool   `json:"isNeglected,omitempty"`
}

type Branch struct {
	ID int64 `json:"id"`
	// Name           string  `json:"name"`
	// Size           int64   `json:"size"`
	// Locked         int     `json:"locked,omitempty"`
	Temp int8 `json:"temp,omitempty"`
	// NotFound       bool    `json:"notFound,omitempty"`
	// ChildrenCount  int     `json:"childrenCount"`
	ChildrenIds    []int64 `json:"childrenIds,omitempty"`
	Limit          int     `json:"limit"`
	IsFiltered     bool    `json:"isFiltered,omitempty"`
	HiddenChildren int     `json:"hiddenChildren,omitempty"`
	HiddenSize     int64   `json:"hiddenSize"`
}

type queueBranch struct {
	ID    int64 `json:"id"`
	Limit int   `json:"limit"`
}

type Queue struct {
	NewBranch bool          `json:"newBranch"`
	Branches  []queueBranch `json:"branches"`
	Nodes     []int64       `json:"nodes"`
}

type UpdateReq2 struct {
	Filters models.ReqFilters `json:"filters"`
	Queue   Queue             `json:"queue"`
}

type Report struct {
	Branches []Branch   `json:"branches,omitempty"`
	Dirs     []DirNode  `json:"dirs",omitempty`
	Files    []FileNode `json:"files,omitempty"`
}
