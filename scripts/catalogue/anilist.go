package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"fanfiction.moe/internal/httpclient"
)

type (
	anilist struct {
		client *httpclient.Client
		delay  time.Duration
	}

	media struct {
		ID         int    `json:"id"`
		Type       string `json:"type"`
		Format     string `json:"format"`
		Popularity int    `json:"popularity"`
		StartDate  struct {
			Year int `json:"year"`
		} `json:"startDate"`
		Title struct {
			Romaji  string `json:"romaji"`
			English string `json:"english"`
			Native  string `json:"native"`
		} `json:"title"`
		Synonyms  []string `json:"synonyms"`
		Relations struct {
			Edges []struct {
				RelationType string `json:"relationType"`
				Node         struct {
					ID int `json:"id"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"relations"`
		Characters struct {
			Edges []struct {
				Role string `json:"role"`
				Node struct {
					ID         int `json:"id"`
					Favourites int `json:"favourites"`
					Name       struct {
						Full        string   `json:"full"`
						Native      string   `json:"native"`
						Alternative []string `json:"alternative"`
					} `json:"name"`
				} `json:"node"`
			} `json:"edges"`
		} `json:"characters"`
	}

	mediaPage struct {
		Data struct {
			Page struct {
				PageInfo struct {
					HasNextPage bool `json:"hasNextPage"`
				} `json:"pageInfo"`
				Media []media `json:"media"`
			} `json:"Page"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
)

const (
	anilistURL   = "https://graphql.anilist.co"
	pageSize     = 50
	maxAttempts  = 5
	defaultRetry = time.Minute
	mediaQuery   = `query ($page: Int, $type: MediaType) {
  Page(page: $page, perPage: 50) {
    pageInfo { hasNextPage }
    media(type: $type, sort: POPULARITY_DESC, isAdult: false) {
      id type format popularity
      startDate { year }
      title { romaji english native }
      synonyms
      relations { edges { relationType node { id } } }
      characters(perPage: 25, sort: [ROLE, RELEVANCE, ID]) {
        edges { role node { id favourites name { full native alternative } } }
      }
    }
  }
}`
)

func (a *anilist) fetch(ctx context.Context, mediaType string, limit int) ([]media, error) {
	var all []media

	for page := 1; len(all) < limit; page++ {
		result, err := a.page(ctx, mediaType, page)
		if err != nil {
			return nil, err
		}

		all = append(all, result.Data.Page.Media...)
		fmt.Printf("%s: %d entries\n", mediaType, len(all))

		if !result.Data.Page.PageInfo.HasNextPage {
			break
		}

		time.Sleep(a.delay)
	}

	return all[:min(len(all), limit)], nil
}

func (a *anilist) page(ctx context.Context, mediaType string, page int) (*mediaPage, error) {
	request := httpclient.Request{
		Method: http.MethodPost,
		URL:    anilistURL,
		Header: http.Header{"Accept": []string{"application/json"}},
		JSON: map[string]any{
			"query":     mediaQuery,
			"variables": map[string]any{"page": page, "type": mediaType},
		},
		MaxBodyBytes: 32 << 20,
	}

	for attempt := 1; ; attempt++ {
		var result mediaPage
		err := a.client.JSON(ctx, request, &result)

		statusErr, limited := errors.AsType[*httpclient.StatusError](err)
		if limited && statusErr.StatusCode == http.StatusTooManyRequests && attempt < maxAttempts {
			wait := retryAfter(statusErr.Header)
			fmt.Printf("rate limited, waiting %s\n", wait)
			time.Sleep(wait)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s page %d: %w", mediaType, page, err)
		}
		if len(result.Errors) > 0 {
			return nil, fmt.Errorf("%s page %d: %s", mediaType, page, result.Errors[0].Message)
		}

		return &result, nil
	}
}

func retryAfter(header http.Header) time.Duration {
	seconds, err := strconv.Atoi(header.Get("Retry-After"))
	if err != nil || seconds <= 0 {
		return defaultRetry
	}

	return time.Duration(seconds+1) * time.Second
}
