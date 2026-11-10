package listed

import (
	"cmp"
	"slices"
	"strings"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

func mainTie(a, b *model.ExternalTitle) bool {
	if !a.Kind.TiedBySeries() {
		return true
	}

	return (a.Parent != nil && *a.Parent == b.ExternalRef) || (b.Parent != nil && *b.Parent == a.ExternalRef)
}

func groupFranchise(titles []*model.ExternalTitle) [][]*model.ExternalTitle {
	byRef := make(map[model.ExternalRef]*model.ExternalTitle, len(titles))
	for _, title := range titles {
		byRef[title.ExternalRef] = title
	}

	neighbours := make(map[model.ExternalRef][]*model.ExternalTitle, len(titles))
	for _, title := range titles {
		for _, ref := range title.Related {
			other, ok := byRef[ref]
			if !ok || other == title {
				continue
			}

			neighbours[title.ExternalRef] = append(neighbours[title.ExternalRef], other)
			neighbours[ref] = append(neighbours[ref], title)
		}
	}

	group := make(map[model.ExternalRef]int, len(titles))
	for label, start := range sortedTitles(titles) {
		if _, seen := group[start.ExternalRef]; seen {
			continue
		}

		group[start.ExternalRef] = label
		stack := []*model.ExternalTitle{start}
		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			for _, other := range neighbours[current.ExternalRef] {
				if _, seen := group[other.ExternalRef]; seen || !mainTie(current, other) {
					continue
				}

				group[other.ExternalRef] = label
				stack = append(stack, other)
			}
		}
	}

	for foldBorrowedCast(titles, neighbours, group) {
	}

	return collectGroups(titles, group)
}

func foldBorrowedCast(titles []*model.ExternalTitle, neighbours map[model.ExternalRef][]*model.ExternalTitle, group map[model.ExternalRef]int) bool {
	holders := map[string]map[int]bool{}
	for _, title := range titles {
		for _, key := range title.CastKeys {
			if holders[key] == nil {
				holders[key] = map[int]bool{}
			}

			holders[key][group[title.ExternalRef]] = true
		}
	}

	groups := collectGroups(titles, group)
	slices.SortStableFunc(groups, func(a, b []*model.ExternalTitle) int {
		return cmp.Compare(len(a), len(b))
	})

	for _, members := range groups {
		ownCast := slices.ContainsFunc(members, func(member *model.ExternalTitle) bool {
			return slices.ContainsFunc(member.CastKeys, func(key string) bool { return len(holders[key]) == 1 })
		})
		if ownCast {
			continue
		}

		own := group[members[0].ExternalRef]
		touches := map[int]int{}
		for _, member := range members {
			for _, other := range neighbours[member.ExternalRef] {
				if label := group[other.ExternalRef]; label != own {
					touches[label]++
				}
			}
		}

		if len(touches) == 0 {
			continue
		}

		target := -1
		for label, count := range touches {
			if target == -1 || count > touches[target] || (count == touches[target] && label < target) {
				target = label
			}
		}

		for _, member := range members {
			group[member.ExternalRef] = target
		}

		return true
	}

	return false
}

func collectGroups(titles []*model.ExternalTitle, group map[model.ExternalRef]int) [][]*model.ExternalTitle {
	byLabel := map[int][]*model.ExternalTitle{}
	var labels []int
	for _, title := range titles {
		label := group[title.ExternalRef]
		if _, seen := byLabel[label]; !seen {
			labels = append(labels, label)
		}

		byLabel[label] = append(byLabel[label], title)
	}

	groups := make([][]*model.ExternalTitle, 0, len(labels))
	for _, label := range labels {
		groups = append(groups, byLabel[label])
	}

	return groups
}

func sortedTitles(titles []*model.ExternalTitle) []*model.ExternalTitle {
	sorted := slices.Clone(titles)
	slices.SortFunc(sorted, func(a, b *model.ExternalTitle) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ExternalID, b.ExternalID))
	})

	return sorted
}

func groupOf(groups [][]*model.ExternalTitle, ref model.ExternalRef) []*model.ExternalTitle {
	for _, members := range groups {
		if slices.ContainsFunc(members, func(title *model.ExternalTitle) bool { return title.ExternalRef == ref }) {
			return members
		}
	}

	return nil
}

func hasCast(title *model.ExternalTitle) bool {
	return len(title.CastKeys) > 0
}

func splitOf(name string, groups [][]*model.ExternalTitle) spec.FandomSplit {
	kept := slices.IndexFunc(groups, func(members []*model.ExternalTitle) bool {
		return slices.ContainsFunc(members, func(title *model.ExternalTitle) bool { return displayTitle(title) == name })
	})
	if kept < 0 {
		kept = 0
		for i, members := range groups {
			if len(members) > len(groups[kept]) {
				kept = i
			}
		}
	}

	keptAliases := map[string]bool{}
	for _, alias := range aliasesOf(groups[kept]) {
		keptAliases[strings.ToLower(alias)] = true
	}

	split := spec.FandomSplit{Names: namesFor(namedAfter(groups[kept]))}
	for i, members := range groups {
		if i == kept || !slices.ContainsFunc(members, hasCast) {
			continue
		}

		part := spec.FandomPart{Names: namesFor(namedAfter(members)), Aliases: aliasesOf(members)}
		candidates := slices.Clone(part.Aliases)
		for _, member := range members {
			part.Titles = append(part.Titles, member.ExternalRef)
			candidates = append(candidates, namesFor(member)...)
		}

		for _, alias := range candidates {
			if !keptAliases[strings.ToLower(alias)] {
				part.MovedAliases = append(part.MovedAliases, alias)
			}
		}

		split.Parts = append(split.Parts, part)
	}

	return split
}

func namedAfter(members []*model.ExternalTitle) *model.ExternalTitle {
	if members[0].Kind.TiedBySeries() {
		return mostPopular(rootsOf(members))
	}

	return mostPopular(members)
}

func rootsOf(members []*model.ExternalTitle) []*model.ExternalTitle {
	inGroup := make(map[model.ExternalRef]bool, len(members))
	for _, member := range members {
		inGroup[member.ExternalRef] = true
	}

	var roots []*model.ExternalTitle
	for _, member := range members {
		if member.Parent == nil || !inGroup[*member.Parent] {
			roots = append(roots, member)
		}
	}

	if len(roots) == 0 {
		return members
	}

	return roots
}
