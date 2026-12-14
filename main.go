package main

import (
  "net/http"
  "os"
)

func handler(w http.ResponseWriter, r *http.Request) {
    reports := map[string]string{"q1"}
  if !ok
    return
  }
  w.write(data)
}

func main() {
  http.HandleFunc("/report", handler)
  http.ListenAndServe(":8080", nil)
}
