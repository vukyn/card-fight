# Makefile for card-fight

run:
	go run ./cmd/arena

test:
	go test ./cmd/... ./internal/...

# Vite dev server for the new React UI in ui/ (web/ keeps serving the game
# until phase 2).
web:
	cd ui && npm run dev

# Storybook on 127.0.0.1:6006 (loopback only, like the game).
storybook:
	cd ui && npm run storybook

# The verification gate a design must pass: tsc type-checks every story and
# .storybook/, Storybook builds, and then EVERY story is rendered in headless
# Chromium with its play function run.
#
# ⚠️ The last step is the one that matters. `storybook build` bundles stories and
# never mounts them — a component that throws on render passes that gate and sits
# broken until someone clicks the story. First run needs
# `cd ui && npx playwright install chromium-headless-shell`.
build-storybook:
	cd ui && npx tsc -b && npm run build-storybook && npm run test-storybook

# Every story, headless, on its own — the fast loop while fixing one.
test-storybook:
	cd ui && npm run test-storybook

# UI unit tests (vitest, node).
test-web:
	cd ui && npm test
