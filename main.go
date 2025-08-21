package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("🎲 Bem-vindo ao Guessing Game!")
	fmt.Println("Um número aleatório entre 0 e 100 foi sorteado. Tente adivinhar!")

	x := rand.Int64N(101)

	scanner := bufio.NewScanner(os.Stdin)
	guesses := [10]int64{}

	for i := range guesses {
		fmt.Print("Digite seu palpite: ")
		scanner.Scan()
		guess := scanner.Text()
		guess = strings.TrimSpace(guess)

		guessInt, err := strconv.ParseInt(guess, 10, 64)

		if err != nil {
			fmt.Println("Por favor, digite um número válido.")
			return
		}

		switch {
		case guessInt < x:
			fmt.Println("🔻 Muito baixo! Tente novamente.")
		case guessInt > x:
			fmt.Println("🔺 Muito alto! Tente novamente.")
		case guessInt == x:
			fmt.Println("🎉 Parabéns! Você acertou!")
			return
		}

		guesses[i] = guessInt
	}

	fmt.Printf(
		"Infelizmente, você não acertou o número que era: %d\n"+
			"Você teve 10 tentativas.\n"+
			"Essas foram suas tentativas: %v\n", x, guesses)
}
