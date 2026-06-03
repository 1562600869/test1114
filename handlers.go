package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}

func ListMembersHandler(w http.ResponseWriter, r *http.Request) {
	members, err := ListMembers()
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, members, http.StatusOK)
}

func CreateMemberHandler(w http.ResponseWriter, r *http.Request) {
	var m Member
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		errorResponse(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	if m.Nickname == "" || m.Phone == "" || m.MemberType == "" || m.ExpireDate == "" {
		errorResponse(w, "请填写所有必填字段", http.StatusBadRequest)
		return
	}

	if m.Status == "" {
		m.Status = "有效"
	}

	if err := CreateMember(&m); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, m, http.StatusCreated)
}

func UpdateMemberHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/members/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		errorResponse(w, "无效的会员ID", http.StatusBadRequest)
		return
	}

	var m Member
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		errorResponse(w, "无效的请求数据", http.StatusBadRequest)
		return
	}
	m.ID = id

	if err := UpdateMember(&m); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, m, http.StatusOK)
}

func ListTicketsHandler(w http.ResponseWriter, r *http.Request) {
	tickets, err := ListTickets()
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, tickets, http.StatusOK)
}

func CreateTicketHandler(w http.ResponseWriter, r *http.Request) {
	var t Ticket
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		errorResponse(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	if t.Name == "" || t.Phone == "" || t.TicketType == "" {
		errorResponse(w, "请填写所有必填字段", http.StatusBadRequest)
		return
	}

	if err := CreateTicket(&t); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}
	jsonResponse(w, t, http.StatusCreated)
}

func ValidateMemberEntryHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MemberID int64 `json:"member_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	valid, reason := ValidateMemberEntry(req.MemberID)
	if !valid {
		jsonResponse(w, map[string]interface{}{
			"valid":  false,
			"reason": reason,
		}, http.StatusOK)
		return
	}

	if err := RecordMemberEntry(req.MemberID); err != nil {
		errorResponse(w, "记录入场失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	m, _ := GetMember(req.MemberID)
	jsonResponse(w, map[string]interface{}{
		"valid":   true,
		"member":  m,
		"message": "入场成功",
	}, http.StatusOK)
}

func UseTicketHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TicketID int64 `json:"ticket_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		errorResponse(w, "无效的请求数据", http.StatusBadRequest)
		return
	}

	success, reason := UseTicket(req.TicketID)
	if !success {
		jsonResponse(w, map[string]interface{}{
			"success": false,
			"reason":  reason,
		}, http.StatusOK)
		return
	}

	t, _ := GetTicket(req.TicketID)
	jsonResponse(w, map[string]interface{}{
		"success": true,
		"ticket":  t,
		"message": "验票成功",
	}, http.StatusOK)
}

func TodayEntryCountHandler(w http.ResponseWriter, r *http.Request) {
	count, err := GetTodayEntryCount()
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, map[string]int{"count": count}, http.StatusOK)
}

func MonthlyStatsHandler(w http.ResponseWriter, r *http.Request) {
	stats, err := GetMonthlyStats()
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonResponse(w, stats, http.StatusOK)
}
