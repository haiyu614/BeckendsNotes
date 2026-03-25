### Slice
- 切片/动态数组
### 底层实现
```go
type Slice struct {
    data []T
    cap  int
    len  int
}
``` 

### 拷贝细节
- 拷贝时，拷贝的是结构体，底层数组共用

### append的细节
- append时，只是在内存空间上，追加一个元素到一个slice后面，并不会影响被追加的slice的底层数组，除非追加后赋值给被追加数组
- append同样是共享底层数组
- 例子
```go
arr1 := make([]int, 0, 4)
arr1 = append(arr1, 1)
arr2 := append(arr1, 2)
arr3 := append(arr1, 3)
arr1[0] = 10
fmt.Println(arr1) // [10 1]
fmt.Println(arr2) // [10 1 3]
fmt.Println(arr3) // [10 1 3]
```
可以看到，arr2和arr3都是[1, 3]，append(arr1, 2)并不会改变arr1，在arr3 := append(arr1, 3)，arr1仍然是[1]，因此3就将2覆盖了



