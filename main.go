package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	var streaks []int

	//Загрузка истории из файла
	data, err := os.ReadFile("history.txt")

	if err == nil && len(data) > 0 {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line) // Убрать пробелы
			if line != "" {
				num, err := strconv.Atoi(line)
				if err == nil {
					streaks = append(streaks, num)
				}
			}
		}
	}

	fmt.Println("================================================")
	fmt.Println("    QUITSTREAK TRACKER v1.0.3(19.12.2025)       ")
	fmt.Println("================================================")

	for {

		// Запрос винстриков
		fmt.Print("Сколько дней ты уже держишься на ЭТОЙ попытке? (0 = срыв) ")
		var current int
		fmt.Scanln(&current)

		// Добавление записи
		streaks = append(streaks, current)

		fmt.Printf("Теперь в истории %d попыток (len = %d, cap = %d) \n", len(streaks), len(streaks), cap(streaks))

		// История
		fmt.Println("\nТвоя полная история:")
		for i, days := range streaks {
			fmt.Printf("Попытка %d: %d дней", i+1, days)
			if days == 0 {
				fmt.Println(" ← срыв, ну и хуй с ним")
			} else if days >= 7 {
				fmt.Println(" ← красавчик!")
			} else {
				fmt.Println(" ← держался")
			}
		}

		successful := []int{}
		for _, d := range streaks {
			if d > 0 {
				successful = append(successful, d)
			}
		}

		if len(successful) > 0 {
			sumSuccess := 0
			for _, d := range successful {
				sumSuccess += d
			}
			avgSuccess := float64(sumSuccess) / float64(len(streaks))
			fmt.Printf("Среднее по успешным попыткам: %.1f дней - неплохой уровень!\n", avgSuccess)
		} else {
			fmt.Println("Пока ни одной успешной попытки :(")
		}

		backup := make([]int, len(streaks))
		copy(backup, streaks)
		fmt.Println("Сделал бэкап истории:", backup) // Вывод инфы о бэкапе

		fmt.Println("Сколько последних попыток показать? (Введи число либо 'Н')")
		var input string
		fmt.Scanln(&input)
		if input != "н" && input != "Н" && input != "n" && input != "N" {
			n, err := strconv.Atoi(input)
			if err != nil || n <= 0 {
				fmt.Println("Не понял число, покажу все попытки")
				n = len(streaks)
			}
			if n > len(streaks) {
				n = len(streaks)
			}

			start := len(streaks) - n
			lastN := streaks[start:]
			fmt.Println("Последних", n, "попыток", lastN)
		}

		fmt.Println("Хочешь удалить какую-то попытку по номеру? (введи номер попытки или 'Н')")
		var dellInput string
		fmt.Scanln(&dellInput)

		if dellInput != "н" && dellInput != "Н" && dellInput != "n" && dellInput != "N" {
			index, err := strconv.Atoi(dellInput)
			if err == nil && index > 0 && index <= len(streaks) {
				streaks = append(streaks[:index-1], streaks[index:]...)
				fmt.Printf("Попытка %d удалена успешно! Теперь история попыток: %v\n", index, streaks)
			} else {
				fmt.Println("Ошибка удаления.\n Причина: Номер введен не правильно!\n История попыток сохранена. ")
			}
		}

		// СТАТА
		if len(streaks) > 0 {
			max := 0
			sum := 0
			breaks := 0
			for _, d := range streaks {
				sum += d
				if d > max {
					max = d
				}
				if d == 0 {
					breaks++
				}
			}

			fmt.Printf("\nСтатистика:\n")
			fmt.Printf("Лучший стрик: %d дней\n", max)
			fmt.Printf("Срывов: %d\n", breaks)

			// Жёсткая мотивашка
			if max >= 30 {
				fmt.Println("ТЫ УЖЕ ДЕЛАЛ ЭТО, ПОВТОРИ, ЛЕГЕНДА!")
			} else if max >= 7 {
				fmt.Println("Неделя! Это тоже успех, ты сможешь и больше!")
			} else if max >= 14 {
				fmt.Println("Две недели было — не ссы, сделаешь ещё!")
			} else if max >= 20 {
				fmt.Println("Все таки чего то не хватило, давай герой, еще не все потеряно!")
			} else {
				fmt.Println("Пока слабовато, но каждый срыв — шаг к победе. Ебашь!")
			}
		}

		var lines []string
		for _, d := range streaks {
			lines = append(lines, strconv.Itoa(d))
		}
		content := strings.Join(lines, "\n")
		err = os.WriteFile("history.txt", []byte(content), 0644)
		if err != nil {
			fmt.Println("Ошибка сохранение файла", err)
		} else {
			fmt.Println("История сохранена в history.txt")
		}

		// Повторяшка
		fmt.Print("\nЕщё одна запись? (д/н): ")
		var again string
		fmt.Scanln(&again)
		if again != "д" && again != "Д" && again != "y" && again != "Y" {
			fmt.Println("Удачи, брат! Держись. Завтра продолжим 🚀")
			break
		}
	}
}
