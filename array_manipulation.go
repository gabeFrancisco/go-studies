package main

import (
	"bufio"
	"fmt"
	"os"
  "strconv"
)

func main(){
  arr := make(map[int]string)
  index := 0;

  input := bufio.NewScanner(os.Stdin)
  menu(input)
  
  for input.Scan() {
    fmt.Print("Type a string: ")
    inputValue := input.Text()
    
    if inputValue == "exit" || inputValue == "close" {
      os.Stdin.Close()
      continue
    }
    
    arr[index] = inputValue
    index++
  }

  for i, element := range arr {
    fmt.Printf("\nIndex = %d, Value = %s", i, element)
  }
}

func menu(input *bufio.Scanner) {
  fmt.Print("\nSelect an option below:\n1 - Create item\n2 - Remove item")
  for i := 0 input.Scan(); 1 {

  }
  option, err := strconv.Atoi(input.Text())

  if err != nil {
    fmt.Println("Error!")
  }

  if option == 1 {
    fmt.Println("1!")
  }
  if option == 2{
    fmt.Println("2!")
  }
}
