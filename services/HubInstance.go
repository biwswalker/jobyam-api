package services

var HubInstance *Hub

func init() {
	// สร้าง Hub ตัวเดียวสำหรับทั้งระบบ
	HubInstance = NewHub()
}
