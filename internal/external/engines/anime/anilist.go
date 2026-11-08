package anime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"fanfiction.moe/internal/external/engines/util"
	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"

	"github.com/yuin/goldmark"
)

type (
	anilistTitle struct {
		Romaji  string `json:"romaji"`
		English string `json:"english"`
		Native  string `json:"native"`
	}

	anilistDate struct {
		Year int `json:"year"`
	}

	anilistNode struct {
		IDMal     *int         `json:"idMal"`
		Type      string       `json:"type"`
		Title     anilistTitle `json:"title"`
		StartDate anilistDate  `json:"startDate"`
	}

	anilistMedia struct {
		anilistNode
		Popularity int      `json:"popularity"`
		Status     string   `json:"status"`
		Synonyms   []string `json:"synonyms"`
		Relations  struct {
			Edges []struct {
				RelationType string      `json:"relationType"`
				Node         anilistNode `json:"node"`
			} `json:"edges"`
		} `json:"relations"`
		Characters anilistCharacters `json:"characters"`
	}

	anilistCharacters struct {
		PageInfo struct {
			HasNextPage bool `json:"hasNextPage"`
		} `json:"pageInfo"`
		Edges []struct {
			Node struct {
				ID   int `json:"id"`
				Name struct {
					Full        string   `json:"full"`
					Native      string   `json:"native"`
					Alternative []string `json:"alternative"`
				} `json:"name"`
			} `json:"node"`
		} `json:"edges"`
	}

	anilistReply struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	anilistPageData struct {
		Page struct {
			Media []anilistMedia `json:"media"`
		} `json:"Page"`
	}

	anilistMediaData struct {
		Media struct {
			Characters anilistCharacters `json:"characters"`
		} `json:"Media"`
	}

	anilistCharacterPage struct {
		Page struct {
			Characters []struct {
				ID          int    `json:"id"`
				Description string `json:"description"`
				Image       struct {
					Large string `json:"large"`
				} `json:"image"`
			} `json:"characters"`
		} `json:"Page"`
	}

	anilist struct {
		*util.Source

		client *httpclient.Client
	}
)

const (
	anilistURL      = "https://graphql.anilist.co"
	anilistSource   = "anilist"
	anilistTimeout  = time.Minute
	requestGap      = 3 * time.Second
	characterFields = `pageInfo { hasNextPage } edges { node { id name { full native alternative } } }`
	fetchQuery      = `query ($ids: [Int], $type: MediaType) {
  Page(perPage: 50) {
    media(idMal_in: $ids, type: $type, isAdult: false) {
      idMal type popularity status
      startDate { year }
      title { romaji english native }
      synonyms
      relations { edges { relationType node { idMal type title { romaji english native } startDate { year } } } }
      characters(perPage: 50, sort: [ROLE, RELEVANCE, ID]) { ` + characterFields + ` }
    }
  }
}`
	charactersQuery = `query ($id: Int, $type: MediaType, $page: Int) {
  Media(idMal: $id, type: $type) {
    characters(page: $page, perPage: 50, sort: [ROLE, RELEVANCE, ID]) { ` + characterFields + ` }
  }
}`
	characterDetailsQuery = `query ($ids: [Int]) {
  Page(perPage: 50) {
    characters(id_in: $ids) { id description image { large } }
  }
}`
	defaultImage = "/default.jpg"
)

var (
	spoiler  = regexp.MustCompile(`~![\s\S]*?!~`)
	markdown = goldmark.New()

	parentRelations = []string{"SOURCE", "PREQUEL"}

	franchiseRelations = []string{"SOURCE", "ADAPTATION", "ALTERNATIVE", "PREQUEL", "SEQUEL", "SIDE_STORY", "SUMMARY", "COMPILATION", "CONTAINS"}
)

func newAnilist() *anilist {
	return &anilist{Source: util.NewSource(anilistSource, requestGap), client: httpclient.New(anilistTimeout)}
}

func positiveNumbers(ids []string) []int {
	numbers := make([]int, 0, len(ids))
	for _, id := range ids {
		if number, err := strconv.Atoi(id); err == nil && number > 0 {
			numbers = append(numbers, number)
		}
	}

	return numbers
}

func (a *anilist) FetchCharacters(ctx context.Context, ids []string) ([]spec.ExternalCharacterDetails, error) {
	numbers := positiveNumbers(ids)
	if len(numbers) == 0 {
		return nil, nil
	}

	var page anilistCharacterPage
	if err := a.query(ctx, "character details", characterDetailsQuery, map[string]any{"ids": numbers}, &page); err != nil {
		return nil, err
	}

	details := make([]spec.ExternalCharacterDetails, 0, len(page.Page.Characters))
	for _, character := range page.Page.Characters {
		var about bytes.Buffer
		if err := markdown.Convert([]byte(strings.TrimSpace(spoiler.ReplaceAllString(character.Description, ""))), &about); err != nil {
			return nil, fmt.Errorf("render the description of character %d: %w", character.ID, err)
		}

		image := character.Image.Large
		if strings.HasSuffix(image, defaultImage) {
			image = ""
		}

		details = append(details, spec.ExternalCharacterDetails{SourceID: strconv.Itoa(character.ID), About: about.String(), ImageURL: image})
	}

	return details, nil
}

func (a *anilist) Fetch(ctx context.Context, kind model.ExternalKind, ids []string) ([]spec.ExternalEntry, error) {
	numbers := positiveNumbers(ids)
	if len(numbers) == 0 {
		return nil, nil
	}

	mediaType := strings.ToUpper(string(kind))

	var page anilistPageData
	if err := a.query(ctx, "titles", fetchQuery, map[string]any{"ids": numbers, "type": mediaType}, &page); err != nil {
		return nil, err
	}

	media := page.Page.Media
	for i := range media {
		if err := a.restOfCast(ctx, mediaType, &media[i]); err != nil {
			return nil, err
		}
	}

	return toEntries(media), nil
}

func (a *anilist) restOfCast(ctx context.Context, mediaType string, item *anilistMedia) error {
	if item.IDMal == nil {
		return nil
	}

	for page := 2; item.Characters.PageInfo.HasNextPage; page++ {
		var more anilistMediaData
		if err := a.query(ctx, "characters", charactersQuery, map[string]any{"id": *item.IDMal, "type": mediaType, "page": page}, &more); err != nil {
			return err
		}

		item.Characters.PageInfo = more.Media.Characters.PageInfo
		if len(more.Media.Characters.Edges) == 0 {
			return nil
		}
		item.Characters.Edges = append(item.Characters.Edges, more.Media.Characters.Edges...)
	}

	return nil
}

func (a *anilist) query(ctx context.Context, name string, query string, variables map[string]any, data any) error {
	return a.Call(ctx, name, func(ctx context.Context) error {
		var reply anilistReply
		if err := a.client.JSON(ctx, httpclient.Request{
			Method: http.MethodPost,
			URL:    anilistURL,
			Header: http.Header{"Accept": []string{"application/json"}},
			JSON:   map[string]any{"query": query, "variables": variables},
		}, &reply); err != nil {
			return err
		}

		if len(reply.Errors) > 0 {
			return fmt.Errorf("answered with an error: %s", reply.Errors[0].Message)
		}

		if err := json.Unmarshal(reply.Data, data); err != nil {
			return fmt.Errorf("unreadable answer: %w", err)
		}

		return nil
	})
}

func toListing(node anilistNode) (spec.ExternalListing, bool) {
	if node.IDMal == nil || *node.IDMal <= 0 {
		return spec.ExternalListing{}, false
	}

	kind, known := model.ParseExternalKind(strings.ToLower(node.Type))
	if !known {
		return spec.ExternalListing{}, false
	}

	title := strings.TrimSpace(node.Title.Romaji)
	if title == "" {
		title = strings.TrimSpace(node.Title.English)
	}
	if title == "" {
		return spec.ExternalListing{}, false
	}

	return spec.ExternalListing{
		ExternalRef: model.ExternalRef{Kind: kind, ExternalID: strconv.Itoa(*node.IDMal)},
		Title:       title,
		TitleEn:     strings.TrimSpace(node.Title.English),
		TitleJa:     strings.TrimSpace(node.Title.Native),
		StartYear:   node.StartDate.Year,
	}, true
}

func toEntries(media []anilistMedia) []spec.ExternalEntry {
	entries := make([]spec.ExternalEntry, 0, len(media))
	for _, item := range media {
		listing, ok := toListing(item.anilistNode)
		if !ok {
			continue
		}

		listing.Popularity = item.Popularity
		listing.Airing = item.Status == "RELEASING" || item.Status == "NOT_YET_RELEASED"

		entries = append(entries, spec.ExternalEntry{
			ExternalListing: listing,
			Synonyms:        item.Synonyms,
			Parent:          parentOf(item),
			Related:         franchiseOf(item),
			Characters:      charactersOf(item),
		})
	}

	return entries
}

func parentOf(item anilistMedia) *spec.ExternalListing {
	for _, relation := range parentRelations {
		for _, edge := range item.Relations.Edges {
			if edge.RelationType != relation {
				continue
			}

			if parent, ok := toListing(edge.Node); ok {
				return &parent
			}
		}
	}

	return nil
}

func franchiseOf(item anilistMedia) []spec.ExternalListing {
	var related []spec.ExternalListing
	seen := map[model.ExternalRef]bool{}

	for _, edge := range item.Relations.Edges {
		if !slices.Contains(franchiseRelations, edge.RelationType) {
			continue
		}

		listing, ok := toListing(edge.Node)
		if !ok || seen[listing.ExternalRef] {
			continue
		}

		seen[listing.ExternalRef] = true
		related = append(related, listing)
	}

	return related
}

func charactersOf(item anilistMedia) []spec.ExternalCharacter {
	characters := make([]spec.ExternalCharacter, 0, len(item.Characters.Edges))
	for _, edge := range item.Characters.Edges {
		name := strings.Join(strings.Fields(edge.Node.Name.Full), " ")
		if name == "" {
			continue
		}

		aliases := make([]string, 0, len(edge.Node.Name.Alternative)+1)
		for _, alias := range append([]string{edge.Node.Name.Native}, edge.Node.Name.Alternative...) {
			if alias = strings.Join(strings.Fields(alias), " "); alias != "" && !strings.EqualFold(alias, name) {
				aliases = append(aliases, alias)
			}
		}

		characters = append(characters, spec.ExternalCharacter{
			Source:   anilistSource,
			SourceID: strconv.Itoa(edge.Node.ID),
			Name:     name,
			Aliases:  aliases,
		})
	}

	return characters
}
