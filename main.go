package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    // Set response header
    w.Header().Set("Content-Type", "text/html")

    // Write HTML content
    fmt.Fprintln(w, `
    <!DOCTYPE html>
    <html>
    <head>
        <title>Hello</title>
        <style>
            body {
                background-color: blue;
                color: white;
                font-family: Arial, sans-serif;
                text-align: center;
                padding-top: 50px;
            }
        </style>
    </head>
    <body>
        <h1>Welcome to mywork!</h1>
    </body>
    </html>
`)

}


func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Starting server at :8080")
	http.ListenAndServe(":8080", nil)
}
