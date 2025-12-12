package main

import "fmt"

func main() {

	var streaks []int

	for {
		fmt.Println("===================================")
		fmt.Println("    QUITSTREAK TRACKER v1.0       ")
		fmt.Println("===================================")

		// 1. Спрашиваем текущий стрик
		fmt.Print("Сколько дней ты уже держишься на ЭТОЙ попытке? (0 = срыв) ")
		var current int
		fmt.Scanln(&current)

		// 2. Добавляем в историю
		streaks = append(streaks, current)

		// 3. Выводим всю историю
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

		// 4. Статистика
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
			average := float64(sum) / float64(len(streaks))

			fmt.Printf("\nСтатистика:\n")
			fmt.Printf("Лучший стрик: %d дней\n", max)
			fmt.Printf("Среднее: %.1f дней\n", average)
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

		// 5. Повтор?
		fmt.Print("\nЕщё одна запись? (y/n): ")
		var again string
		fmt.Scanln(&again)
		if again != "y" && again != "Y" {
			fmt.Println("Удачи, брат! Держись. Завтра продолжим 🚀")
			break
		}
	}
}
