package chanuse

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	sem := make(chan struct{}, 3)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		sem <- struct{}{}
		wg.Add(1)
		go func(i int) {
			defer func() {
				defer wg.Done()
				<-sem
			}()
			fmt.Println("start", i)
			time.Sleep(time.Second)
			fmt.Println("done", i)
		}(i)

	}
	wg.Wait()
}
