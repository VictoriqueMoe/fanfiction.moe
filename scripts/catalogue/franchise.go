package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"fanfiction.moe/internal/catalogue/snapshot"
)

type (
	franchise struct {
		members    []media
		popularity int
	}

	rankedCharacter struct {
		id         int
		role       int
		favourites int
		character  snapshot.Character
	}
)

const (
	maxFandomAliases = 20
)

var (
	sameStory = map[string]bool{
		"PREQUEL":     true,
		"SEQUEL":      true,
		"PARENT":      true,
		"SIDE_STORY":  true,
		"SUMMARY":     true,
		"ADAPTATION":  true,
		"SOURCE":      true,
		"ALTERNATIVE": true,
		"COMPILATION": true,
		"CONTAINS":    true,
	}

	formatRank = map[string]int{
		"TV":       0,
		"MANGA":    1,
		"ONA":      2,
		"NOVEL":    3,
		"ONE_SHOT": 4,
		"MOVIE":    5,
		"TV_SHORT": 6,
		"OVA":      7,
		"SPECIAL":  8,
		"MUSIC":    9,
	}

	roleRank = map[string]int{
		"MAIN":       0,
		"SUPPORTING": 1,
		"BACKGROUND": 2,
	}

	mainFormats = map[string]bool{"TV": true, "MANGA": true, "NOVEL": true, "ONA": true}
)

func groupFranchises(entries []media) []franchise {
	parent := make(map[int]int, len(entries))
	for _, entry := range entries {
		parent[entry.ID] = entry.ID
	}

	var find func(id int) int
	find = func(id int) int {
		for parent[id] != id {
			parent[id] = parent[parent[id]]
			id = parent[id]
		}

		return id
	}

	for _, entry := range entries {
		for _, edge := range entry.Relations.Edges {
			if _, fetched := parent[edge.Node.ID]; !fetched || !sameStory[edge.RelationType] {
				continue
			}

			parent[find(edge.Node.ID)] = find(entry.ID)
		}
	}

	grouped := map[int]*franchise{}
	for _, entry := range entries {
		root := find(entry.ID)
		group, ok := grouped[root]
		if !ok {
			group = &franchise{}
			grouped[root] = group
		}

		group.members = append(group.members, entry)
		group.popularity = max(group.popularity, entry.Popularity)
	}

	franchises := make([]franchise, 0, len(grouped))
	for _, group := range grouped {
		slices.SortFunc(group.members, compareAnchor)
		franchises = append(franchises, *group)
	}

	slices.SortFunc(franchises, func(a, b franchise) int {
		return cmp.Or(cmp.Compare(b.popularity, a.popularity), cmp.Compare(a.members[0].ID, b.members[0].ID))
	})

	return franchises
}

func compareAnchor(a, b media) int {
	return cmp.Or(
		cmp.Compare(rankOf(formatRank, a.Format), rankOf(formatRank, b.Format)),
		cmp.Compare(b.Popularity, a.Popularity),
		cmp.Compare(a.ID, b.ID),
	)
}

func rankOf(ranks map[string]int, key string) int {
	if rank, ok := ranks[key]; ok {
		return rank
	}

	return len(ranks)
}

func buildFandoms(franchises []franchise, limit, charactersPerFandom int) []snapshot.Fandom {
	fandoms := make([]snapshot.Fandom, 0, min(limit, len(franchises)))
	taken := map[string]bool{}

	for _, group := range franchises {
		if len(fandoms) == limit {
			break
		}

		anchor := group.members[0]
		name := titleOf(anchor)
		if taken[strings.ToLower(name)] && anchor.StartDate.Year > 0 {
			name = fmt.Sprintf("%s (%d)", name, anchor.StartDate.Year)
		}
		if name == "" || taken[strings.ToLower(name)] {
			continue
		}
		taken[strings.ToLower(name)] = true

		fandoms = append(fandoms, snapshot.Fandom{
			Name:       name,
			Aliases:    fandomAliases(name, group.members),
			Characters: topCharacters(group.members, charactersPerFandom),
		})
	}

	return fandoms
}

func titleOf(entry media) string {
	return strings.TrimSpace(cmp.Or(entry.Title.English, entry.Title.Romaji, entry.Title.Native))
}

func fandomAliases(name string, members []media) []string {
	anchor := members[0]
	candidates := []string{anchor.Title.English, anchor.Title.Romaji, anchor.Title.Native}
	candidates = append(candidates, anchor.Synonyms...)

	for _, member := range members[1:] {
		if mainFormats[member.Format] {
			candidates = append(candidates, member.Title.English, member.Title.Romaji)
		}
	}

	return distinct(name, candidates, maxFandomAliases)
}

func topCharacters(members []media, limit int) []snapshot.Character {
	byID := map[int]*rankedCharacter{}

	for _, member := range members {
		for _, edge := range member.Characters.Edges {
			name := strings.TrimSpace(edge.Node.Name.Full)
			if name == "" {
				continue
			}

			role := rankOf(roleRank, edge.Role)
			if existing, ok := byID[edge.Node.ID]; ok {
				existing.role = min(existing.role, role)
				continue
			}

			aliases := append([]string{edge.Node.Name.Native}, edge.Node.Name.Alternative...)
			byID[edge.Node.ID] = &rankedCharacter{
				id:         edge.Node.ID,
				role:       role,
				favourites: edge.Node.Favourites,
				character:  snapshot.Character{Name: name, Aliases: distinct(name, aliases, len(aliases))},
			}
		}
	}

	ranked := make([]*rankedCharacter, 0, len(byID))
	for _, character := range byID {
		ranked = append(ranked, character)
	}

	slices.SortFunc(ranked, func(a, b *rankedCharacter) int {
		return cmp.Or(cmp.Compare(a.role, b.role), cmp.Compare(b.favourites, a.favourites), cmp.Compare(a.id, b.id))
	})

	characters := make([]snapshot.Character, 0, min(limit, len(ranked)))
	taken := map[string]bool{}
	for _, character := range ranked {
		if len(characters) == limit {
			break
		}

		key := strings.ToLower(character.character.Name)
		if taken[key] {
			continue
		}
		taken[key] = true

		characters = append(characters, character.character)
	}

	return characters
}

func distinct(name string, candidates []string, limit int) []string {
	out := make([]string, 0, min(limit, len(candidates)))
	taken := map[string]bool{strings.ToLower(name): true}

	for _, candidate := range candidates {
		candidate = strings.TrimSpace(candidate)
		key := strings.ToLower(candidate)
		if candidate == "" || taken[key] {
			continue
		}
		taken[key] = true

		out = append(out, candidate)
		if len(out) == limit {
			break
		}
	}

	return out
}
