package main

import "fmt"

func main(){
  array := [...]int{3, 7, 12, 18, 23, 33}

  for _, element := range array {
    fmt.Println(element)
  }

  for i, element := range array[1:3]{
    fmt.Printf("\nÍndice: %d, Valor: %d", i ,element)
  }
}
