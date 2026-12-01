// declarar meu pacote principal
package main

//importar função fmt
import "fmt"

// declração da variavel CONST do ponto de ebulição da água em Fahrenheit
const ebulicaoF = 212.0

// função principal
func main() {

	tempF := ebulicaoF            // variável do valor da temperatura em graus Fahrenheit
	tempC := (tempF - 32) * 5 / 9 //declração da variável do valor da temperatura em graus Celsius
	//apareça na tela o resultado
	fmt.Println("A temperatura de ebulição da água em º Fahrenheit é: ", tempF)
	fmt.Println("A temperatura de ebulição da água em º Celcius é: ", tempC)

}
