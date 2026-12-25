-- +goose Up
UPDATE users
SET social_twitter = substring(btrim(social_twitter) FROM '(?i)^(?:https?://)?(?:www\.|mobile\.|m\.)?(?:x|twitter)\.com/@?([a-z0-9_]{1,15})/?(?:[?#].*)?$')
WHERE btrim(social_twitter) ~* '^(?:https?://)?(?:www\.|mobile\.|m\.)?(?:x|twitter)\.com/@?(?!(?:compose|explore|hashtag|home|i|intent|jobs|login|messages|notifications|search|settings|share|signup|tos)/?(?:[?#]|$))[a-z0-9_]{1,15}/?(?:[?#].*)?$';

UPDATE users
SET social_tumblr = substring(btrim(social_tumblr) FROM '(?i)^(?:https?://)?(?:www\.)?tumblr\.com/(?:blog/view/|blog/|@)?([a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?)/?(?:[?#].*)?$')
WHERE btrim(social_tumblr) ~* '^(?:https?://)?(?:www\.)?tumblr\.com/(?:blog/view/|blog/|@)?(?!(?:about|assets|blog|communities|dashboard|explore|followers|following|help|inbox|join|likes|login|new|policy|privacy|register|search|settings|static|tagged|view|www)/?(?:[?#]|$))[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?/?(?:[?#].*)?$';

UPDATE users
SET social_tumblr = substring(btrim(social_tumblr) FROM '(?i)^(?:https?://)?(?:www\.)?([a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?)\.tumblr\.com/?(?:[?#].*)?$')
WHERE btrim(social_tumblr) ~* '^(?:https?://)?(?:www\.)?(?!(?:about|assets|blog|communities|dashboard|explore|followers|following|help|inbox|join|likes|login|new|policy|privacy|register|search|settings|static|tagged|view|www|at)\.)[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?\.tumblr\.com/?(?:[?#].*)?$';

UPDATE users
SET social_github = substring(btrim(social_github) FROM '(?i)^(?:https?://)?(?:www\.)?github\.com/@?([a-z0-9][a-z0-9_-]{0,38})/?(?:[?#].*)?$')
WHERE btrim(social_github) ~* '^(?:https?://)?(?:www\.)?github\.com/@?(?!(?:about|apps|collections|enterprise|explore|features|issues|login|marketplace|notifications|orgs|pricing|pulls|search|settings|signup|sponsors|topics|trending|stars|users)/?(?:[?#]|$))[a-z0-9][a-z0-9_-]{0,38}/?(?:[?#].*)?$';

UPDATE users
SET social_bluesky = substring(btrim(social_bluesky) FROM '(?i)^(?:https?://)?(?:www\.)?bsky\.app/profile/@?((?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z][a-z0-9-]*[a-z0-9])/?(?:[?#].*)?$')
WHERE btrim(social_bluesky) ~* '^(?:https?://)?(?:www\.)?bsky\.app/profile/@?(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z][a-z0-9-]*[a-z0-9]/?(?:[?#].*)?$';

-- +goose Down
SELECT 1;
