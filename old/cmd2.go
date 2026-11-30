package main

import (
  "fmt"
  "os"
)

func main(){
  fmt.Println("Arguments:")
  for i, arg := range os.Args[1:]{
    fmt.Println(i+1, "-", arg)
  }
}
