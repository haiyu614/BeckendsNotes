package main
import (
  "fmt"
)

func testDefer() func() {
  fmt.Println("立刻执行")
  return func() {
    fmt.Println("延迟执行1")
  }
}
func main() {
  defer testDefer()() // 延迟执行
  defer func() {
    fmt.Println("延迟执行2")
  }()
  fmt.Println("正常执行")
}