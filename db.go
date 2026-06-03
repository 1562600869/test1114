package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var validMemberTypes = map[string]bool{
	"日卡": true,
	"季卡": true,
	"年卡": true,
}

var validMemberStatuses = map[string]bool{
	"有效":   true,
	"过期":   true,
	"挂失":   true,
}

var validTicketTypes = map[string]bool{
	"全天": true,
	"半天": true,
	"夜场": true,
}

func ValidateMemberType(memberType string) error {
	if !validMemberTypes[memberType] {
		return fmt.Errorf("无效的会员类型: %s，有效值为：日卡、季卡、年卡", memberType)
	}
	return nil
}

func ValidateMemberStatus(status string) error {
	if !validMemberStatuses[status] {
		return fmt.Errorf("无效的会员状态: %s，有效值为：有效、过期、挂失", status)
	}
	return nil
}

func ValidateTicketType(ticketType string) error {
	if !validTicketTypes[ticketType] {
		return fmt.Errorf("无效的票种: %s，有效值为：全天、半天、夜场", ticketType)
	}
	return nil
}

func ValidateTicketPrice(price int) error {
	if price <= 0 {
		return fmt.Errorf("价格必须为正整数分")
	}
	return nil
}

type Member struct {
	ID           int64  `json:"id"`
	Nickname     string `json:"nickname"`
	Phone        string `json:"phone"`
	MemberType   string `json:"member_type"`
	ExpireDate   string `json:"expire_date"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

type Ticket struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	TicketType string `json:"ticket_type"`
	Price      int    `json:"price"`
	SoldAt     string `json:"sold_at"`
	Used       bool   `json:"used"`
	UsedAt     string `json:"used_at,omitempty"`
}

type EntryRecord struct {
	ID         int64  `json:"id"`
	MemberID   int64  `json:"member_id,omitempty"`
	TicketID   int64  `json:"ticket_id,omitempty"`
	EntryType  string `json:"entry_type"`
	EntryTime  string `json:"entry_time"`
}

var db *sql.DB

func InitDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS members (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL,
			phone TEXT NOT NULL UNIQUE,
			member_type TEXT NOT NULL,
			expire_date TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT '有效',
			created_at TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS tickets (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			phone TEXT NOT NULL,
			ticket_type TEXT NOT NULL,
			price INTEGER NOT NULL,
			sold_at TEXT NOT NULL,
			used INTEGER NOT NULL DEFAULT 0,
			used_at TEXT
		);

		CREATE TABLE IF NOT EXISTS entry_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			member_id INTEGER,
			ticket_id INTEGER,
			entry_type TEXT NOT NULL,
			entry_time TEXT NOT NULL
		);
	`)
	return err
}

func CreateMember(m *Member) error {
	if err := ValidateMemberType(m.MemberType); err != nil {
		return err
	}
	if err := ValidateMemberStatus(m.Status); err != nil {
		return err
	}
	m.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	result, err := db.Exec(`
		INSERT INTO members (nickname, phone, member_type, expire_date, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, m.Nickname, m.Phone, m.MemberType, m.ExpireDate, m.Status, m.CreatedAt)
	if err != nil {
		return err
	}
	m.ID, err = result.LastInsertId()
	return err
}

func GetMember(id int64) (*Member, error) {
	m := &Member{}
	err := db.QueryRow(`
		SELECT id, nickname, phone, member_type, expire_date, status, created_at
		FROM members WHERE id = ?
	`, id).Scan(&m.ID, &m.Nickname, &m.Phone, &m.MemberType, &m.ExpireDate, &m.Status, &m.CreatedAt)
	return m, err
}

func GetMemberByPhone(phone string) (*Member, error) {
	m := &Member{}
	err := db.QueryRow(`
		SELECT id, nickname, phone, member_type, expire_date, status, created_at
		FROM members WHERE phone = ?
	`, phone).Scan(&m.ID, &m.Nickname, &m.Phone, &m.MemberType, &m.ExpireDate, &m.Status, &m.CreatedAt)
	return m, err
}

func ListMembers() ([]Member, error) {
	rows, err := db.Query(`
		SELECT id, nickname, phone, member_type, expire_date, status, created_at
		FROM members ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []Member{}
	for rows.Next() {
		var m Member
		err := rows.Scan(&m.ID, &m.Nickname, &m.Phone, &m.MemberType, &m.ExpireDate, &m.Status, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, nil
}

func UpdateMember(m *Member) error {
	if err := ValidateMemberType(m.MemberType); err != nil {
		return err
	}
	if err := ValidateMemberStatus(m.Status); err != nil {
		return err
	}
	_, err := db.Exec(`
		UPDATE members SET nickname=?, phone=?, member_type=?, expire_date=?, status=?
		WHERE id=?
	`, m.Nickname, m.Phone, m.MemberType, m.ExpireDate, m.Status, m.ID)
	return err
}

func CreateTicket(t *Ticket) error {
	if err := ValidateTicketType(t.TicketType); err != nil {
		return err
	}
	if err := ValidateTicketPrice(t.Price); err != nil {
		return err
	}
	t.SoldAt = time.Now().Format("2006-01-02 15:04:05")
	result, err := db.Exec(`
		INSERT INTO tickets (name, phone, ticket_type, price, sold_at, used)
		VALUES (?, ?, ?, ?, ?, 0)
	`, t.Name, t.Phone, t.TicketType, t.Price, t.SoldAt)
	if err != nil {
		return err
	}
	t.ID, err = result.LastInsertId()
	return err
}

func GetTicket(id int64) (*Ticket, error) {
	t := &Ticket{}
	var usedAt sql.NullString
	err := db.QueryRow(`
		SELECT id, name, phone, ticket_type, price, sold_at, used, used_at
		FROM tickets WHERE id = ?
	`, id).Scan(&t.ID, &t.Name, &t.Phone, &t.TicketType, &t.Price, &t.SoldAt, &t.Used, &usedAt)
	if usedAt.Valid {
		t.UsedAt = usedAt.String
	}
	return t, err
}

func ListTickets() ([]Ticket, error) {
	rows, err := db.Query(`
		SELECT id, name, phone, ticket_type, price, sold_at, used, used_at
		FROM tickets ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickets := []Ticket{}
	for rows.Next() {
		var t Ticket
		var usedAt sql.NullString
		err := rows.Scan(&t.ID, &t.Name, &t.Phone, &t.TicketType, &t.Price, &t.SoldAt, &t.Used, &usedAt)
		if err != nil {
			return nil, err
		}
		if usedAt.Valid {
			t.UsedAt = usedAt.String
		}
		tickets = append(tickets, t)
	}
	return tickets, nil
}

func ValidateMemberEntry(memberID int64) (bool, string) {
	m, err := GetMember(memberID)
	if err != nil {
		return false, "会员不存在"
	}

	if m.Status != "有效" {
		return false, fmt.Sprintf("会员卡状态异常：%s", m.Status)
	}

	expireTime, err := time.Parse("2006-01-02", m.ExpireDate)
	if err != nil {
		return false, "有效期格式错误"
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if today.After(expireTime) {
		return false, fmt.Sprintf("会员卡已于%s到期", m.ExpireDate)
	}

	return true, ""
}

func RecordMemberEntry(memberID int64) error {
	now := time.Now().Format("2006-01-02 15:04:05")
	_, err := db.Exec(`
		INSERT INTO entry_records (member_id, entry_type, entry_time)
		VALUES (?, 'member', ?)
	`, memberID, now)
	return err
}

func UseTicket(ticketID int64) (bool, string) {
	t, err := GetTicket(ticketID)
	if err != nil {
		return false, "票据不存在"
	}

	if t.Used {
		return false, "票据已使用"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	_, err = db.Exec(`
		UPDATE tickets SET used=1, used_at=? WHERE id=?
	`, now, ticketID)
	if err != nil {
		return false, "更新票据状态失败"
	}

	_, err = db.Exec(`
		INSERT INTO entry_records (ticket_id, entry_type, entry_time)
		VALUES (?, 'ticket', ?)
	`, ticketID, now)
	return err == nil, ""
}

func GetTodayEntryCount() (int, error) {
	today := time.Now().Format("2006-01-02")
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM entry_records
		WHERE DATE(entry_time) = ?
	`, today).Scan(&count)
	return count, err
}

type MonthlyStats struct {
	TicketType string `json:"ticket_type"`
	Count      int    `json:"count"`
	Revenue    int    `json:"revenue"`
}

func GetMonthlyStats() ([]MonthlyStats, error) {
	year, month, _ := time.Now().Date()
	rows, err := db.Query(`
		SELECT ticket_type, COUNT(*) as count, SUM(price) as revenue
		FROM tickets
		WHERE strftime('%Y-%m', sold_at) = ?
		GROUP BY ticket_type
	`, time.Date(year, month, 1, 0, 0, 0, 0, time.Local).Format("2006-01"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []MonthlyStats{}
	for rows.Next() {
		var s MonthlyStats
		err := rows.Scan(&s.TicketType, &s.Count, &s.Revenue)
		if err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, nil
}
