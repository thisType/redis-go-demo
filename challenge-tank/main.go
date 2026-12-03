package main

import "fmt"

// let code challenge
// container with the most water

func main() {
	/*
			   Pick two walls, together they make a container
		       The water rises to the shorter wall

	*/
	walls := []int{1, 8, 6, 2, 5, 4, 8, 3, 7}
	var largestContainer int = 0
	var lIndex int = 0
	var rIndex int = len(walls) - 1
	var a int
	var b int

	for i := 0; i < len(walls); i++ {

		if walls[lIndex] == walls[rIndex] {
			continue
		}

		product := walls[lIndex] * walls[rIndex]

		if product > largestContainer {
			largestContainer = product
			a = walls[lIndex]
			b = walls[rIndex]
			if walls[lIndex] > walls[rIndex] {
				rIndex--
			} else {
				lIndex++
			}

		}
		fmt.Printf("max_product: %v, rIndex: %v, lIndex %v \n", largestContainer, rIndex, lIndex)

	}
	fmt.Printf("The following are wall heights :%v \n", walls)
	fmt.Printf("The two wall heights with max water capacity: (%v, %v)", a, b)
}
