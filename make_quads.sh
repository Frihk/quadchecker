#!/usr/bin/env bash
set -e
# Creates small executables quadA..quadE in the current directory.

create() {
  name="$1"
  tl="$2"; tr="$3"; bl="$4"; br="$5"; hed="$6"; ved="$7"
  cat > "${name}.go" <<EOF
  # get ASCII codes for each character (handles backslash etc.)
  tlc=$(printf "%d" "'$tl")
  trc=$(printf "%d" "'$tr")
  blc=$(printf "%d" "'$bl")
  brc=$(printf "%d" "'$br")
  hedc=$(printf "%d" "'$hed")
  vedc=$(printf "%d" "'$ved")

  cat > "${name}.go" <<EOF
package main

import (
  "fmt"
  "os"
  "strconv"
)

func gen(w,h int) string {
  if w<=0||h<=0 { return "" }
  b := make([]byte, 0, (w+1)*h)
  for r:=0;r<h;r++ {
    for c:=0;c<w;c++ {
      switch {
      case r==0 && c==0: b = append(b, byte(${tlc}))
      case r==0 && c==w-1: b = append(b, byte(${trc}))
      case r==h-1 && c==0: b = append(b, byte(${blc}))
      case r==h-1 && c==w-1: b = append(b, byte(${brc}))
      case r==0 || r==h-1: b = append(b, byte(${hedc}))
      case c==0 || c==w-1: b = append(b, byte(${vedc}))
      default: b = append(b, ' ')
      }
    }
    b = append(b, '\n')
  }
  return string(b)
}

func main(){
  if len(os.Args) < 3 { return }
  w,_ := strconv.Atoi(os.Args[1])
  h,_ := strconv.Atoi(os.Args[2])
  fmt.Print(gen(w,h))
}
EOF
  go build -o "$name" "${name}.go"
}

create quadA o o o o - |
create quadB / \\ \\ / * *
create quadC A A C C B B
create quadD A C A C B B
create quadE A C C A B B

echo "Built: quadA quadB quadC quadD quadE"
