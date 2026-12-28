package scanner

import "du-tree/internal/models"

func presentDirs(ids []int64) []DirNode {
	re := make([]DirNode, len(ids))
	for i, id := range ids {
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

func presentBranches(rbs []queueBranch, req models.Request) []Branch {
	re := make([]Branch, len(rbs))
	for i, r := range rbs {
		if d, ok := data.dirs[r.ID]; ok {
			ids := d.ChildrenIds
			// if len(ids) > req.Limit { // TO DO!!!
			// 	ids = ids[:req.Limit]
			// }
			if len(ids) > 500 { // TO DO!!!
				ids = ids[:500]
			}

			re[i] = Branch{
				ID:          d.ID,
				Temp:        d.Temp,
				ChildrenIds: ids,
			}
		}
	}

	return re
}

func Present(req Queue, req2 models.Request) *Report {
	re := Report{}
	fids := make([]int64, 0, len(req.Nodes))
	dids := make([]int64, 0, len(req.Nodes))
	for _, id := range req.Nodes {
		if id < 0 {
			fids = append(fids, id)
		} else {
			dids = append(dids, id)
		}
	}

	data.scanMu.RLock()
	re.Branches = presentBranches(req.Branches, req2)
	re.Dirs = presentDirs(dids)
	data.scanMu.RUnlock()

	return &re
}
