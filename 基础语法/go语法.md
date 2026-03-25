###  go的指针
不需要解引用，和取地址，类似c语言的引用?

### interface
#### 接口组合

#### 接口实现验证：编译时验证
```go
package main

// 定义接口
type Logger interface {
	Info(msg string)
	Error(msg string)
}

// 尝试实现Logger
type ConsoleLogger struct{}

func (c *ConsoleLogger) Info(msg string) {  // 只实现了Info，遗漏Error
	fmt.Printf("info: %s\n", msg)
}

// 验证：若ConsoleLogger未实现Logger，编译报错
var _ Logger = (*ConsoleLogger)(nil)  // 报错：ConsoleLogger does not implement Logger (missing Error method)

func main() {}
```
#### 接口断言

#### 依赖注入
- 类似与回调函数的原理，或者可以理解成是cpp中的基类指针作为参数的多态思想，把依赖的具体接口解耦出来，将具体的依赖接口作为参数传入。控制反转。
#### 中间件
##### 原生go的中间件实现，依然是类似回调函数的思想，延迟逻辑的处理函数，在handler前后添加中间业务逻辑。
```go
// 中间件：记录请求耗时
func logMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 请求前：记录开始时间
        start := time.Now()
        
        // 调用下一个处理器（可能是中间件或核心逻辑）
        next.ServeHTTP(w, r)
        
        // 请求后：计算耗时
        fmt.Printf("请求 %s 耗时: %v\n", r.URL.Path, time.Since(start))
    })
}

// 核心处理器
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello, World!")
}

func main() {
    // 应用中间件到处理器
    http.Handle("/hello", logMiddleware(http.HandlerFunc(helloHandler)))
    http.ListenAndServe(":8080", nil)
}

// 当访问 /hello 时，输出：
// Hello, World!
// 请求 /hello 耗时: 123.456µs
```

- 函数式选项模式
```go
// 定义中间件类型（函数式接口）
type Middleware func(http.Handler) http.Handler

// 应用多个中间件到处理器
func applyMiddleware(h http.Handler, middlewares ...Middleware) http.Handler {
    for i := len(middlewares) - 1; i >= 0; i-- {
        h = middlewares[i](h)  // 逆序应用中间件
    }
    return h
}

// 使用示例
func main() {
    handler := http.HandlerFunc(helloHandler)
    finalHandler := applyMiddleware(
        handler,
        logMiddleware,
        authMiddleware,
        recoveryMiddleware,
    )
    http.Handle("/", finalHandler)
}
```
#### mock测试


### go面向对象
- struct结构体来定义一个类，但只能有成员变量不能有方法
- func (类名) 方法名() 方法体{} 来定义方法
- 继承：通过组合的方式来实现，通过嵌套struct来实现，类似c++的成员对象
- 多态：通过interface来实现，接口定义了方法签名，不同实现可以有不同的实现
- 访问控制：类的内部是包，小写开头的表示私有，即只能在包内访问，大写开头的表示公开，即可以在包外访问

#### 继承
- 结构体组合
- 接口组合

### 断言
- 万能接口（空接口）interface{}，所以类型都可以传递给它，然后通过断言来判断实际的底层类型
- 语法：value.(type)
- 用途有两种：一种是判断一个接口是否实现了某个接口，另一种是判断一个变量的实际类型是否为某个类型
- 类型开关：switch x.(type) {}，可以根据x的实际类型来执行不同的代码块
  - ```go
    var t interface{}
    t = functionOfSomeType()
    switch t := t.(type) {
    default:
        fmt.Printf("unexpected type %T", t)       // %T prints whatever type t has
    case bool:
        fmt.Printf("boolean %t\n", t)             // t has type bool
    case int:
        fmt.Printf("integer %d\n", t)             // t has type int
    case *bool:
        fmt.Printf("pointer to boolean %t\n", *t) // t has type *bool
    case *int:
        fmt.Printf("pointer to integer %d\n", *t) // t has type *int
    }
    ```
### make
- 专门用于channel，map，slice的初始化，返回类型本身（非指针）

### Goroutine
- Goroutine的GMP模型

### 其他
- golang中只有值传递，使用指针传递的是指针的副本，不过由于指向同一个地址，所以可以修改指针指向的对象的值
变量内置键值对标识对断言和类型转换的支持?

在 Go 语言中，当执行 `ch <- 1` 向 channel 发送数据时，若没有其他 goroutine 同时从该 channel 读取数据，就会导致**发送操作永久阻塞**，进而引发死锁。以下是详细解释：


### 一、channel 的通信机制
Go 的 channel 是**同步通信工具**，其核心特性：
1. **无缓冲 channel（同步 channel）**  
   - 发送操作（`ch <- value`）和接收操作（`<-ch`）必须**同时准备好**，否则发送方或接收方会阻塞。  
   - 示例：`ch := make(chan int)` 创建的是无缓冲 channel，发送和接收必须配对。

2. **有缓冲 channel（异步 channel）**  
   - 当缓冲区未满时，发送操作不会阻塞；当缓冲区不空时，接收操作不会阻塞。  
   - 示例：`ch := make(chan int, 1)` 创建容量为 1 的缓冲 channel，可暂存 1 个元素。


### 二、死锁案例分析
```go
ch := make(chan int)  // 无缓冲 channel
select {
case ch <- 1:  // 发送数据到 channel
}  // 死锁!
```
- **问题根源**：  
  无缓冲 channel 的发送操作需要**立即有接收方准备好**，否则发送方会永久阻塞。  
  在上述代码中：  
  1. 仅执行发送操作 `ch <- 1`，没有任何 goroutine 执行接收操作 `<-ch`。  
  2. `select` 语句中只有一个 case，且该 case 无法完成（无接收方），导致程序阻塞，形成死锁。


### 三、channel 通信的正确姿势
#### 1. 无缓冲 channel 的正确使用（需并发接收）
```go
ch := make(chan int)

// 启动接收方 goroutine
go func() {
    val := <-ch  // 等待接收数据
    fmt.Println("接收到:", val)
}()

// 发送方（主 goroutine）
ch <- 1  // 发送数据，此时接收方已准备好，不会阻塞
fmt.Println("发送成功")
```

#### 2. 使用有缓冲 channel 避免阻塞
```go
ch := make(chan int, 1)  // 容量为 1 的缓冲 channel

// 无需接收方，直接发送（缓冲区未满）
ch <- 1
fmt.Println("发送成功")
```


### 四、死锁的四大必要条件（Go 场景）
1. **互斥条件**：channel 操作（读/写）具有排他性。  
2. **请求与保持条件**：发送方保持对 channel 的占用，等待接收方。  
3. **不剥夺条件**：Go 无法强制中断阻塞的 channel 操作。  
4. **循环等待条件**：在复杂场景中，多个 goroutine 可能互相等待，形成循环依赖。  


### 五、如何避免 channel 死锁
1. **确保配对操作**  
   - 发送前确保有接收方，或使用缓冲 channel 暂存数据。  
   ```go
   ch := make(chan int, 1)  // 有缓冲，可单独发送
   ch <- 1
   ```

2. **添加超时控制**  
   使用 `select` + `time.After` 避免永久阻塞：  
   ```go
   ch := make(chan int)
   select {
   case ch <- 1:
       fmt.Println("发送成功")
   case <-time.After(1 * time.Second):
       fmt.Println("发送超时")
   }
   ```

3. **使用 context 取消操作**  
   在复杂流程中，通过 `context` 主动取消阻塞：  
   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
   defer cancel()

   ch := make(chan int)
   select {
   case ch <- 1:
       fmt.Println("发送成功")
   case <-ctx.Done():
       fmt.Println("操作被取消:", ctx.Err())
   }
   ```


### 关键结论
- **无缓冲 channel 的发送操作必须有接收方配合**，否则会阻塞。  
- **死锁的本质是并发操作中没有正确处理 channel 的读写平衡**。  
- 通过**添加缓冲、并发接收、超时控制**等方式，可有效避免 channel 导致的死锁。  

理解 channel 的同步特性和正确的并发模式，是编写无死锁 Go 程序的基础。


### 父协程结束，子协程会一起结束吗


### 死锁

### 类型断言
#### 与强制类型转换的区别
- 类型断言是对类型的验证和提取
- 强制类型转换是对值的修改，用于创建新类型的值。

#### 类型断言的语法
```go
value.(type)
```
断言失败会导致panic，所以一般这样写：
```go
if value, ok := value.(type); ok {
    // 类型断言成功
} else {
    // 类型断言失败
}
```

#### 断言本质
- 断言成功后，值的静态类型会变为断言的目标类型，只允许调用该类型定义的方法
- 底层的动态类型和值本身保持不变，断言不创建新对象，只是改变访问方式。
- 这种机制使得接口可以安全地 “降级” 为更具体的类型，同时保持类型安全。




#### 注意点
- 当断言类型为指针类型时，需保证底层原始接口值的动态类型也是指针，否则也会断言失败


### defer
#### defer和函数返回值
- defer 在 “返回值赋值” 之后、“函数退出” 之前执行。

Go 语言的 return 语句实际上分为两个步骤：

- 赋值给返回值（若有命名返回参数，则直接赋值；若无，则创建临时变量存储返回值）。
- 执行 defer 函数（如果有）。
- 真正返回（将返回值传递给调用者）。

```go
func f1() (r int) {
    defer func() {
        r++
    }()
    return 0
}
//* 返回值 r 为 1 

func f2() (r int) {
    t := 5
    defer func() {
        t = t + 5
    }()
    return t
}
//* 返回值 r 为 5，return 时将 t 赋值给 r ，之后 defer 对 t 的操作不会影响到返回值 r。

func f3() (r int) {
    defer func(r int) {
        r = r + 5
    }(r)
    return 1
}
//* 返回值 r 为 1，因为defer传入的参数r作为值传递，defer函数对r的操作不会影响到返回值r。如果没有传入r，则为6，因为若 defer 函数未显式接收参数，闭包会捕获并修改外部的命名返回参数。

```

#### defer和变量作用域
```go
type Person struct {
    age int
}

func main() {
    person := &Person{28}

    // 1. 
    defer fmt.Println(person.age)

    // 2.
    defer func(p *Person) {
        fmt.Println(p.age)
    }(person)  

    // 3.
    defer func() {
        fmt.Println(person.age)
    }()

    person.age = 29
}
```
输出为29 29 28
- 1.在注册defer时将person.age的当前值28保存在栈中，当执行到该defer时直接输出栈中的值，不受后续的person.age的修改影响
- 2.将person的地址作为参数传递给匿名函数，受到person.age的修改影响
- 3.defer保存的是闭包，而闭包保存的是变量的引用，执行时取最新值，所以输出29。

### defer, panic, recover

#### **1. defer：延迟执行的“善后处理器”**  
- **作用**：在函数返回前按「后注册先执行」的顺序执行，用于资源释放（如关闭文件）、日志记录等。  
- **特点**：  
  - 即使函数触发 `panic`，defer 仍会执行。  
  - 可修改命名返回参数，影响最终返回值。  


#### **2. panic：程序异常的“中断器”**  
- **作用**：强制中断函数执行，逐层向上传播异常，若未处理则导致程序崩溃。  
- **触发方式**：  
  - 主动调用 `panic()`，标记不可恢复的错误（如配置加载失败）。  
  - 运行时自动触发（如数组越界、空指针解引用）。  


#### **3. recover：异常传播的“拦截器”**  
- **作用**：仅在 defer 中捕获 `panic`，阻止异常向上传播，使程序恢复执行 defer 链后正常退出。  
- **限制**：若不在 defer 中调用，或 panic 已被处理，则返回 `nil`。  


#### **4. 三者的协作逻辑**  
1. **触发 panic** → 停止当前逻辑，按 LIFO 执行 defer。  
2. **defer 中调用 recover** → 捕获 panic，终止异常传播，函数继续执行剩余 defer 后返回。  
3. **无 recover 时** → panic 向上传播，直到程序崩溃并打印调用栈。  


#### **5. 最简代码示例**  
```go
func main() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("捕获 panic:", r)  // recover 拦截 panic
        }
    }()
    panic("程序异常")  // 触发 panic，被 defer 捕获
}
```  
**输出**：`捕获 panic: 程序异常`  

#### **总结**  
- `defer` 是函数的“善后机制”，`panic` 是异常的“触发开关”，`recover` 是异常的“拦截工具”。  
- 合理组合使用：`panic` 快速失败，`defer+recover` 局部恢复，避免程序整体崩溃。

### 空接口
#### interface{}
- 可以接受任意类型，包括基本类型、结构体、函数、指针等。
#### *interface{}是错误的
- 不能用这种写法



### 实例化
#### **是否需要给出所有字段？**
| 实例化方式            | 是否需所有字段 | 示例                        |
| --------------------- | -------------- | --------------------------- |
| 字段顺序初始化        | 是             | `Person{val1, val2, val3}`  |
| 字段名显式初始化      | 否             | `Person{name: "a", age: 1}` |
| `new(结构体名)`       | 否（全零值）   | `new(Person)`               |
| 指针方式+字段名初始化 | 否             | `&Person{name: "a"}`        |

### 闭包
#### 闭包可以改变局部变量的作用域和生命周期，如果该变量被闭包捕获了的话

```go
func outer() func() int {
    x := 0
    return func() int {
        x++
        return x
    }
}

func main() {
    counter := outer()
    println(counter()) // 输出1
    println(counter()) // 输出2
}
counter1 := outer() // 创建第一个闭包，有自己的x
counter2 := outer() // 创建第二个闭包，有独立的x
println(counter1()) // 输出1
println(counter1()) // 输出2
println(counter2()) // 输出1（第二个闭包的x是独立的）
```
闭包函数的一个实例共享一个变量，两次调用counter1()时捕获的x是同一个变量实例，因此它的变化会被保留。


### string
- 不能赋值为nil
- 也不能和nil比较
- 字符串是不可变的，因此字符串的操作都是创建新的字符串，而不是修改原有字符串。

### 切片
- s = s[i:j] 切片操作不会影响原有切片，而是创建新的切片。
- s = a[i:j:k] k-i表示切片容量，j-i表示切片长度。

#### 声明
- s := make([]int, 0, 5) // 声明一个长度为0，容量为5的切片
- s := make([]int, 5) // 声明一个长度为5的切片，容量为5

### type
#### 定义新一个类型
- type Color int
- 定义了一个新的类型Color，底层类型为int，可以添加方法
#### 类型别名
- type MyInt = int
- 和int完全相同，不能添加方法
#### 利用type实现继承
- type Child Parent
- Child拥有Parent的所有方法和属性，但调用Parent的方法时，需要类型转换
#### 不得不使用type的场景
- ctx := context.WithValue(context.Background(), "key", "value")，其中key和value不推荐是go的原生类型

### 缓存
#### 缓存淘汰策略
- LRU
- LFU

#### 缓存陷阱
##### 缓存击穿
- 概念：当一个Key过期后，如果同时有大量请求来访问，这些请求全部都会作用到Database中，造成大量请求集中到Database，造成雪崩效应。
- 解决方案：设置一个分布式锁，只有取到这个锁的Key才会去访问Database。其余未取到锁的Key，则延迟一定时间，比如500ms，时间结束时，获取锁的Key已经将数据写入缓存，可以正常访问。

##### 缓存穿透
- 概念：一个Key在redis和database中都不存在
- 解决方案：将不存在的Key依然加入缓存，但是将value设置为nil；使用布隆过滤器存储所有的Key（布隆过滤器可以在很小的内存存储大量的Key），每次访问Database时先经过布隆过滤器判断Key是否存在 

##### 缓存雪崩
- 产生原因：大量Key设置相同的过期时间，导致某一时刻缓存击穿，大量请求集中到数据库，造成雪崩效应。或者是缓存服务器宕机，导致大量请求无法访问缓存，造成缓存雪崩。
- 解决方案：
  - 设置不同的过期时间，在基础时间上加一个随机偏移量，错开缓存过期时间，避免缓存集中过期。
  - 使用多级缓存，避免单点故障导致缓存雪崩。
  - 使用分布式缓存，避免缓存服务器宕机导致缓存雪崩。
##### 缓存崩溃
  - 概念：缓存服务器宕机，导致所有请求都无法访问缓存，直接访问数据库。
  - 解决方案：熔断降级

### 空结构体的应用
#### 本质：利用空结构体的零开销和不可重复性
- channel同步协程
- 空结构体作为值，实现0开销set
- 空结构体作为键，实现key唯一性和0开销
  - **在Context.WithValue中的应用，注意Context.WithValue是依靠类型断言来实现key的唯一判断的**


### Gin框架
#### ctx.BindJSON()和ctx.ShouldBindJSON()的区别
##### 流数据stream只能读取一次
- http请求的请求体body是流数据，只能读取一次，在ctx.BindJSON()中，会先使用readAll()读取body，然后再使用json.Unmarshal()解析body，之后流数据body就无法再读取了。
- 而ctx.ShouldBindJSON()会现在ctx的rbody字段常识读取请求头body的[]byte数据，然后再使用json.Unmarshal()解析body，如果rbody字段为空，才使用readAll()读取body流数据，然后在将读取到的[]byte数据赋值给rbody字段，之后流数据body就可以再次读取。

### 其他
- 可执行程序的入口点必须是main包中的main函数
- 为初始化的变量一律为其对应的0值，这是go语言中保证安全性的特性
- Go 中所有参数传递都是值传递，即传递的是变量的副本，而非变量本身。这意味着：
   - 对于值类型，传递的是副本，修改副本不会影响原始变量；
   - 对于指针、切片等引用类型，传递的是指针 / 引用的副本（而非指向的数据）。