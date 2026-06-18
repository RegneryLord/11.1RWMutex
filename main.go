// — Мы с вами пишем универсальное хранилище, основанное на мапе
// — Ключом в хранилище является строка
// — Значением в хранилище является тоже строка
// — Необходимо реализовать это хранилище, допуская вероятность конкурентного использования
// — Напишите нагрузочные тесты (такие, как мы писали в уроке в теме RWMutex), и сравните время выполнения программы с использованием
// Mutex и с использованием RWMutex (p.s. не всегда будет прирост в скорости, не нужно этого пугаться)
package main

import (
    "fmt"
    "sync"
    "time"
)

type base struct {
    box  map[string]string
    mu   sync.Mutex    // Для защиты при использовании обычного мьютекса
    rwmu sync.RWMutex  // Для защиты при использовании RWMutex
}

// Метод записи с использованием Mutex
func (r *base) SetMutex(key, value string) {
    r.mu.Lock()//блокирует доступ для других потоков.
    defer r.mu.Unlock()//автоматически разблокирует после завершения функции.
    r.box[key] = value//сохраняет значение в карту.
}

// Метод чтения с использованием Mutex
func (r *base) GetMutex(key string) (string, bool) {
    r.mu.Lock()
    defer r.mu.Unlock()
    value, ok := r.box[key]//В GetMutex(key string) мы вводим ключ, он дает нам его значение и указывает найден ли ключ или нет
    return value, ok
}

// Метод записи с использованием RWMutex
func (r *base) SetRWMutex(key, value string) {
    r.rwmu.Lock()
    defer r.rwmu.Unlock()
    r.box[key] = value
}
//Почему не используем RLock() и RUnlock()? Они предназначены только для чтения данных. Они позволяют нескольким горутинам одновременно 
//читать данные, не блокируя друг друга.

// Метод чтения с использованием RWMutex
func (r *base) GetRWMutex(key string) (string, bool) {
    r.rwmu.RLock()//RLock(): разрешает параллельное чтение нескольким потокам.
    defer r.rwmu.RUnlock()
    value, ok := r.box[key]
    return value, ok
}

func worker(id int, store *base, NumOperationGo int, useRWMutex bool, wg *sync.WaitGroup) {
    defer wg.Done()
    for j := 0; j < NumOperationGo; j++ {
        key := fmt.Sprintf("key-%d-%d", id, j)//Функция форматирования строк, которая подставляем целочсленные знаения вместо %d. 
        value := fmt.Sprintf("value-%d-%d", id, j)//Мы создаем уникальный ключ, чтобы не было ошибки при работе нескольких горутин
        if useRWMutex {//Выбор способа тестирования
            store.SetRWMutex(key, value)
            store.GetRWMutex(key)
        } else {
            store.SetMutex(key, value)
            store.GetMutex(key)
        }
    }
}

// Функция для нагрузочного теста
func Test(NumGo int, NumOperationGo int, useRWMutex bool) time.Duration {//Принимаем количество горутин и операций, выдаем время. 
    store := &base{
        box: make(map[string]string),
    }
    var wg sync.WaitGroup
    wg.Add(NumGo)
    start := time.Now()

    for i := 0; i < NumGo; i++ {
        go worker(i, store, NumOperationGo, useRWMutex, &wg)//Запуск 
    }

    wg.Wait()
    return time.Since(start)
}

func main() {
    const (
        numGoroutines = 1000//Задаем количество горутин
        numOperations = 1000//Задаем количество операций от горутин 
    )

    durationMutex := Test(numGoroutines, numOperations, false)//Тест без использования RWMutex
    fmt.Printf("Mutex: %v\n", durationMutex)

    durationRWMutex := Test(numGoroutines, numOperations, true)
    fmt.Printf("RWMutex: %v\n", durationRWMutex)
}