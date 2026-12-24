#!/usr/bin/env bash

if (($# > 1)); then
  echo "Usage: $0 [YEAR]"
  exit 1
fi

current_year=${1:-$(date +'%Y')}

if [ -e "${current_year}" ]; then
  echo "Le dossier ${current_year} existe déjà"
  exit 1
fi

# le module aoc (go.mod a la racine) permet d'importer "aoc/utils" depuis chaque jour
if [ ! -f go.mod ]; then
  printf 'module aoc\n\ngo 1.22\n' > go.mod
fi

mkdir "${current_year}"
cd "${current_year}" || exit 1

nb_days=25
if ((current_year > 2025)); then
  nb_days=12
fi

for day in $(seq 1 "${nb_days}"); do
  day_row=$(printf "%02d" "${day}")
  dir="day${day_row}"
  mkdir "${dir}"
  cd "${dir}" || exit 1

  levels="1 2"
  if ((day == nb_days)); then
    levels="1"
  fi

  for level in ${levels}; do
    cat > "part${level}.go" << TEMPLATE
//go:build ignore

package main

import (
	"aoc/utils"
)

const (
	YEAR  = ${current_year}
	DAY   = ${day}
	LEVEL = ${level}
)

func main() {
	utils.Time(func() {
		input := utils.ReadLines("day${day_row}-input.txt")
		sum := 0
		_ = input

		utils.Puts(sum)

		// cookie := utils.GetCookie()
		// utils.SubmitAnswer(YEAR, DAY, LEVEL, sum, cookie)
	})
}
TEMPLATE
    chmod 755 "part${level}.go"
  done

  cat > Makefile << MAKEFILE
COOKIE = \$(shell cat ../../.cookie.txt)
YEAR = ${current_year}
DAY = ${day}
DAY_ROW = ${day_row}

.PHONY: input first second

input:
	@curl -s "https://adventofcode.com/\$(YEAR)/day/\$(DAY)/input" \\
		-H "Cookie: session=\$(COOKIE)" \\
		-H "User-Agent: bash-script by Nael" \\
		-o day\$(DAY_ROW)-input.txt \\
		&& echo "Input day\$(DAY) récupéré" \\
		|| echo "Erreur day\$(DAY)"

first:
	go run part1.go

second:
	go run part2.go
MAKEFILE

  touch README.txt "day${day_row}-sample-input.txt" "day${day_row}-input.txt"
  ln -s ../../go.mod go.mod
  chmod 755 *.txt
  cd ..
done

cd ..
exit 0
