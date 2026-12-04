#!/usr/bin/env bash

if [ -z "$1" ]; then
  echo "no args provided, \$1 is used for dir name in ./demos"
  exit
fi

dir="./demos/$1"
out="demo-$1.bin"

if [[ "$2" == "ex" ]]; then
  dir="./examples/$1"
  out="ex-$1.bin"

  echo "Running Example $1"
else
  echo "Running Demo $1"
fi


if (go build -o "$out" "$dir/main.go"); then
  ./"$out" 2> errlog
fi
