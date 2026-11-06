package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"fanfiction.moe/internal/catalogue/snapshot"
	"fanfiction.moe/internal/httpclient"
)

const (
	requestTimeout = time.Minute
	animeMediaType = "anime"
	anilistSource  = "AniList (anilist.co)"
)

func main() {
	animeEntries := flag.Int("anime", 10000, "anime entries to fetch, most popular first")
	mangaEntries := flag.Int("manga", 6000, "manga entries to fetch, most popular first")
	fandoms := flag.Int("fandoms", 5000, "franchises to keep")
	characters := flag.Int("characters", 25, "characters to keep per franchise")
	version := flag.Int("version", 1, "snapshot version; raise it to make existing sites seed again")
	delay := flag.Duration("delay", 2100*time.Millisecond, "pause between requests")
	out := flag.String("out", "internal/catalogue/data/anime.json.gz", "where to write the snapshot")
	flag.Parse()

	if err := run(context.Background(), *animeEntries, *mangaEntries, *fandoms, *characters, *version, *delay, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, animeEntries, mangaEntries, fandoms, characters, version int, delay time.Duration, out string) error {
	source := &anilist{client: httpclient.New(requestTimeout), delay: delay}

	anime, err := source.fetch(ctx, "ANIME", animeEntries)
	if err != nil {
		return err
	}

	manga, err := source.fetch(ctx, "MANGA", mangaEntries)
	if err != nil {
		return err
	}

	built := snapshot.Snapshot{
		MediaType: animeMediaType,
		Version:   version,
		Source:    anilistSource,
		Fandoms:   buildFandoms(groupFranchises(append(anime, manga...)), fandoms, characters),
	}

	if err := write(out, built); err != nil {
		return err
	}

	fmt.Printf("wrote %d fandoms to %s\n", len(built.Fandoms), out)

	return nil
}

func write(out string, built snapshot.Snapshot) error {
	file, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("create %s: %w", out, err)
	}
	defer file.Close()

	compressed, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return fmt.Errorf("compress %s: %w", out, err)
	}

	if err := json.NewEncoder(compressed).Encode(built); err != nil {
		return fmt.Errorf("write %s: %w", out, err)
	}

	if err := compressed.Close(); err != nil {
		return fmt.Errorf("finish %s: %w", out, err)
	}

	return nil
}
