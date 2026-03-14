package list

import "fmt"

var print = fmt.Printf
var puts = fmt.Println

type ListTool interface {

}

type IntList []int

func (list_ptr *IntList) Pop() int {
  first_el := (*list_ptr)[0]
  *list_ptr = (*list_ptr)[1:]

  return first_el
}

func (list_ptr *IntList) PopAt(offset int) int {
  first_el := (*list_ptr)[offset]
  list_length := len([]int(*list_ptr))

  first_part_offest := []int{0, offset}
  second_part_offest := []int{offset + 1, list_length}

  first_list_part := []int(*list_ptr)[first_part_offest[0]:first_part_offest[1]]
  second_list_part := []int(*list_ptr)[second_part_offest[0]:second_part_offest[1]]

  *list_ptr = append(first_list_part, second_list_part...)

  return first_el
}

func (list_ptr *IntList) MoveTo(from_offset, to_offset int) (bool) {
  defer func()  { if err := recover(); err != nil { fmt.Println(err) } }()

  list_length := len(*list_ptr)

  if from_offset > list_length || from_offset < 0 { return false }
  if to_offset > list_length || to_offset < 0 { return false }

  from_element := (*list_ptr)[from_offset]
  to_element := (*list_ptr)[to_offset]

  (*list_ptr)[to_offset] = from_element
  (*list_ptr)[from_offset] = to_element

  return true
}