package utils

import (
	"fmt"
	"os"
	"time"
)

func Spinner(done chan bool) {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		fmt.Fprintf(os.Stderr, "\rDone in %f seconds.", duration.Seconds())
	}()
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	i := 0
	for {
		select {
		case <-done:
			return
		default:
			fmt.Fprintf(os.Stderr, "\r%s", frames[i])
			i = (i + 1) % len(frames)
			time.Sleep(100 * time.Millisecond)
		}
	}
}
