package scanner

func presentDirs(dids []int64) []DirNode {
	re := make([]DirNode, len(dids))
	for i, id := range dids {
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

func Present(req Request) *Report {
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
	re.Dirs = presentDirs(dids)
	data.scanMu.RUnlock()

	return &re
}
