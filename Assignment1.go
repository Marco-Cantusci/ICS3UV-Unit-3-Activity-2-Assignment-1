/*
 * @author Marco Cantusci
 * @verion 1.0.0
 * @date 2025-11-14
 * @fileoverview Rounding specific numbers
 */

package main

import "fmt"

func main() {
	const number1 float64 = 8.5467
	const number2 float64 = 9.6382
	const number3 float64 = 18.5146
	const number4 float64 = 125.496

	// round number 1(8.5467)
	fmt.Printf("%10.3f\n", number1)

	// round number 2(9.6382)
	fmt.Printf("%8.5f\n", number2)

	// round number 3(18.5146)
	fmt.Printf("%6.1f\n", number3)
	
	// round number 4(125.496)
	fmt.Printf("%3.1f\n", number4)

	fmt.Println("\nDone.")

}
