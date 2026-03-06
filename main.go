package main

import (
	"context"
	"sync"
	"time"
)

func main() {
	// ✅ Context для cancel
	mainContext, mainContextClose := context.WithCancel(context.Background())

	// ✅ WaitGroup
	var workerWG sync.WaitGroup
	workerWG.Add(1) // добавляем 1 для горутины hello

	go func(ctx context.Context) {
		defer workerWG.Done() // сигнал о завершении

		for {
			time.Sleep(1 * time.Second)

			select {
			case <-ctx.Done():
				println("2")
				return
			default:
				println("hello")
			}
		}
	}(mainContext)
	mainContextClose() // закрываем контекст
	workerWG.Wait()    // ждём пока горутина напечатает "2" и завершится



	//🔹  Канал - Основной механизм для синхронизации данных, Нет гонки данных: Даже если две горутины пишут одновременно, Go гарантирует, что значения не перепутаются.
	//! 📩 Нужно закрывать канал, когда оба отправителя(go -> channel) закончили. Для этого используем WaitGroup. Иначе range зависнет.

	// ✅ Channel (unbuffered/buffered, range, close)
	messChan := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)

	
	go func() {
		for i := 0; i < 100_000; i++ {
			messChan <- i
		}
		wg.Done()
	}()

	go func() {
		for i := 0; i < 100_000; i++ {
			messChan <- i
		}
		wg.Done()
	}()
	/*
	✅ Goroutine в go (🧠 потоки)
	Не делись памятью между потоками.
	Делись данными через коммуникацию.

	То есть вместо shared memory + mutex →
	горутины общаются через каналы.
	*/


// ✅ Mutex - гонка данных (RwMuter когда много читателей)
  	var mu sync.Mutex
    counter := 0
    wg.Add(2)
    go func() {
        for i := 0; i < 300_000; i++ {
			mu.Lock()
            counter++ // была гонка!
			mu.Unlock()
        }
        wg.Done()
    }()

    go func() {
        for i := 0; i < 300_000; i++ {
			mu.Lock()
            counter++ // была гонка!
			mu.Unlock()        }
        wg.Done()
    }()




	// Закрываем канал, когда обе горутины закончат
	go func() {
		wg.Wait()
		close(messChan)
	println("gogog", counter)

	}()

	cc := 0
	for range messChan {
		cc++
	}

	println(cc)



}