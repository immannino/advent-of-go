# Advent of Go

> Golang solutions to [Advent of Code](https://adventofcode.com), with a CLI runner, a test harness and a results site at **[aoc.mannino.dev](https://aoc.mannino.dev)**.

**55/274★** across 6 years.

## Usage

```sh
export AOC_SESSION=<your adventofcode.com session cookie>

go run . new 2025 4        # scaffold solutions/y2025/day04/ (+ test), fetch title, input, example
go run . fetch 2025        # download every unlocked input (and puzzle text) for a year
go run . puzzle 2025 4     # read the puzzle in the terminal (rendered with mdpp)
go run . tmux 2025 4       # tmux layout: puzzle | editor over shell
go run . run 2025 4        # run one day        (-e for the example, -n 20 to benchmark)
go run . run               # run everything     (--accept records answers in answers.json)
go run . list              # what is registered
go test ./...              # example tests + regression against answers.json
go run . readme            # regenerate this file
go run . site              # build the results site into ./site
```

Puzzle inputs are never committed (see `inputs/` in .gitignore); they are downloaded on demand.

## Solutions


### 2025 — 3/24★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Secret Entrance](https://adventofcode.com/2025/day/1) | 1076 | 6379 | 993µs |
| 2 | [Gift Shop](https://adventofcode.com/2025/day/2) | 24747430309 | – | 26.3ms |


### 2024 — 4/50★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Historian Hysteria](https://adventofcode.com/2024/day/1) | 2769675 | 24643097 | 175µs |
| 2 | [Red-Nosed Reports](https://adventofcode.com/2024/day/2) | 472 | 520 | 269µs |


### 2023 — 7/50★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Trebuchet?!](https://adventofcode.com/2023/day/1) | 54708 | 54087 | 836µs |
| 2 | [Cube Conundrum](https://adventofcode.com/2023/day/2) | 2449 | 63981 | 157µs |
| 3 | [Gear Ratios](https://adventofcode.com/2023/day/3) | 549292 | – | 800µs |
| 4 | [Scratchcards](https://adventofcode.com/2023/day/4) | 18653 | 5921508 | 344µs |
| 5 | [If You Give A Seed A Fertilizer](https://adventofcode.com/2023/day/5) | – | – | 0µs |


### 2022 — 13/50★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Calorie Counting](https://adventofcode.com/2022/day/1) | 67016 | 200116 | 52µs |
| 2 | [Rock Paper Scissors](https://adventofcode.com/2022/day/2) | 10310 | 14859 | 413µs |
| 3 | [Rocksack Reorganization](https://adventofcode.com/2022/day/3) | 7737 | 2697 | 33µs |
| 4 | [Camp Cleanup](https://adventofcode.com/2022/day/4) | 602 | 891 | 1.6ms |
| 5 | [Supply Stacks](https://adventofcode.com/2022/day/5) | FZCMJCRHZ | JSDHQMZGF | 150µs |
| 6 | [Tuning Trouble](https://adventofcode.com/2022/day/6) | 1909 | 3380 | 185µs |
| 7 | [No Space Left on Device](https://adventofcode.com/2022/day/7) | 1215428 | – | 279µs |


### 2021 — 16/50★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Sonar Sweep](https://adventofcode.com/2021/day/1) | 1532 | 1571 | 57µs |
| 2 | [Dive!](https://adventofcode.com/2021/day/2) | 2187380 | 2086357770 | 50µs |
| 3 | [Binary Diagnostic](https://adventofcode.com/2021/day/3) | 2972336 | 3368358 | 139µs |
| 4 | [Giant Squid](https://adventofcode.com/2021/day/4) | 22680 | 16168 | 633µs |
| 5 | [Hydrothermal Venture](https://adventofcode.com/2021/day/5) | 7142 | 20012 | 33.5ms |
| 6 | [Lanternfish](https://adventofcode.com/2021/day/6) | 374994 | 1686252324092 | 6µs |
| 7 | [The Treachery of Whales](https://adventofcode.com/2021/day/7) | 336120 | 96864235 | 2.7ms |
| 8 | [Seven Segment Search](https://adventofcode.com/2021/day/8) | 294 | 973292 | 462µs |


### 2015 — 12/50★

| Day | Puzzle | Part 1 | Part 2 | Time |
|----:|--------|-------:|-------:|-----:|
| 1 | [Not Quite Lisp](https://adventofcode.com/2015/day/1) | 280 | 1797 | 12µs |
| 2 | [I Was Told There Would Be No Math](https://adventofcode.com/2015/day/2) | 1586300 | 3737498 | 77µs |
| 3 | [Perfectly Spherical Houses in a Vacuum](https://adventofcode.com/2015/day/3) | 2592 | 2360 | 3.8ms |
| 4 | [The Ideal Stocking Stuffer](https://adventofcode.com/2015/day/4) | – | – | – |
| 5 | [Doesn't He Have Intern-Elves For This?](https://adventofcode.com/2015/day/5) | 236 | 51 | 754µs |
| 6 | [Probably a Fire Hazard](https://adventofcode.com/2015/day/6) | 569999 | 17836115 | 41.9ms |
| 8 | [Matchsticks](https://adventofcode.com/2015/day/8) | 1342 | 2074 | 150µs |
| 9 | [All in a Single Night](https://adventofcode.com/2015/day/9) | – | – | 0µs |


## Past AoC Projects

[aoc.spaghet.me](https://aoc.spaghet.me) - 2022 Solutions using Web Workers [github](https://github.com/immannino/aoc-2020)

[Original attempts 2017-2018](https://github.com/immannino/AdventOfCode)
