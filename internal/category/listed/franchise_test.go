package listed

import (
	"slices"
	"testing"

	"fanfiction.moe/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func film(id string, parent *model.ExternalTitle, hasCast bool, related ...*model.ExternalTitle) *model.ExternalTitle {
	title := &model.ExternalTitle{ExternalRef: model.ExternalRef{Kind: model.ExternalKindFilm, ExternalID: id}, Title: id}
	if hasCast {
		title.CastKeys = []string{"wikidata:" + id}
	}

	if parent != nil {
		title.Parent = &parent.ExternalRef
	}

	for _, other := range related {
		title.Related = append(title.Related, other.ExternalRef)
	}

	return title
}

func groupNames(groups [][]*model.ExternalTitle) [][]string {
	out := make([][]string, 0, len(groups))
	for _, members := range groups {
		names := make([]string, 0, len(members))
		for _, member := range members {
			names = append(names, member.Title)
		}
		out = append(out, names)
	}

	return out
}

func TestGroupFranchise_KeepsTwoSeriesApartAcrossAFilmInBoth(t *testing.T) {
	// given the MCU and the X-Men films, joined only by Deadpool & Wolverine, whose main series is the MCU
	mcu := film("MCU", nil, true)
	xmen := film("X-Men series", nil, true)
	avengers := film("The Avengers", mcu, true, mcu)
	xmenFilm := film("X-Men", xmen, true, xmen)
	crossover := film("Deadpool & Wolverine", mcu, true, mcu, xmen)

	// when
	groups := groupFranchise([]*model.ExternalTitle{mcu, avengers, crossover, xmen, xmenFilm})

	// then the crossover goes with its main series and the X-Men stay apart
	assert.Equal(t, [][]string{{"MCU", "The Avengers", "Deadpool & Wolverine"}, {"X-Men series", "X-Men"}}, groupNames(groups))
}

func TestGroupFranchise_FoldsASeriesWithNoCastIntoTheSeriesItTouchesMost(t *testing.T) {
	// given a trilogy with no cast of its own, whose films all chose the X-Men series as their main series
	xmen := film("X-Men series", nil, true)
	trilogy := film("X-Men original trilogy", nil, false)
	first := film("X-Men", xmen, true, xmen, trilogy)
	second := film("X2", xmen, true, xmen, trilogy)

	// when
	groups := groupFranchise([]*model.ExternalTitle{xmen, trilogy, first, second})

	// then the trilogy is not left as a fandom of its own
	require.Len(t, groups, 1)
	assert.Len(t, groups[0], 4)
}

func TestGroupFranchise_FoldsASeriesWhoseWholeCastIsInAnotherSeries(t *testing.T) {
	// given a saga whose cast all appears in the MCU's films, and whose films chose the MCU as their main series
	mcu := film("MCU", nil, true)
	avengers := film("The Avengers", mcu, true, mcu)
	saga := film("The Infinity Saga", nil, false)
	saga.CastKeys = append(slices.Clone(mcu.CastKeys), avengers.CastKeys...)
	endgame := film("Avengers: Endgame", mcu, true, mcu, saga)

	// when
	groups := groupFranchise([]*model.ExternalTitle{mcu, avengers, saga, endgame})

	// then the saga brings no characters of its own, so it stays with the MCU
	require.Len(t, groups, 1)
	assert.Len(t, groups[0], 4)
}

func TestGroupFranchise_KeepsASeriesWithItsOwnCastApart(t *testing.T) {
	// given a crossover game whose main series is Zelda, also in the Warriors series, which has a cast
	zelda := film("Zelda", nil, true)
	warriors := film("Warriors", nil, true)
	warriorsGame := film("Dynasty Warriors", warriors, true, warriors)
	hyrule := film("Hyrule Warriors", zelda, true, zelda, warriors)

	// when
	groups := groupFranchise([]*model.ExternalTitle{zelda, hyrule, warriors, warriorsGame})

	// then
	assert.Equal(t, [][]string{{"Zelda", "Hyrule Warriors"}, {"Warriors", "Dynasty Warriors"}}, groupNames(groups))
}

func TestGroupFranchise_FollowsEveryAnimeRelation(t *testing.T) {
	// given a manga, its anime seasons, and a film with no parent tied to the second season
	anime := func(kind model.ExternalKind, id string, parent *model.ExternalRef, related ...model.ExternalRef) *model.ExternalTitle {
		return &model.ExternalTitle{ExternalRef: model.ExternalRef{Kind: kind, ExternalID: id}, Title: id, Parent: parent, Related: related, CastKeys: []string{"anilist:" + id}}
	}
	manga := anime(model.ExternalKindManga, "manga", nil)
	one := anime(model.ExternalKindAnime, "season 1", &manga.ExternalRef, manga.ExternalRef)
	two := anime(model.ExternalKindAnime, "season 2", &one.ExternalRef, one.ExternalRef)
	movie := anime(model.ExternalKindAnime, "movie", nil, two.ExternalRef)

	// when
	groups := groupFranchise([]*model.ExternalTitle{manga, one, two, movie})

	// then
	require.Len(t, groups, 1)
	assert.Len(t, groups[0], 4)
}
