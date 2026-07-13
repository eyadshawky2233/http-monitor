// HTTP Monitor - checks website status every N seconds
// go run monitor.go <url> <interval_sec>
package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run monitor.go <url> <interval_sec>")
		return
	}
	url := os.Args[1]
	sec, _ := strconv.Atoi(os.Args[2])
	if sec < 1 {
		sec = 5
	}

	fmt.Printf("Monitoring %s every %ds\n", url, sec)
	for {
		start := time.Now()
		resp, err := http.Get(url)
		elapsed := time.Since(start)

		if err != nil {
			fmt.Printf("[%s] DOWN - %v\n", time.Now().Format("15:04:05"), err)
		} else {
			status := resp.StatusCode
			icon := "OK"
			if status >= 400 {
				icon = "ERR"
			}
			fmt.Printf("[%s] %s %d (%dms)\n", time.Now().Format("15:04:05"), icon, status, elapsed.Milliseconds())
			resp.Body.Close()
		}
		time.Sleep(time.Duration(sec) * time.Second)
	}
}
