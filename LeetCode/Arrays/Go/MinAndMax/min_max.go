package main

import("fmt")

var puts = fmt.Println

func main() {
  list := []int{-1, 3, 4, 2, 7, 9, 6, 0, 8, 5}

  var min, max int

  for i := 0; i < len(list); i++ {
    if min > list[i] {
      min = list[i]
    }
    if max < list[i] {
      max = list[i]
    }
  }

  puts("min:", min)
  puts("max:", max)
}