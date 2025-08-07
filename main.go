package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// STRUCTS

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
}

// Global list of products
var productList []Product

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, `<h1>Hello World</h1>`)
}
func getProducsHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Access-Controll-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "GET" {
		http.Error(w, "Error in Get reques..", 400)
		return
	}

	encoder := json.NewEncoder(w)
	encoder.Encode(productList)
}

func createProducsHandler(w http.ResponseWriter, r *http.Request) {
	var newProduct Product
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Plz send a valid json", 400)
		return
	}
	newProduct.ID = len(productList) + 1
	productList = append(productList, newProduct)
	encode := json.NewEncoder(w)
	encode.Encode(newProduct)
}

func main() {
	mux := http.NewServeMux()
	fmt.Println("Hello World")

	// ROUTES
	mux.HandleFunc("/", helloHandler)
	mux.HandleFunc("/getproducs", getProducsHandler)
	mux.HandleFunc("/createproducs", createProducsHandler)

	// LISTEN
	fmt.Println("Server is running on http://localhost:8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Erorr starting the server..", err)
	}
}

// INITIALIZE PRODUCTS
func init() {
	productList = []Product{
		{ID: 1, Name: "Laptop", Price: 999.99, Description: "High performance laptop"},
		{ID: 2, Name: "Smartphone", Price: 599.99, Description: "Latest model smartphone"},
		{ID: 3, Name: "Headphones", Price: 199.99, Description: "Noise cancelling headphones"},
		{ID: 4, Name: "Keyboard", Price: 49.99, Description: "Mechanical keyboard"},
		{ID: 5, Name: "Mouse", Price: 29.99, Description: "Wireless mouse"},
	}
}
