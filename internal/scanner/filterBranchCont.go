package scanner

import (
	"du-tree/internal/models"
)

// var pageSize = 100

// func filter(input []*models.Node, filters models.ReqFilters) []*models.Node {
// func filter(br *models.Branch, filters models.ReqFilters) []*models.Node {
func filter(br *models.Branch, filters models.ReqFilters) {
	// newCont := make([]*models.Node, len(input))
	newCont := make([]*models.Node, 0, len(br.Content))
	br.HiddenItems = len(br.Content)
	br.HiddenSize = 0

	var moreThan float64 = -1
	switch filters.MoreThan.Unit {
	case "parent %":
		// moreThan = float64(br.Size) / 100.0 * filters.MoreThan.Value
		moreThan = float64(br.Size) * filters.MoreThan.Value
	default:
		moreThan = filters.MoreThan.Value
	}
	// i := 0
	// for _, n := range input {
	for _, n := range br.Content {
		br.HiddenSize += n.Size
		if filters.HideHidden && n.Name[0] == '.' {
			continue
		}

		if float64(n.Size) <= moreThan {
			continue
		}

		newCont = append(newCont, n)
		// re[i] = n
		// i++

		br.HiddenItems--
		br.HiddenSize -= n.Size
	}

	// return newCont
	br.Content = newCont
}

// func filterBranchCont(br *models.Branch, req models.Request) {
func filterBranchCont(br *models.Branch, limit int, flters models.ReqFilters) {
	if len(br.Content) > limit {
		br.IsFiltered = true
		filter(br, flters)

		if len(br.Content) > limit {
			br.ContentCount = len(br.Content)
			br.Content = br.Content[:limit]
		}
	}
}
