package wikidata

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"fanfiction.moe/internal/httpclient"
	"fanfiction.moe/internal/richtext"
)

type (
	commonsValue struct {
		Value string `json:"value"`
	}

	commonsImageInfo struct {
		ThumbURL       string `json:"thumburl"`
		DescriptionURL string `json:"descriptionurl"`
		ExtMetadata    struct {
			Artist           commonsValue `json:"Artist"`
			LicenseShortName commonsValue `json:"LicenseShortName"`
		} `json:"extmetadata"`
	}

	commonsReply struct {
		Query struct {
			Normalized []struct {
				From string `json:"from"`
				To   string `json:"to"`
			} `json:"normalized"`
			Pages []struct {
				Title     string             `json:"title"`
				ImageInfo []commonsImageInfo `json:"imageinfo"`
			} `json:"pages"`
		} `json:"query"`
	}

	commonsFile struct {
		URL       string
		Credit    string
		SourceURL string
	}
)

const (
	commonsURL           = "https://commons.wikimedia.org/w/api.php"
	commonsTitlesPerCall = 50
	commonsFilePath      = "Special:FilePath/"
	commonsFilePrefix    = "File:"
	portraitWidth        = 704
)

func commonsName(value string) (string, error) {
	_, escaped, found := strings.Cut(value, commonsFilePath)
	if !found {
		return "", nil
	}

	name, err := url.PathUnescape(escaped)
	if err != nil {
		return "", fmt.Errorf("read picture name %q: %w", value, err)
	}

	return name, nil
}

func (c *Client) commonsFiles(ctx context.Context, names []string) (map[string]commonsFile, error) {
	files := make(map[string]commonsFile, len(names))
	for chunk := range slices.Chunk(names, commonsTitlesPerCall) {
		reply, err := c.commonsInfo(ctx, chunk)
		if err != nil {
			return nil, err
		}

		maps.Copy(files, reply.files(chunk))
	}

	return files, nil
}

func (c *Client) commonsInfo(ctx context.Context, names []string) (*commonsReply, error) {
	titles := make([]string, 0, len(names))
	for _, name := range names {
		titles = append(titles, commonsFilePrefix+name)
	}

	query := url.Values{
		"action":              {"query"},
		"format":              {"json"},
		"formatversion":       {"2"},
		"prop":                {"imageinfo"},
		"iiprop":              {"url|extmetadata"},
		"iiextmetadatafilter": {"Artist|LicenseShortName"},
		"iiurlwidth":          {strconv.Itoa(portraitWidth)},
		"titles":              {strings.Join(titles, "|")},
	}

	var reply commonsReply
	if err := c.Call(ctx, "picture details", func(ctx context.Context) error {
		resp, err := c.client.Do(ctx, httpclient.Request{
			Method: http.MethodGet,
			URL:    commonsURL + "?" + query.Encode(),
			Header: http.Header{"Accept": []string{"application/json"}, "User-Agent": []string{wikidataAgent}},
		})
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return &httpclient.StatusError{StatusCode: resp.StatusCode, Header: resp.Header}
		}

		if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
			return fmt.Errorf("unreadable picture details: %w", err)
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &reply, nil
}

func (r *commonsReply) files(names []string) map[string]commonsFile {
	renamed := make(map[string]string, len(r.Query.Normalized))
	for _, normalized := range r.Query.Normalized {
		renamed[normalized.From] = normalized.To
	}

	byTitle := make(map[string]commonsImageInfo, len(r.Query.Pages))
	for _, page := range r.Query.Pages {
		if len(page.ImageInfo) > 0 && page.ImageInfo[0].ThumbURL != "" {
			byTitle[page.Title] = page.ImageInfo[0]
		}
	}

	files := make(map[string]commonsFile, len(names))
	for _, name := range names {
		title := commonsFilePrefix + name
		if to, ok := renamed[title]; ok {
			title = to
		}

		info, ok := byTitle[title]
		if !ok {
			continue
		}

		files[name] = commonsFile{URL: info.ThumbURL, Credit: info.credit(), SourceURL: info.DescriptionURL}
	}

	return files
}

func (i commonsImageInfo) credit() string {
	parts := []string{richtext.PlainText(i.ExtMetadata.Artist.Value), richtext.PlainText(i.ExtMetadata.LicenseShortName.Value)}

	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), ", ")
}
