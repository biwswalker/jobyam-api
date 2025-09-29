package main

import (
	"fmt"
	"job-connect-api/routes"
	"job-connect-api/services"
	"job-connect-api/utils"
)

func main() {
	// Connect to the database and run migrations
	utils.ConnectDatabase()

	// สร้าง Hub
	// เรียกให้ HubInstance ทำงาน
	go services.HubInstance.Run()

	// ส่ง HubInstance เข้าไปใน router (ถ้าต้องการ)
	r := routes.SetupRouter(services.HubInstance)
	fmt.Println("Server is running on port 8080")
	r.Run()
}
