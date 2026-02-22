package main

import(
  "fmt"
  "slice_sort/libs/list"
)

var print = fmt.Printf
var puts = fmt.Println

type intList list.Int

func main() {
  start_list := intList{-1, 3, 4, 2, 7, 9, 6, 0, 8, 5}
  list := intList{-1, 3, 4, 2, 7, 9, 6, 0, 8, 5}

  list.sort(1)

  puts("start list:", start_list)
  puts("new list  :", list)
}

func (listPtr *intList) sort(start_index int) {
  ptr_list_int := (*list.Int)(listPtr)
  list_len := len(*ptr_list_int)

  for i := start_index; i < (list_len); i++ {
    if (i >= list_len) { break }

    if (*ptr_list_int)[i - 1] > (*ptr_list_int)[i] {
      ptr_list_int.MoveTo(i - 1, i)
    }

    start_index = i + 1

    listPtr.sort(start_index)
  }
}