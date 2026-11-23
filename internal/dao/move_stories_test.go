package dao_test

import (
	"context"
	"testing"

	"fanfiction.moe/internal/dao/daotest"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func storyCategoryIDs(story *model.Fanfic) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(story.Relations.Categories))
	for _, category := range story.Relations.Categories {
		out = append(out, category.ID)
	}

	return out
}

func storyCharacterNames(story *model.Fanfic) map[uuid.UUID]string {
	out := make(map[uuid.UUID]string, len(story.Relations.Characters))
	for _, character := range story.Relations.Characters {
		out[character.ID] = character.Name
	}

	return out
}

func TestWranglingRepository_MoveStoriesTakesOnlyTheChosenStoriesAndSwapsTheirCharacters(t *testing.T) {
	// given a writer's two stories filed in the wrong fandom, beside another writer's story that belongs there
	w := newStoryWorld(t)
	ctx := context.Background()
	other := daotest.CreateUser(t, w.repos)
	target := daotest.CreateCategory(t, w.repos, w.author, "Gosick (anime)")
	official := daotest.CreateCharacter(t, w.repos, target, w.author, "Victorique")
	avrilThere := daotest.CreateCharacter(t, w.repos, target, w.author, "Avril Bradley")
	first := w.story(t, "Moving one", paired(w.victorique, w.kazuya))
	second := w.story(t, "Moving two", func(s *spec.NewFanfic) {
		s.Relations.Characters = single(w.victorique, w.grevil, w.avril)
	})
	staying := daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(other.ID, "Staying", spec.FanficRelations{
		CategoryIDs: []uuid.UUID{w.category},
		Characters:  single(w.kazuya, w.avril),
	}))

	// when Victorique is matched to the official one and everyone else is brought over
	moved, err := w.repos.Wrangling.MoveStories(ctx, spec.StoryMove{
		ActorID:   w.author,
		SourceID:  w.category,
		TargetID:  target,
		FanficIDs: []uuid.UUID{first, second},
		Characters: []spec.CharacterChoice{
			{SourceID: w.victorique, TargetID: official},
			{SourceID: w.kazuya},
			{SourceID: w.grevil},
			{SourceID: w.avril},
		},
	})

	// then only the chosen stories move, and their writers can be told
	require.NoError(t, err)
	movedIDs := make([]uuid.UUID, 0, len(moved))
	for _, story := range moved {
		movedIDs = append(movedIDs, story.FanficID)
	}
	assert.ElementsMatch(t, []uuid.UUID{first, second}, movedIDs)

	firstStory, err := w.repos.Fanfic.GetByID(ctx, first)
	require.NoError(t, err)
	secondStory, err := w.repos.Fanfic.GetByID(ctx, second)
	require.NoError(t, err)
	stayingStory, err := w.repos.Fanfic.GetByID(ctx, staying)
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{target}, storyCategoryIDs(firstStory))
	assert.Equal(t, []uuid.UUID{target}, storyCategoryIDs(secondStory))
	assert.Equal(t, []uuid.UUID{w.category}, storyCategoryIDs(stayingStory))

	// and the matched Victorique replaces the typed one, who is folded in as another name
	assert.Contains(t, storyCharacterNames(firstStory), official)
	assert.Contains(t, storyCharacterNames(secondStory), official)
	typed, err := w.repos.Character.GetByID(ctx, w.victorique)
	require.NoError(t, err)
	require.NotNil(t, typed.MergedInto)
	assert.Equal(t, official, *typed.MergedInto)
	aliases, err := w.repos.Character.Aliases(ctx, []uuid.UUID{official})
	require.NoError(t, err)
	assert.Contains(t, aliases[official], "Victorique de Blois")

	// and Kazuya, still in the other writer's story, gets a copy in the new fandom that keeps the pairing
	require.Len(t, firstStory.Relations.Pairings, 1)
	var kazuyaCopy uuid.UUID
	for id, name := range storyCharacterNames(firstStory) {
		if name == "Kazuya Kujou" {
			kazuyaCopy = id
		}
	}
	require.NotEqual(t, uuid.Nil, kazuyaCopy)
	assert.NotEqual(t, w.kazuya, kazuyaCopy)
	assert.ElementsMatch(t, []uuid.UUID{official, kazuyaCopy}, firstStory.Relations.Pairings[0].CharacterIDs)
	assert.Contains(t, storyCharacterNames(stayingStory), w.kazuya)

	// and Grevil, in no other story, moves over himself, while Avril joins the Avril already there
	grevil, err := w.repos.Character.GetByID(ctx, w.grevil)
	require.NoError(t, err)
	require.NotNil(t, grevil.CategoryID)
	assert.Equal(t, target, *grevil.CategoryID)
	assert.Contains(t, storyCharacterNames(secondStory), w.grevil)
	assert.Contains(t, storyCharacterNames(secondStory), avrilThere)
	assert.Contains(t, storyCharacterNames(stayingStory), w.avril)
}

func TestCharacterDAO_ListLikelyMatchesPutsTheOfficialNameFirstForAWritersSpelling(t *testing.T) {
	// given NinthFeather's spellings in one fandom and TVmaze's names in another
	repos := daotest.NewRepos(t)
	ctx := context.Background()
	writer := daotest.CreateUser(t, repos)
	game := daotest.CreateCategory(t, repos, writer.ID, "M*A*S*H game")
	show := daotest.CreateCategory(t, repos, writer.ID, "M*A*S*H show")
	pairs := map[string]string{
		`Benjamin Franklin "Hawkeye" Pierce`: `Captain Benjamin Franklin "Hawkeye" Pierce`,
		"Father Francis Mulcahey":            "Father John Patrick Francis Mulcahy",
		"Frank Burns":                        "Major Franklin Delano Marion Burns",
		`Margaret "Hot Lips" Houlihan`:       `Major Margaret J. "Hot Lips" Houlihan`,
		"Maxwell Klinger":                    "Corporal / Sergeant Maxwell Q. Klinger",
		"Radar O'Reilly":                     `Corporal Walter Eugene "Radar" O'Reilly`,
		`"Trapper" John McIntyre`:            `Captain John Francis Xavier "Trapper" McIntyre`,
	}
	daotest.CreateCharacter(t, repos, show, writer.ID, "Captain B. J. Hunnicutt")
	daotest.CreateCharacter(t, repos, show, writer.ID, "Colonel Sherman T. Potter")
	typed := make([]uuid.UUID, 0, len(pairs))
	want := map[uuid.UUID]uuid.UUID{}
	for spelling, name := range pairs {
		source := daotest.CreateCharacter(t, repos, game, writer.ID, spelling)
		typed = append(typed, source)
		want[source] = daotest.CreateCharacter(t, repos, show, writer.ID, name)
	}

	// when
	likely, err := repos.Character.ListLikelyMatches(ctx, spec.LikelyMatches{CharacterIDs: typed, CategoryID: show})

	// then each spelling's official character comes first
	require.NoError(t, err)
	for source, official := range want {
		require.NotEmpty(t, likely[source])
		assert.Equal(t, official, likely[source][0])
	}
}

func TestFanficDAO_WranglingStoriesFilterByWriterAndChooseByID(t *testing.T) {
	// given two writers in one fandom
	w := newStoryWorld(t)
	ctx := context.Background()
	other := daotest.CreateUser(t, w.repos)
	mine := w.story(t, "Mine", func(s *spec.NewFanfic) {
		s.Relations.Characters = single(w.victorique)
	})
	theirs := daotest.CreateFanfic(t, w.repos, daotest.PublishedFanfic(other.ID, "Theirs", spec.FanficRelations{CategoryIDs: []uuid.UUID{w.category}}))
	writer, err := w.repos.User.GetByID(ctx, w.author)
	require.NoError(t, err)

	// when
	all, total, allErr := w.repos.Fanfic.ListWranglingStories(ctx, spec.WranglingStoryQuery{CategoryID: w.category, Limit: 20})
	onlyMine, mineTotal, mineErr := w.repos.Fanfic.ListWranglingStories(ctx, spec.WranglingStoryQuery{CategoryID: w.category, Author: writer.Username, Limit: 20})
	chosen, chosenErr := w.repos.Fanfic.ListWranglingStoryIDs(ctx, spec.StorySelection{CategoryID: w.category, FanficIDs: []uuid.UUID{theirs, uuid.New()}})
	everyMine, everyErr := w.repos.Fanfic.ListWranglingStoryIDs(ctx, spec.StorySelection{CategoryID: w.category, Author: writer.Username})

	// then
	require.NoError(t, allErr)
	require.NoError(t, mineErr)
	require.NoError(t, chosenErr)
	require.NoError(t, everyErr)
	assert.Equal(t, 2, total)
	assert.Len(t, all, 2)
	assert.Equal(t, 1, mineTotal)
	require.Len(t, onlyMine, 1)
	assert.Equal(t, mine, onlyMine[0].ID)
	assert.Equal(t, []string{"Victorique de Blois"}, onlyMine[0].CharacterNames)
	assert.Equal(t, []uuid.UUID{theirs}, chosen)
	assert.Equal(t, []uuid.UUID{mine}, everyMine)
}
