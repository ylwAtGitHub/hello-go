package main

import (
	"fmt"
	"math"
	)

func Sqrt10(x float64)  float64 {

	 z := 1.0
	for i := 0; i < 10 ; i++ {
		z -= (z*z - x) / (2*z)	
		fmt.Printf("第%2d次： z = %g\n", i+1,z)
	}
	return z
}

func Sqrt(x float64) float64{
	var z = float64(1)
	for {
		next := z - (z*z - x) / (2*z)	
		if(math.Abs(next -z) < 1e-10){
			return next
		}
		z = next
	}
}

func main() {
	fmt.Println(Sqrt(2))
	fmt.Println("------------------")
	fmt.Println(Sqrt10(2))
}