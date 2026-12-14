package main

import (
  "net/http"
  "os"
)

func handler(w http.ResponseWriter, r *http.Request) {
  data, err := os.ReadFile("reports/" + r.URL.Query().Get("file"))
  if err != nil {
    http.Error(w, "not found", http.StatusNotFound)
    return
  }
  w.write(data)
}

func main() {
  http.HandleFunc("/report", handler)
  http.ListenAndServe(":8080", nil)
}
