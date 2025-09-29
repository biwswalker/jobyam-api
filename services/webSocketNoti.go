package services

import (
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

// -----------------------------------------------------
// 1) Struct Client: แทนการเชื่อมต่อ WebSocket ของผู้ใช้ 1 คน
// -----------------------------------------------------

type Client struct {
	UserID   string
	Conn     *websocket.Conn
	userType string // userType สามารถเป็น "jobseeker" หรือ "employer" ได้
}

// -----------------------------------------------------
// 2) Hub: จัดการเก็บ Client หลายๆ คน และส่งข้อความแบบเจาะจง
// -----------------------------------------------------

type Hub struct {
	// map[userID][]*Client => รองรับผู้ใช้คนเดียวหลายแท็บ/หลายอุปกรณ์
	Clients map[string][]*Client

	// channel รับคำสั่งส่งข้อความ (unicast) ไปหา userID เฉพาะ
	Unicast chan UnicastPayload
}

// UnicastPayload: เก็บ userID และ message ที่จะส่ง
type UnicastPayload struct {
	UserID  string
	Message string
}

// NewHub: สร้าง Hub เปล่าๆ
func NewHub() *Hub {
	return &Hub{
		Clients: make(map[string][]*Client),
		Unicast: make(chan UnicastPayload),
	}
}

// Run: รออ่าน channel Unicast เพื่อส่งข้อความให้ user ที่กำหนด
func (h *Hub) Run() {
	for {
		select {
		case payload := <-h.Unicast:
			// ส่งข้อความไปยัง user ที่ระบุใน payload
			if clientList, ok := h.Clients[payload.UserID]; ok {
				for _, c := range clientList {
					err := c.Conn.WriteMessage(websocket.TextMessage, []byte(payload.Message))
					if err != nil {
						log.Println("Error sending message:", err)
						c.Conn.Close()
					}
				}
			} else {
				log.Println("No clients found for user:", payload.UserID)
			}
		}
	}
}

// AddClient: เพิ่ม Client เข้าไปใน Hub
func (h *Hub) AddClient(client *Client) {
	userID := client.UserID
	h.Clients[userID] = append(h.Clients[userID], client)
	log.Printf("User %s connected. Total connections: %d\n", userID, len(h.Clients[userID]))
}

// RemoveClient: เอา Client ออกเมื่อปิดการเชื่อมต่อ
func (h *Hub) RemoveClient(client *Client) {
	userID := client.UserID
	clientList := h.Clients[userID]

	// ลบ client ตัวนี้ออกจาก slice
	for i, c := range clientList {
		if c == client {
			clientList = append(clientList[:i], clientList[i+1:]...)
			break
		}
	}
	// อัปเดต clientList กลับเข้า map
	h.Clients[userID] = clientList

	// ถ้าไม่มี Client ของ user นี้แล้ว ลบ key ออกเพื่อลดขยะ
	if len(h.Clients[userID]) == 0 {
		delete(h.Clients, userID)
	}

	log.Printf("User %s disconnected. Remaining connections: %d\n", userID, len(h.Clients[userID]))
}

// SendMessageToUser: ฟังก์ชันให้ภายนอกเรียกเพื่อส่งข้อความไป user ใด user หนึ่ง
func (h *Hub) SendMessageToUser(userID string, message string) {
	h.Unicast <- UnicastPayload{
		UserID:  userID,
		Message: message,
	}
}

func (h *Hub) SendMessageToAdmins(message string) {
	// สร้าง slice เก็บ userIDs ของ admin ทั้งหมดที่เราจะส่งข้อความไป
	adminUserIDs := make([]string, 0)

	// ตรวจสอบทุก client และค้นหา clients ที่เป็น admin
	for userID, clientList := range h.Clients {
		for _, client := range clientList {
			if client.userType == "admin" {
				// เพิ่ม userID เข้า slice ถ้ายังไม่มี
				found := false
				for _, adminID := range adminUserIDs {
					if adminID == userID {
						found = true
						break
					}
				}
				if !found {
					adminUserIDs = append(adminUserIDs, userID)
				}
			}
		}
	}

	// ส่งข้อความไปยังแต่ละ admin โดยใช้ SendMessageToUser ที่มีอยู่แล้ว
	for _, adminID := range adminUserIDs {
		h.SendMessageToUser(adminID, message)
	}

	// Log จำนวน admin ที่ส่งข้อความไป
	log.Printf("Sent message to %d admin(s)\n", len(adminUserIDs))
}

// -----------------------------------------------------
// 3) WebSocket Handlers
// -----------------------------------------------------

// Upgrader: อัพเกรด HTTP -> WebSocket
var Upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// ใน Production ควรทำ CheckOrigin ให้รัดกุม
		return true
	},
}

// NewWebSocketHandler: สร้าง Handler สำหรับ path /ws
// รับ Hub เข้ามาเพื่อใช้งาน
func NewWebSocketHandler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// อัพเกรด request -> WebSocket
		conn, err := Upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("Error upgrading to websocket:", err)
			return
		}

		// ตรวจสอบ query parameter ทั้ง 2 รูปแบบ (userId และ user_id)
		userID := r.URL.Query().Get("userId")
		if userID == "" {
			userID = r.URL.Query().Get("user_id") // ถ้าไม่มี userId ให้ลองหา user_id
		}

		// ทำความสะอาด userID โดยตัด userType ออก ถ้ามี
		if idx := strings.Index(userID, ",userType="); idx > 0 {
			userID = userID[:idx]
			log.Printf("Cleaned userID to: '%s'", userID)
		}

		// ตรวจสอบ userType ทั้ง 2 รูปแบบ
		userType := r.URL.Query().Get("userType")
		if userType == "" {
			userType = r.URL.Query().Get("user_type") // ถ้าไม่มี userType ให้ลองหา user_type
		}

		// ตรวจสอบว่ามี userID หรือไม่
		if userID == "" {
			conn.WriteMessage(websocket.TextMessage, []byte("Missing user ID in query param"))
			conn.Close()
			return
		}

		// ตรวจสอบและตั้งค่า default สำหรับ userType
		if userType == "" {
			userType = "user" // ถ้าไม่ระบุให้เป็น user โดยค่าเริ่มต้น
		}

		log.Printf("WebSocket connection request: userID='%s', userType='%s'", userID, userType)

		// สร้าง Client โดยเก็บ userID และ userType แยกกัน (ไม่รวมกัน)
		client := &Client{
			UserID:   userID, // เก็บเฉพาะ userID ไม่รวมกับ userType
			Conn:     conn,
			userType: userType,
		}
		// เพิ่ม Client เข้า Hub
		hub.AddClient(client)

		// อ่าน message จาก client แบบ async
		go readLoop(hub, client)
	}
}

// readLoop: รออ่าน message จาก client จนปิด
func readLoop(hub *Hub, client *Client) {
	defer func() {
		// เมื่อ client หลุด ให้ remove ออกจาก hub
		hub.RemoveClient(client)
		client.Conn.Close()
	}()

	for {
		msgType, msg, err := client.Conn.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			return
		}
		if msgType == websocket.TextMessage {
			log.Printf("Received from user %s: %s\n", client.UserID, string(msg))
			// หากต้องการ broadcast หรือทำ logic อื่นก็ทำได้ที่นี่
		}
	}
}
