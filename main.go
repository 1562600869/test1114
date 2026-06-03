package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := flag.Int("port", 6294, "服务器端口")
	flag.Parse()

	if err := InitDB("ski_resort.db"); err != nil {
		fmt.Printf("数据库初始化失败: %v\n", err)
		os.Exit(1)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "index.html")
		} else {
			http.NotFound(w, r)
		}
	})

	http.HandleFunc("/api/members", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ListMembersHandler(w, r)
		case http.MethodPost:
			CreateMemberHandler(w, r)
		default:
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/members/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			UpdateMemberHandler(w, r)
		} else {
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/tickets", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			ListTicketsHandler(w, r)
		case http.MethodPost:
			CreateTicketHandler(w, r)
		default:
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/validate-member", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ValidateMemberEntryHandler(w, r)
		} else {
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/use-ticket", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			UseTicketHandler(w, r)
		} else {
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/stats/today", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			TodayEntryCountHandler(w, r)
		} else {
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/stats/monthly", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			MonthlyStatsHandler(w, r)
		} else {
			errorResponse(w, "不支持的方法", http.StatusMethodNotAllowed)
		}
	})

	fmt.Printf("滑雪场会员和票务管理系统启动成功\n")
	fmt.Printf("访问地址: http://localhost:%d\n", *port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", *port), nil); err != nil {
		fmt.Printf("服务器启动失败: %v\n", err)
		os.Exit(1)
	}
}
