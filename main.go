/*
* Author: Miles Aube 
* Version: 1.0.0
* Date: 2025-09-24
* This is the weigh of my friends dog in pounds
*/
package main

import "fmt"

func main() {
	//kilos to pounds weigh conversion formula is x * 2.205; friends dog is 34.5 kilos
	fmt.Println("If my friends dog weighs 34.5kg how heavy is he in lbs?")
	fmt.Println("34.5 kg x 2.205 = " + fmt.Sprint(34.5 * 2.205) + " lbs")

	fmt.Println("\nDone.")
}