package main

import (
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

const (
	okxBaseURL = "https://www.okx.com/api/v5/market/index-tickers"
)

func proxyOKXHandler(w http.ResponseWriter, r *http.Request) {
	// 只处理 GET 请求
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析原始请求的查询参数
	queryParams := r.URL.Query()

	// 构建目标 URL
	targetURL, err := url.Parse(okxBaseURL)
	if err != nil {
		log.Printf("Error parsing target URL: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 将查询参数复制到目标 URL
	targetURL.RawQuery = queryParams.Encode()

	// 创建转发请求
	req, err := http.NewRequest(http.MethodGet, targetURL.String(), nil)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// 复制原始请求的头部信息（可选，根据需要）
	req.Header.Set("User-Agent", r.UserAgent())
	if accept := r.Header.Get("Accept"); accept != "" {
		req.Header.Set("Accept", accept)
	}

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error forwarding request: %v", err)
		http.Error(w, "Error forwarding request", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// 设置响应状态码
	w.WriteHeader(resp.StatusCode)

	// 复制响应体
	_, err = io.Copy(w, resp.Body)
	if err != nil {
		log.Printf("Error copying response body: %v", err)
		return
	}
}

func main() {
	// 注册路由
	http.HandleFunc("/crypto/exchang/okx", proxyOKXHandler)

	// 获取端口号，默认为 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting proxy server on port %s", port)
	log.Printf("Proxy endpoint: http://localhost:%s/crypto/exchang/okx?instId=BTC-USD", port)

	// 启动服务器
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
