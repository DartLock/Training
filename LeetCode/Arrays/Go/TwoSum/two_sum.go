package main

import(
  "fmt"
   "two_sum/libs/list"
)

var print = fmt.Printf
var puts = fmt.Println

type IntList list.IntList

func main() {
  puts("Start Two Sum!")

  list := IntList{-1, 3, 4, 2, 2, 9, 6, 0, 8, 5, 3, 7}

  //list.find()

  target := 9
  // var pairs [][]int

  for i := 0; i < len(list); i++ {
    first := list[i]
    sub_list := list[(i + 1):]

    for i2 := 0; i2 < len(sub_list); i2++ {
      second := sub_list[i2]

      if (first + second) == target {
        // puts("pairs[i]:", pairs[i])
        print("first: %d; second: %d. result: %d\n", first, second, (first + second))
        // puts("first:", first)

        // pairs = append(pairs[i], [first, second])

      }
    }
  }

  // puts("found pairs:", pairs)
  // puts("new list  :", list)
}
//
// func (listPtr *intList) find(start_index int) {
//   if start_index == nil { start_index = 0 }
//
//   ptr_list_int := (*list.Int)(listPtr)
//   list_len := len(*ptr_list_int)
//
//   for i := start_index; i < (list_len); i++ {
//     if (i >= list_len) { break }
//
//     if (*ptr_list_int)[i - 1] > (*ptr_list_int)[i] {
//       ptr_list_int.MoveTo(i - 1, i)
//     }
//
//     start_index = i + 1
//
//     listPtr.filter(start_index)
//   }
// }