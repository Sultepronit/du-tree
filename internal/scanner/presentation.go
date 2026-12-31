package scanner

func presentDirs(ids []int64) []DirNode {
	re := make([]DirNode, len(ids))
	for i, id := range ids {
		if id < 0 {
			continue
		}
		if d, ok := data.dirs[id]; ok {
			re[i] = DirNode{
				ID:            d.ID,
				Name:          d.Name,
				Size:          d.Size,
				ModTime:       d.ModTime,
				ScanTime:      d.ScanTime,
				ChildrenCount: len(d.ChildrenIds),
				Locked:        d.Locked,
				Temp:          d.Temp,
				NotFound:      d.notFound,
			}
		}
	}

	return re
}

func presentBranches(req UpdateReq2) ([]Branch, []int64) {
	rbs := req.Queue.Branches
	b := make([]Branch, len(rbs))
	d := make([]int64, 10)
	for i, r := range rbs {
		if bd, ok := data.dirs[r.ID]; ok {
			ids := bd.ChildrenIds
			if len(ids) > 500 { // TO DO!!!
				ids = ids[:500]
			}

			b[i] = Branch{
				ID:          bd.ID,
				Temp:        bd.Temp,
				ChildrenIds: ids,
			}

			if !req.Queue.NewBranch {
				continue
			}

			for _, id := range ids {
				// if id >= 0 {
				d = append(d, id)
				// }
			}
		}
	}

	return b, d
}

// func Present(req Queue, req2 models.Request) *Report {
func Present(req UpdateReq2) *Report {
	re := Report{}
	// fids := make([]int64, 0, len(req.Nodes))
	// dids := make([]int64, 0, len(req.Nodes))
	// for _, id := range req.Nodes {
	// 	if id < 0 {
	// 		fids = append(fids, id)
	// 	} else {
	// 		dids = append(dids, id)
	// 	}
	// }

	data.scanMu.RLock()
	// re.Branches = presentBranches(req.Branches, req2)
	// re.Branches, addDirs := presentBranches(req)
	b, addDirs := presentBranches(req)
	re.Branches = b
	req.Queue.Nodes = append(req.Queue.Nodes, addDirs...)
	// re.Dirs = presentDirs(dids)
	data.scanMu.RUnlock()

	data.scanMu.RLock()
	re.Dirs = presentDirs(req.Queue.Nodes)
	data.scanMu.RUnlock()

	return &re
}
