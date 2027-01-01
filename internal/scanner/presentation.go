package scanner

func presentBranches(req UpdateReq2) ([]Branch, []int64) {
	rbs := req.Queue.Branches
	b := make([]Branch, len(rbs))
	n := make([]int64, 0, 10)
	for i, r := range rbs {
		if d, ok := data.dirs[r.ID]; ok {
			ids := d.ChildrenIds
			if len(ids) > 500 { // TO DO!!!
				ids = ids[:500]
			}

			b[i] = Branch{
				ID:            d.ID,
				Temp:          d.Temp,
				Limit:         r.Limit,
				ChildrenCount: len(d.ChildrenIds),
				ChildrenIds:   ids,
			}

			if req.Queue.NewBranch {
				n = append(n, ids...) // good idea?
			}
		}
	}

	return b, n
}

func presentDirs(ids []int64) []DirNode {
	re := make([]DirNode, 0, len(ids))
	for _, id := range ids {
		if id < 0 {
			continue
		}
		if d, ok := data.dirs[id]; ok {
			// re[i] = DirNode{
			re = append(re, DirNode{
				ID:       d.ID,
				Name:     d.Name,
				Size:     d.Size,
				ModTime:  d.ModTime,
				ScanTime: d.ScanTime,
				Locked:   d.Locked,
				IsEmpty:  len(d.ChildrenIds) == 0,
				Temp:     d.Temp,
				NotFound: d.notFound,
			})
		}
	}

	return re
}

func presentFiles(ids []int64) []FileNode {
	re := make([]FileNode, 0, len(ids))
	for _, id := range ids {
		if id >= 0 {
			continue
		}
		if d, ok := data.files[id]; ok {
			// re[i] = DirNode{
			re = append(re, FileNode{
				ID:       d.ID,
				Name:     d.Name,
				Type:     d.Type,
				Size:     d.Size,
				ModTime:  d.ModTime,
				ScanTime: d.ScanTime,
			})
		}
	}

	return re
}

// func Present(req Queue, req2 models.Request) *Report {
func Present(req UpdateReq2) *Report {
	re := Report{}

	data.scanMu.RLock()
	// re.Branches = presentBranches(req.Branches, req2)
	// re.Branches, addDirs := presentBranches(req)
	b, addDirs := presentBranches(req)
	re.Branches = b
	req.Queue.Nodes = append(req.Queue.Nodes, addDirs...)
	// fmt.Println(addDirs)
	// re.Dirs = presentDirs(dids)
	data.scanMu.RUnlock()

	data.scanMu.RLock()
	re.Dirs = presentDirs(req.Queue.Nodes)
	data.scanMu.RUnlock()

	data.scanMu.RLock()
	re.Files = presentFiles(req.Queue.Nodes)
	data.scanMu.RUnlock()

	return &re
}
