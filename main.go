// A person wants to reduce the number of candles to be used to celebrate their birthday. 
// To achieve this, the person is going to set their new age in binary. 
// Each candle will represent one bit, and the candle will be lit to represent a 1, or extinguished to indicate a 0. 
// As a result, not only will she use far fewer candles, they won't even have to light them all! 
// The person is so confident that she will finally be able to blow out all the candles that they are even determined to put their age in seconds.

// Input
// The program will read, from the standard input, a first number indicating how many test cases will come next.

// Each test case is an integer number with the person's age in seconds.

// Output
// For each test case the program will write the number of lit candles the person will have to put on his birthday cake, knowing that it represents the number in binary. 


package main

import (
	"fmt"
)

func main() {
	var n int
	fmt.Printf("Enter number of test cases: ")
	fmt.Scan(&n) // Leer el número de casos de prueba

	for i := 0; i < n; i++ {  
		var age int
		fmt.Printf("Enter age in seconds: ")
		fmt.Scan(&age) // Leer la edad en segundos

		// Convertir la edad a binario y contar el número de 1s
		count := 0 // Contador de velas encendidas
		fmt.Printf("Number of lit candles for age %d: ", age)

		for age > 0 {
			count += age & 1 // Incrementar el contador si el último num es 1
			age >>= 1 // Desplazar a la derecha para procesar el siguiente bit
		}

		// Imprimir el número de velas encendidas
		fmt.Println(count)
	}
}
