-- +goose Up
CREATE TABLE external_popularity_ranks (
    kind TEXT NOT NULL,
    popularity INTEGER NOT NULL,
    list_rank REAL NOT NULL,
    PRIMARY KEY (kind, popularity)
);

INSERT INTO external_popularity_ranks (kind, popularity, list_rank)
SELECT DISTINCT kind, popularity, percent_rank() OVER (PARTITION BY kind ORDER BY popularity)
FROM external_titles
WHERE from_list;

-- +goose Down
DROP TABLE external_popularity_ranks;
