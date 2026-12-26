package scanner

import (
	"du-tree/internal/models"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

func createBranch(target *viewNode, name string) *viewNode {
	// fmt.Printf("dev! creating: [%s]\n", name)
	for _, dir := range target.Dirs {
		if dir.Name == name {

			// create branches if not exist
			if target.Branches == nil {
				target.Branches = make(map[string]*viewNode)
			}

			// create the target we need
			target.Branches[name] = &viewNode{
				dirNode: dir,
			}

			// target = target.Branches[name]
			// break
			re := target.Branches[name]
			growBranch(re)
			return re
		}
	}

	// expectedly this is redundance
	// growBranch(target)

	// return target
	return nil
}

func growBranch(brach *viewNode) {
	for {
		if data.isCanceled {
			break
		}

		data.scanMu.RLock()
		// fmt.Println("dev! scan mu lock!")
		ready := brach.Temp < 2
		data.scanMu.RUnlock()

		if ready {
			break
		}

		// fmt.Println("dev! branch is not ready!")
		time.Sleep(10 * time.Millisecond)
	}
}

func getStem() *viewNode {
	target := data.viewTree
	if !data.hasStem {
		growBranch(target)
		data.hasStem = true
	}

	return target
}

func getBranch(path string) *viewNode {
	// fmt.Println("dev!", path == "")
	if path == "" {
		return getStem()
	}

	parts := strings.Split(path, "/")
	target := data.viewTree
	// fmt.Println(target)
	// if target == nil { // do we need this?
	// 	return nil
	// }

	// fmt.Println("parts!", parts)
	for _, name := range parts {
		if target == nil {
			return nil
		}
		if next, prs := target.Branches[name]; prs {
			target = next
		} else {
			target = createBranch(target, name)
			// for _, dir := range target.Dirs {
			// 	if dir.Name == name {
			// 		// create branches if not exist
			// 		if target.Branches == nil {
			// 			target.Branches = make(map[string]*viewNode)
			// 		}
			// 		// create the target we need
			// 		target.Branches[name] = &viewNode{
			// 			dirNode: dir,
			// 		}
			// 		// set the target
			// 		target = target.Branches[name]
			// 		break
			// 	}
			// }
		}
	}
	return target
}

func PresentDir(path string, req models.Request) (*models.Branch, error) {
	data.viewMu.Lock()
	baseReq := data.request
	branch := getBranch(path)
	if branch == nil {
		data.viewMu.Unlock()
		return nil, errors.New("the branch does not exist")
	}

	if branch.Files == nil {
		data.viewMu.Unlock()
		files, dirs, err := getDirCont(baseReq.Path+path, baseReq.Options)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println(baseReq.Path+path, "not exist!")
				return &models.Branch{IsRemoved: true}, nil
			}
			return nil, err
		}
		data.viewMu.Lock()
		branch.Files = files
		// branch.Dirs = []*dirNode{}
		// helpers.TempPrinAsJson(branch)
		prepareViewDirs(dirs, branch)
	}

	res := parseBranch(branch, true)
	data.viewMu.Unlock()

	// helpers.SortBySizeThenName(res.Content)
	sortResults(res.Content, req.Filters.SortParams)

	filterBranchCont(res, req.Limit, req.Filters)

	return res, nil
}

func checkCanceled() bool {
	// data.scanMu.RLock()
	// defer data.scanMu.RUnlock()

	if data.scanTree == nil {
		return true
	}
	return data.cancel == nil && data.scanTree.Temp != 0
}

func GetUpdate(req models.UpdateReq) []*models.Branch {
	re := make([]*models.Branch, len(req.List))

	data.viewMu.Lock()
	defer data.viewMu.Unlock()

	// if checkCanceled() {
	if data.isCanceled {
		return nil
	}

	// for i, r := range req {
	for i, r := range req.List {
		b := getBranch(r.Path)
		// re[i] = parseBranch(b, false)
		re[i] = parseBranch(b, true)
		re[i].Name = r.Path

		// helpers.SortBySizeThenName(re[i].Content)
		sortResults(re[i].Content, req.Filters.SortParams)

		filterBranchCont(re[i], r.Limit, req.Filters)
	}

	return re
}

func GetState() models.Request {
	data.viewMu.RLock()
	defer data.viewMu.RUnlock()
	return data.request
}
