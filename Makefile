.PHONY: run test readme site fetch vet

run:      ## run every solution
	go run . run

test:     ## unit tests: examples + regression vs answers.json
	go test ./...

vet:
	go vet ./...

fetch:    ## download inputs for the latest year (needs AOC_SESSION)
	go run . fetch

readme:   ## regenerate README.md
	go run . readme

site:     ## build the Pages site into ./site
	go run . site
