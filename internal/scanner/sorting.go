package scanner

import (
	"cmp"
	"du-tree/internal/models"
	"slices"
	"strings"
)

func sortBySizeThenName(s []*models.Node, dir int) {
	slices.SortFunc(s, func(a, b *models.Node) int {
		if a.Size == b.Size {
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		return cmp.Compare(b.Size, a.Size) * dir
	})
}

func sortByModTimeThanName(s []*models.Node, dir int) {
	slices.SortFunc(s, func(a, b *models.Node) int {
		if a.ModTime == b.ModTime {
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
		return cmp.Compare(a.ModTime, b.ModTime) * dir
	})
}

func sortByName(s []*models.Node, dir int) {
	slices.SortFunc(s, func(a, b *models.Node) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) * dir
	})
}

func sortResults(s []*models.Node, p models.SortParams) {
	dir := -1
	if p.Asc {
		dir = 1
	}
	switch p.By {
	case "size":
		dir *= -1
		sortBySizeThenName(s, dir)
	case "mod time":
		sortByModTimeThanName(s, dir)
	case "name":
		sortByName(s, dir)
	}
}
