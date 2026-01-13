package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("Калькулятор расчетов простых и сложных процентов")
		principal, rate, time, interestType, err := getUserInput(reader)
		if err != nil {
			println("Ошибка ввода:", err)
			continue
		}

		futureValue, calcErr := calculateFutureValue(principal, rate, time, interestType)
		if calcErr != nil {
			fmt.Println("Ошибка вычисления:", calcErr)
			continue
		}
		outputResult(principal, rate, time, futureValue, interestType)

		isRepeatCalculation := checkRepaetCalculation(reader)
		if !isRepeatCalculation {
			break
		}
	}
}

func getFloatInput(reader *bufio.Reader, min, max float64, prompt string, errmessage string) (float64, error) {
	for {
		fmt.Print(prompt)
		inputSum, _ := reader.ReadString('\n')
		inputSum = strings.TrimSpace(inputSum)

		val, err := strconv.ParseFloat(inputSum, 64)
		if err != nil {
			fmt.Println("Неверный ввод. Пожалуйста, введите число.")
			continue
		} else if val < min || val > max {
			fmt.Println(errmessage)
			continue
		}
		return val, nil
	}
}

func getUserInput(reader *bufio.Reader) (float64, float64, float64, string, error) {

	var interestType string

	principal, err := getFloatInput(reader, 0.01, math.MaxFloat64, "Введите Начальную сумму инвестиций: ", "Значение должно быть положительным.")

	rate, err := getFloatInput(reader, 0, 100, "Введите годовую процентную ставку (0-100%): ", "Значение должно быть от 0 до 100.")

	time, err := getFloatInput(reader, 1, 100, "Введите срок инвестирования в годах (1-100): ", "Значение должно быть от 0 до 100.")

	for {
		fmt.Println("Введите Тип процентов: простые (s) или сложные (c): ")
		inputType, _ := reader.ReadString('\n')
		inputType = strings.TrimSpace(inputType)
		inputType = strings.ToLower(inputType)

		if inputType != "s" && inputType != "c" {
			fmt.Println("Неверный ввод. Пожалуйста, введите  s или с.")
			continue
		}

		interestType = inputType

		return principal, rate, time, interestType, err
	}

}

func calculateFutureValue(principal, rate, time float64, interestType string) (float64, error) {
	switch interestType {
	case "s":
		futureValue := principal * (1 + (rate / 100 * time))
		return futureValue, nil
	case "c":
		futureValue := principal * math.Pow(1+(rate/100), time)
		return futureValue, nil
	default:
		return 0, errors.New("неизвестный тип процентов:" + interestType)
	}
}

func outputResult(principal, rate, time, futureValue float64, interestType string) {
	fmt.Println("\n--- Результаты расчета ---")
	fmt.Printf("Начальная сумма: %.2f\n", principal)
	fmt.Printf("Процентная ставка: %.2f%%\n", rate)
	fmt.Printf("Срок инвестирования: %.0f лет\n", time)
	fmt.Printf("Тип процентов: %s\n", map[string]string{"s": "простые", "c": "сложные"}[interestType])
	fmt.Printf("Будущая стоимость: %.2f\n", futureValue)
}

func checkRepaetCalculation(reader *bufio.Reader) bool {
	fmt.Print("Вы хотите продолжить? (y/n): ")

	for {

		inputType, _ := reader.ReadString('\n')
		inputType = strings.TrimSpace(inputType)
		inputType = strings.ToLower(inputType)

		if inputType == "y" {
			return true
		} else if inputType == "n" {
			return false
		} else {
			fmt.Println("Неверный ввод. Пожалуйста, введите 'y' или 'n'.")
			continue
		}
	}
}
