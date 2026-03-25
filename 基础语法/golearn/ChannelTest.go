package main

import (
    "fmt"
    "sync"
)

func main() {
    ch := make(chan int, 5) // 有缓冲channel
    var wg sync.WaitGroup

    // 向channel中写入5个数据
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch) // 关闭channel，避免接收方永久阻塞

    // 启动10个协程同时读取channel
    wg.Add(10)
    for i := 0; i < 10; i++ {
        go func(id int) {
            defer wg.Done()
            for num := range ch { // 循环接收，直到channel关闭
                fmt.Printf("协程%d 读取到: %d\n", id, num)
            }
        }(i)
    }

    wg.Wait()
}