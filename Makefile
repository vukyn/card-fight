# Makefile for card-fight

.PHONY: run faction-docs thumbs build-web build test web storybook build-storybook test-storybook test-web

run:
	go run ./cmd/arena

# Build the React UI and move it to internal/web/dist for go:embed. MUST run
# before `go build` for a binary that has a UI. The file moves run in node, not
# rm/mv/touch, so the target also works from PowerShell/cmd on Windows.
build-web:
	cd ui && npm ci && npm run build
	node -e "const fs=require('fs');fs.rmSync('internal/web/dist',{recursive:true,force:true});fs.renameSync('ui/dist','internal/web/dist');fs.writeFileSync('internal/web/dist/.gitkeep','')"

# Regenerate the "Shipped cards" block of every docs/factions/<faction id>.md from data/cards/*.yaml
# (hand-written text outside the markers is kept). TestFactionDocsUpToDate fails when they drift.
faction-docs:
	go run ./cmd/factiondoc -data data -out docs/factions

# Card art thumbnails: one small webp per art file in data/cards/images/thumbs (committed).
# Builds missing or stale ones with cwebp (must be on PATH) and removes orphans; run after
# adding or changing art. TestEveryArtHasThumb fails when a thumbnail is missing.
thumbs:
	go run ./cmd/thumbs -images data/cards/images

build: build-web
	go build -o bin/arena ./cmd/arena

test:
	go test ./cmd/... ./internal/...

# Vite dev server for the React UI in ui/ (127.0.0.1:5173, proxies /api /ws /cards
# to the Go server on :8080 - run `make run` beside it).
web:
	cd ui && npm run dev

# Storybook on 127.0.0.1:6006 (loopback only, like the game).
storybook:
	cd ui && npm run storybook

# The verification gate a design must pass: tsc type-checks every story and
# .storybook/, Storybook builds, and then EVERY story is rendered in headless
# Chromium with its play function run.
#
# WARNING: The last step is the one that matters. `storybook build` bundles stories and
# never mounts them - a component that throws on render passes that gate and sits
# broken until someone clicks the story. First run needs
# `cd ui && npx playwright install chromium-headless-shell`.
build-storybook:
	cd ui && npx tsc -b && npm run build-storybook && npm run test-storybook

# Every story, headless, on its own - the fast loop while fixing one.
test-storybook:
	cd ui && npm run test-storybook

# UI unit tests (vitest, node).
test-web:
	cd ui && npm test
