package app

// WaitForWork blocks until every goroutine started with Go has returned.
func WaitForWork() { work.Wait() }
