package engines

import (
	"strings"
	"testing"

	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAnimeList_ReadsTitlesAndLeavesOutAdultOnes(t *testing.T) {
	// given
	csv := strings.Join([]string{
		"id,title,titleJa,titleEn,image,mean,rank,num_list_users,num_scoring_users,num_episodes,start_date,end_date,media_type,status,rating,average_episode_duration,genres,studios",
		`16498,Shingeki no Kyojin,進撃の巨人,Attack on Titan,x,8.5,1,4000000,1,25,2013-04-07,2013-09-29,tv,finished_airing,r,24,"Action",Wit`,
		`99999,Adult Title,,,x,5,1,10,1,1,2020-01,,ova,finished_airing,rx,24,"",x`,
		`60000,The One Piece,,,x,0,1,500,0,0,2027-02,,tv,not_yet_aired,pg_13,0,"",x`,
	}, "\n")

	// when
	got, err := parseAnimeList(strings.NewReader(csv))

	// then
	require.NoError(t, err)
	assert.Equal(t, []spec.ExternalListing{
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "16498"}, Title: "Shingeki no Kyojin", TitleEn: "Attack on Titan", TitleJa: "進撃の巨人", Popularity: 4000000, StartYear: 2013},
		{ExternalRef: model.ExternalRef{Kind: model.ExternalKindAnime, ExternalID: "60000"}, Title: "The One Piece", Popularity: 500, StartYear: 2027, Airing: true},
	}, got)
}

func TestParseAnimeList_RefusesAListWithoutTheColumnsItNeeds(t *testing.T) {
	// given
	csv := "id,title\n1,Something"

	// when
	_, err := parseAnimeList(strings.NewReader(csv))

	// then
	assert.ErrorIs(t, err, errMissingColumn)
}
