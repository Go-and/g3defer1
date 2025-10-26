package main

import "fmt"

func main() {
    defer fmt.Println("Это сообщение выведется ПОсле завершения функции main")
    fmt.Println("Это сообщение выведется ПЕРЕД завершением функции main")

    example()
    fmt.Println("\n--- Изучаем порядок выполнения ---")
    orderExample()

    fmt.Println("\n--- Использование в цикле ---")
    loopExample()
}

func example() {
    fmt.Println("\n--- Пример с открытием файла ---")
    
    // Представим, что мы открываем файл
    fmt.Println("Открываем файл")
    
    // defer гарантирует, что действие выполнится при выходе из функции
    defer fmt.Println("Закрываем файл (defer)")
    
    // Имитация работы с файлом
    fmt.Println("Работаем с файлом...")
    
    // Даже если будет panic или return, defer сработает
    // panic("Ошибка в процессе работы")
}

func orderExample() {
    // Defer вызовы складываются в стек (LIFO - Last In First Out)
    for i := 0; i < 3; i++ {
        defer fmt.Printf("Отложенный вызов №%d\n", i)
    }
    fmt.Println("Конец функции orderExample")
}

func loopExample() {
    for i := 0; i < 2; i++ {
        defer fmt.Printf("Закрываем ресурс %d\n", i)
    }
    fmt.Println("Работаем с ресурсами...")
}