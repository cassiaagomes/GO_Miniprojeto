package main

import (
	"errors"
	"fmt"
)

var numeros []int // armazenando numeros

func main() {
	var opcao int

	for {
		fmt.Println("\n--- Gerenciador de Números ---")
		fmt.Println("1) Adicionar número")
		fmt.Println("2) Listar números")
		fmt.Println("3) Remover por índice")
		fmt.Println("4) Estatísticas (mínimo, máximo, média)")
		fmt.Println("5) Divisão segura")
		fmt.Println("6) Limpar lista")
		fmt.Println("0) Sair")
		fmt.Print("Escolha uma opção: ")
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			adicionarNumero()
		case 2:
			listarNumeros()
		case 3:
			removerPorIndice()
		case 4:
			mostrarEstatisticas()
		case 5:
			divisao()
		case 6:
			limparLista()
		case 0:
			fmt.Println("Saindo...")
			return
		default:
			fmt.Println("Opção inválida!")
		}
	}
}

func adicionarNumero() {
	var num int
	fmt.Print("Digite um número inteiro: ")
	fmt.Scanln(&num)
	numeros = append(numeros, num)
	fmt.Println("Número adicionado!")
}

func listarNumeros() {
	if len(numeros) == 0 {
		fmt.Println("Nenhum número na lista.")
		return
	}
	fmt.Println("Números na lista:", numeros)
}

func removerPorIndice() {
	var indice int
	fmt.Print("Digite o índice do número a remover: ")
	fmt.Scanln(&indice)

	if indice < 0 || indice >= len(numeros) {
		fmt.Println("Índice inválido!")
		return
	}

	numeros = append(numeros[:indice], numeros[indice+1:]...)
	fmt.Println("Número removido")
}

func mostrarEstatisticas() {
	if len(numeros) == 0 {
		fmt.Println("A lista está vazia!")
		return
	}

	min, max, media := calcularEstatisticas(numeros)
	fmt.Printf("Mínimo: %d | Máximo: %d | Média: %.2f\n", min, max, media)
}

func calcularEstatisticas(nums []int) (int, int, float64) {
	min, max := nums[0], nums[0]
	soma := 0

	for _, n := range nums {
		if n < min {
			min = n
		}
		if n > max {
			max = n
		}
		soma += n
	}

	media := float64(soma) / float64(len(nums))
	return min, max, media
}

func divisao() {
	var a, b int
	fmt.Print("Digite o dividendo: ")
	fmt.Scanln(&a)
	fmt.Print("Digite o divisor: ")
	fmt.Scanln(&b)

	resultado, err := dividir(a, b)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Printf("Resultado: %d / %d = %.2f\n", a, b, resultado)
}

func dividir(a, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("divisor não pode ser zero")
	}
	return float64(a) / float64(b), nil
}

func limparLista() {
	numeros = []int{}
	fmt.Println("Lista limpa!")
}
