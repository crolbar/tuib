#!/usr/bin/env bash

if [ -z "$1" ]; then
  echo "no args provided, \$1 is used for dir name in ./demos"
  exit
fi

echo "Running Demo $1"

out="demo-$1.bin"
dir="./demos/$1"
go build -C "$dir" -o "$out" "demo-$1"

./"$dir/$out" 2> errlog
