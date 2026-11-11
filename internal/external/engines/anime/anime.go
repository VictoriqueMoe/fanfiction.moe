package anime

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/external/engine"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
	"fanfiction.moe/internal/settings"
)

type (
	Engine struct {
		*anilist

		jikan   *jikan
		client  *httpclient.Client
		listURL string
	}

	animeColumns struct {
		id, title, titleJa, titleEn, members, startDate, status, rating int
	}
)

const (
	animeMediaType = "anime"
	animeListURL   = "https://raw.githubusercontent.com/meesvandongen/anime-dataset/refs/heads/main/data/anime-standalone.csv"
	requestTimeout = time.Minute
	adultRating    = "rx"
)

func New(settingsSvc settings.Service) *Engine {
	return &Engine{client: httpclient.New(requestTimeout), anilist: newAnilist(), jikan: newJikan(settingsSvc), listURL: animeListURL}
}

func (a *Engine) MediaType() string {
	return animeMediaType
}

func (a *Engine) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	entries, err := a.anilist.Fetch(ctx, kind, ids)
	if err != nil {
		return nil, err
	}

	return a.jikan.fillCasts(ctx, kind, ids, entries), nil
}

func (a *Engine) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	fromAnilist, err := a.anilist.FetchCharacters(ctx, ids)
	if err != nil {
		return nil, err
	}

	fromMal, err := a.jikan.characterDetails(ctx, ids)
	if err != nil {
		return nil, err
	}

	return slices.Concat(fromAnilist, fromMal), nil
}

func (a *Engine) List(ctx context.Context) ([]spec.ExternalListing, error) {
	resp, err := a.client.Do(ctx, httpclient.Request{Method: http.MethodGet, URL: a.listURL})
	if err != nil {
		return nil, fmt.Errorf("%w: anime list: %w", engine.ErrUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: anime list answered %d", engine.ErrUnavailable, resp.StatusCode)
	}

	return parseAnimeList(resp.Body)
}

func parseAnimeList(body io.Reader) ([]spec.ExternalListing, error) {
	reader := csv.NewReader(body)
	reader.ReuseRecord = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read the anime list header: %w", err)
	}

	columns, err := animeColumnsOf(header)
	if err != nil {
		return nil, err
	}

	var listings []spec.ExternalListing
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read the anime list: %w", err)
		}

		if listing, ok := columns.listing(record); ok {
			listings = append(listings, listing)
		}
	}

	return listings, nil
}

func animeColumnsOf(header []string) (animeColumns, error) {
	index := make(map[string]int, len(header))
	for i, name := range header {
		index[strings.TrimSpace(name)] = i
	}

	find := func(name string) (int, error) {
		if i, ok := index[name]; ok {
			return i, nil
		}

		return 0, fmt.Errorf("%w: %s", errMissingColumn, name)
	}

	var columns animeColumns
	var err error
	for _, column := range []struct {
		name   string
		target *int
	}{
		{"id", &columns.id},
		{"title", &columns.title},
		{"titleJa", &columns.titleJa},
		{"titleEn", &columns.titleEn},
		{"num_list_users", &columns.members},
		{"start_date", &columns.startDate},
		{"status", &columns.status},
		{"rating", &columns.rating},
	} {
		if *column.target, err = find(column.name); err != nil {
			return animeColumns{}, err
		}
	}

	return columns, nil
}

func (c animeColumns) listing(record []string) (spec.ExternalListing, bool) {
	id := strings.TrimSpace(record[c.id])
	title := strings.TrimSpace(record[c.title])
	if id == "" || title == "" || strings.TrimSpace(record[c.rating]) == adultRating {
		return spec.ExternalListing{}, false
	}

	members, _ := strconv.Atoi(strings.TrimSpace(record[c.members]))
	status := strings.TrimSpace(record[c.status])

	return spec.ExternalListing{
		Kind:       model.ExternalKindAnime,
		ExternalID: id,
		Title:      title,
		TitleEn:    strings.TrimSpace(record[c.titleEn]),
		TitleJa:    strings.TrimSpace(record[c.titleJa]),
		Popularity: members,
		StartYear:  yearOf(record[c.startDate]),
		Airing:     status == "currently_airing" || status == "not_yet_aired",
	}, true
}

func yearOf(date string) int {
	year, _, _ := strings.Cut(strings.TrimSpace(date), "-")
	number, err := strconv.Atoi(year)
	if err != nil {
		return 0
	}

	return number
}
