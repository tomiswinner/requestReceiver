package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
)

var (
	counter int
	mu      sync.Mutex
)

func main() {
	// コマンドライン引数の解析
	host := flag.String("host", "localhost", "Host to bind to")
	port := flag.String("port", "8080", "Port to listen on")
	flag.Parse()

	address := fmt.Sprintf("%s:%s", *host, *port)
	url := fmt.Sprintf("http://%s", address)

	http.HandleFunc("/", requestHandler)

	fmt.Printf("Server starting on %s\n", address)
	fmt.Printf("URL: %s\n", url)
	log.Fatal(http.ListenAndServe(address, nil))
}

func requestHandler(w http.ResponseWriter, r *http.Request) {
	// カウンターをインクリメント
	mu.Lock()
	counter++
	requestNum := counter
	mu.Unlock()

	// リクエストボディを読み取り
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[Request #%d] Error reading body: %v\n", requestNum, err)
		body = []byte("(error reading body)")
	}

	// ログ出力
	fmt.Println("========================================")
	fmt.Printf("Request #%d\n", requestNum)
	fmt.Printf("Method: %s\n", r.Method)
	fmt.Printf("Path: %s\n", r.URL.Path)
	fmt.Printf("Headers:\n")
	for key, values := range r.Header {
		for _, value := range values {
			fmt.Printf("  %s: %s\n", key, value)
		}
	}
	fmt.Printf("Body:\n%s\n", string(body))
	fmt.Println("========================================")

	// レスポンスを返す
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Request received. Total requests: %d\n", requestNum)
}
