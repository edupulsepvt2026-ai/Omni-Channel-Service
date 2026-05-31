package main

import (
    "encoding/json"
    "fmt"
)

func main() {
    var req struct {
        Kind    string `json:"kind"`
        Subject string `json:"subject"`
        Body    string `json:"body"`
        Messages []map[string]any `json:"messages"`
    }
    jsonData := []byte(`{
      "kind": "email",
      "subject": "Weekly update",
      "body": "Hello, this is the email body for all recipients.",
      "messages": [
        { "to": "chandhruchan3@gmail.com" },
        { "to": "chandhruchan3@gmail.com" },
        { "to": "chandhruchan3@gmail.com" }
      ]
    }`)
    if err := json.Unmarshal(jsonData, &req); err != nil {
        panic(err)
    }
    payload := map[string]any{"subject": req.Subject, "body": req.Body}
    if len(req.Messages) > 0 {
        messages := make([]any, 0, len(req.Messages))
        for _, m := range req.Messages {
            messages = append(messages, map[string]any{
                "to":      m["to"],
                "message": m["message"],
            })
        }
        payload["messages"] = messages
    } else {
        payload["to"] = req.Kind
        payload["message"] = req.Subject
    }
    fmt.Printf("payload = %#v\n", payload)
    if messages, ok := payload["messages"].([]any); ok {
        fmt.Println("messages is []any, len", len(messages))
        for idx, item := range messages {
            fmt.Printf("item %d type %T %#v\n", idx, item, item)
            msg, ok := item.(map[string]any)
            fmt.Println("as map ok", ok)
            if ok { fmt.Println(msg["to"], msg["message"])
            }
        }
    } else {
        fmt.Println("messages assertion failed", payload["messages"])
    }
}
