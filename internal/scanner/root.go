package scanner

import (
	"context"
	"du-tree/internal/models"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

var nextID atomic.Int64

// var data scanData2
var data scanData3

var rootDev uint64

func newID() int64 {
	// return nextID.Add(1)
	re := nextID.Add(1)
	// fmt.Println(re)
	return re
}

func getRoot(target string) (size int64, err error) {
	info, err := os.Lstat(target)
	if err != nil {
		return 0, err
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		rootDev = stat.Dev
		data.rootDev = stat.Dev
		return stat.Blocks * 512, nil
	}

	return 0, errors.New("no syscall.Stat_t")
}

// var waited1 int64
// var waited int64
// var waited3 int64

// func Init(req models.Request) (*models.Branch, error) {
func Init(req models.Request) *Report {
	if !strings.HasSuffix(req.Path, "/") {
		req.Path += "/"
	}
	log.Println("Scanning:", req.Path)
	start := time.Now()
	data.scanMu.Lock()
	data.viewMu.Lock()
	data.inodesMu.Lock()

	// waited1 = 0
	// waited = 0
	// waited3 = 0

	if data.cancel != nil {
		log.Println("Previous scan is still running!")
		// return?
		// return nil, nil
		return nil
	}

	nextID.Store(0)

	data.request = req

	// data.scanTree = &dirNode{Temp: 2}
	data.devInodes = make(map[uint64]map[uint64]string)
	// data.viewTree = &viewNode{dirNode: data.scanTree}

	// data.nodes = map[int64]*basicNode{0: {Type: "d"}}
	// data.dirs = map[int64]*dirInfo{0: {Temp: 2}}

	data.dirs = map[int64]*dirNode3{0: {Temp: 2}}
	data.files = make(map[int64]*fileNode3)

	data.hasStem = false
	data.isCanceled = false

	ctx, cancel := context.WithCancel(context.Background())
	data.cancel = cancel

	if req.Options.BlockSize || req.Options.OneFS {
		rootSize, err := getRoot(req.Path)
		if err != nil {
			fmt.Println("init/getRootBlockSize:", err)
		}
		if req.Options.BlockSize {
			// data.scanTree.Size = rootSize
			// fmt.Println(data.nodes)
			// fmt.Println(data.nodes[0])
			// data.nodes[0].Size = rootSize
			data.dirs[0].Size = rootSize
		}

	}
	data.scanMu.Unlock()
	data.viewMu.Unlock()
	data.inodesMu.Unlock()

	go func() {
		// err := scanDir(ctx, req.Path, data.scanTree, req.Options)
		// r := dirNode2{n: data.dirs[0], d: data.dirs[0]}
		err := scanDir(ctx, req.Path, data.dirs[0], req.Options)
		if err != nil {
			fmt.Println("init/scanDir:", err)
		}

		// data.scanMu.Lock()
		data.viewMu.Lock()
		data.cancel = nil
		// helpers.TempPrinAsJson(data.devInodes)
		// log.Printf("Total: %dB (%s)", data.scanTree.Size, time.Since(start))
		log.Printf("Total: %dB (%s)", data.dirs[0].Size, time.Since(start))
		// data.scanMu.Unlock()
		// helpers.TempPrinAsJson(data.dirs)
		// helpers.TempPrinAsJson(data.nodes)
		data.viewMu.Unlock()
		// fmt.Println(waited1/1000000, "ms")
		// fmt.Println(waited/1000000, "ms")
		// fmt.Println(waited3/1000000, "ms")
	}()

	time.Sleep(time.Millisecond * 10)
	// return PresentDir("", req)
	// return Present(Queue{
	// 	true,
	// 	[]queueBranch{{ID: 0, Limit: req.Limit}},
	// 	[]int64{0},
	// }, req)
	return Present(UpdateReq2{
		Filters: req.Filters,
		Queue: Queue{
			true,
			[]queueBranch{{ID: 0, Limit: req.Limit}},
			[]int64{0},
		}})
	// return nil, nil
}

func Stop() {
	data.viewMu.Lock()
	defer data.viewMu.Unlock()

	if data.cancel != nil {
		log.Println("Canceling scan...")
		data.cancel()
		data.cancel = nil
		data.isCanceled = true
	} else {
		log.Println("No scan is currently running.")
	}
}
