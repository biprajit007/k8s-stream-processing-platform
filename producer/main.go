package main
import (
  "encoding/json"; "fmt"; "math/rand"; "time"
)
func main(){
  for i:=0;i<5;i++{
    payload,_:=json.Marshal(map[string]interface{}{"id":i+1,"value":rand.Intn(100),"ts":time.Now().Format(time.RFC3339)})
    fmt.Println(string(payload)); time.Sleep(1*time.Second)
  }
}
