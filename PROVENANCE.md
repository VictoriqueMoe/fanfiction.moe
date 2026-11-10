# Provenance

When I started coding, AI was not a thing (yes, I am old); in recent years, AI in code has become more and more common. The main issue with this is inexperienced/juniors using it to create complex things without understanding anything it produces, at worse, creating a serious security vulnerability and crashes.

I feel that because of this, it is important to be fully transparent about how AI is used in repos, documentation, code and design. If many of you know me, i have always been very against using AI in code, there are reasons for this, but mostly personal, I enjoy coding, and i am rather protective of my codebase (anyone who has raised a PR on my projects knows that :D ).

This document is meant to be transparent about how AI is used in this repository and what it is used for.

The td;dr is: All code is written by hand, every line †, the documentation is written by hand, and proofread and reworded by AI.

† The classes of file I do not type out are the generated ones. There are three, all committed, all carrying a `Code generated ... DO NOT EDIT.` header, and none involving AI at any point:

- The test mocks. The `*_mock.go` files are produced by [mockery](https://github.com/vektra/mockery) from the interface definitions in `.mockery.yml`.
- The database access code. `internal/dao/sqlcgen/*.go` is produced by [sqlc](https://sqlc.dev) from the `.sql` query files in `internal/dao/queries` together with the goose migrations in `internal/db/migrations`, which sqlc uses as the schema to type-check every query against.
- The per-entity query sets and their bindings. `internal/dao/queries/gen/*.sql` and `internal/dao/*_bind_gen.go` are expanded from the templates in `internal/dao/queries` by the small generator in `internal/dao/queries/expand`. That step exists because sqlc requires a literal table name, and the generic DAOs are parameterised by table so that the comment, like, view and owned shapes can share one implementation each.

All three are deterministic code generation from inputs written by hand, in the same category as a compiler or a protobuf generator. Both generators are pinned in the `go.mod` tool block and run from `./scripts/regen_mocks.sh` and `./scripts/regen_sqlc.sh`; CI reruns them and fails the build if the committed output does not match its inputs.

Every single line of all the documents from the readme to the architecture document is 100% read by myself and approved (with some minor changes I made).

I feel this is important to do, because if you feed my code through an AI tool, it thinks it is heavily AI assisted purely because of complexity, and that is both insulting and unfair to me as a developer.

## Authorship

The source is written by hand. No generative AI and no AI coding assistant is used to produce source code for this project *. Every Go package, React component, SQL migration, test and configuration file was written directly by the author, and the architecture, the layering decisions behind it, the test suites, the security design and the ongoing maintenance are the author's own work.

The one exception is the prose documentation, which is set out under "Documentation and commit messages" below. It covers Markdown files only and no source file of any kind.

Outside contributions arrive as pull requests and are attributed in the git history.

\* The exception to this is the IDE built-in autocompletion tool that I do use, I would probably accept about 20-30% of the suggestions it gives me, for basic things like variable names and function names and for loops.

## Documentation and commit messages

This section sets out every place in the repository where an AI tool has been involved. None of them is source code.

`README.md`, `docs/ARCHITECTURE.md` and this file were written by hand and have since been proofread, condensed and reorganised with AI assistance as English is not my first... or 2nd or even 3rd language (muse spark 1.3), and in places extended with prose describing code that already existed. What those documents describe, and every decision recorded in them, is the author's; the assistance acted on the writing after the fact and never on the thing being written about. The documentation is the only part of this repository produced this way.

Some commit messages were produced by IntelliJ IDEA's commit-message generation, which summarises an already-staged diff. It runs on the message text after the code is written and describes changes that already exist, so it says nothing about how the code itself was produced.

## Timeline

Development began in a locally hosted git and has been continuous since. This GitHub repository's own history opens later: commit `e8f2741`, dated 1 November 2026 ("init phase 1"). That commit is the first push to GitHub, not the start of the project. The work before it was development in the local git on this same codebase, so the GitHub log understates the real history by a couple of weeks.

This section deliberately quotes no totals. A commit count is stale the moment the next commit lands, and a table of months has to be rewritten forever to stay honest, which is a poor way to make a claim about honesty. The repository answers all of it directly, so run it yourself rather than trusting a number I typed:

| Question                      | Command                                                               |
| ----------------------------- | --------------------------------------------------------------------- |
| How many commits are there?   | `git rev-list --count HEAD`                                           |
| How are they spread by month? | `git log --format="%ad" --date=format:"%Y-%m" \| sort \| uniq -c`     |
| Who wrote them?               | `git shortlog -sne HEAD`                                              |
| When did the history open?    | `git log -1 --format="%h %ad" "$(git rev-list --max-parents=0 HEAD)"` |

## Third-party code

This codebase heavily reuses [City of Books](https://github.com/VictoriqueMoe/umineko_city_of_books). Large parts of the backend layering, the DAO and repository patterns, the cache and storage seams, the middleware chain, and the frontend structure were carried over from there and adapted for this archive, it also has a fanfiction engine that has been adapted. all of that is my own code anyway, not an outside dependency.

Runtime dependencies are declared in `go.mod` and `frontend/package.json` and are used under their own licences. Fandom metadata is fetched at runtime from outside sources (AniList, ComicVine, Wikidata and the other `internal/external/engines` sources) rather than bundled here.
