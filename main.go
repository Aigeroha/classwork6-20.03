package main

import (
	"context"
	"fmt"
	"time"
)

// 1 Остановить работу вручную

func task1() {
	fmt.Println("1. Ручная остановка через cancel")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():

				fmt.Println("Получен сигнал отмены. Прекращаю работу.")
				return
			default:

				fmt.Println("Продолжаю работать...")
				time.Sleep(1 * time.Second)
			}
		}
	}()

	time.Sleep(3 * time.Second)
	fmt.Println("Три секунды прошло. Вызываю cancel()...")
	cancel()

	time.Sleep(100 * time.Millisecond)
}

// 2 Добавить проверку внутри цикла

func task2() {
	fmt.Println("2. Проверка контекста внутри цикла")

	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for i := 1; i <= 10; i++ {
			select {
			case <-ctx.Done():

				fmt.Println("Обнаружена отмена контекста! Выхожу...")
				return
			default:

				fmt.Printf("Шаг №%d\n", i)
				time.Sleep(1 * time.Second)
			}
		}
		fmt.Println("Цикл завершился полностью до 10") // Сюда мы дойти не должны
	}()

	time.Sleep(4 * time.Second)
	fmt.Println("Отменяю выполнение цикла...")
	cancel()

	time.Sleep(100 * time.Millisecond)
}

// 3) Таймаут вместо cancel

func task3() {
	fmt.Println("Автоматический таймаут")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	done := make(chan bool)

	go func() {

		for i := 1; i <= 5; i++ {
			select {
			case <-ctx.Done():

				fmt.Println("Долгая работа. Время вышло! Прерываю долгую задачу.")
				done <- true
				return
			default:
				fmt.Printf("Работаю. Выполняю тяжелую задачу... Секунда %d\n", i)
				time.Sleep(1 * time.Second)
			}
		}
		fmt.Println("Работа успешно завершена полностью!")
		done <- true
	}()

	<-done
}

func main() {
	task1()
	task2()
	task3()
}
