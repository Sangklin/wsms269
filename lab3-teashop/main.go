package main

import (
	"log"
	"net/http"

	"teashop/api"
)

func main() {
	shop := NewShop()
	handler := api.NewStrictHandler(shop, nil)
	mux := http.NewServeMux()
	api.HandlerFromMux(handler, mux)

	// แล็บข้อ 6: ครอบ mux ด้วยตัวตรวจคำขอ (request validator)
	// แล้วส่งตัวที่ครอบแล้วให้ ListenAndServe แทน mux

	log.Println("Tea Shop API พร้อมที่ http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
