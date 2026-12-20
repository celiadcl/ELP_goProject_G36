package imgproc

import "sync"

// ParallelRows découpe les h lignes en `workers` bandes
// et traite chaque bande dans sa propre goroutine.
func ParallelRows(h, workers int, fn func(y0, y1 int)) {
	if workers < 1 {
		workers = 1
	}
	if workers > h {
		workers = h
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		y0 := i * h / workers
		y1 := (i + 1) * h / workers
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn(y0, y1)
		}()
	}
	wg.Wait()
}