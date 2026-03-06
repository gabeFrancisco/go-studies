package main

import (
	"fmt"
	"os"
)

func main(){
	fmt.Println("It's working!")
	
	// s and sep are initialized with "" in this case
	var s, sep string
	if len(os.Args) > 1{
		for i := 1; i < len(os.Args); i++{
			//for every iteration, the value received from command line is
			//appended to s
			s += sep + os.Args[i]

			//then, a blank space is attached to sep
			sep = " "
		}
	} else {
		fmt.Println("No Args!")
	}

	fmt.Println(s)
}
