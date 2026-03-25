### GMP调度模型
#### 基本模型
- G：goroutine协程
- M：machine系统线程
- P：processor逻辑处理器，是G和M之间的桥梁

#### 调度逻辑
- M必须绑定P才能执行G，每个P维护一个自己的本地G队列（长度256），M从P的本地队列取G来执行。当本地队列为空时，M会一次从全局队列，网络轮询器（netpoll），其它P队列中窃取（qork-stealing机制）G来执行。
- 这个模型能让Go在少量线程上调度海量goroutine，是Ho高并发的基础

#### Go scheduler
- Go scheduler是Go运行时的协程调度器，负责在系统线程上调度执行goroutine，是Go运行时的一部分，内嵌阿紫Go程序中，和程序一起运行。
- 主要工作：
  - 决定goroutine在哪个线程上运行，如何上下文切换。
  - scheduler的核心是schedule()函数，在无限循环中寻找可运行的goroutine，找到后通过execute()函数在切换到goroutine执行，groutine主动让出活被抢占时再回到调度循环。


#### 调度策略：抢占式调度
- Go会启动一个线程，一直运行`sysmon`函数，这个函数运行在M上，当发现M运行一个G超过了10ms，会将G的内部参数`premmpt`设置为true，表示需要被抢占。
- Go1.14之前：
  - 在G调用函数时，才会检查G是否需要被抢占，如果需要，则将自己与M分离推入全局队列，抢占完成
  - 缺点是，goroutine执行一个大循环但不包括任何函数调用，不会被抢占，导致其他的G调度延迟。
- Go1.14之后：
  - 使用信号异步抢占，当sysmon检测到G运行超过10ms，会向G所在的M发送信号，M收到信号后


#### 发生调度的时机



#### M寻找可用G的过程



#### GMP能不能去掉P


#### m0

#### g0


#### 协作式调度
协作式场景：栈扩展，Channel，Sync原语阻塞，netpoller网络IO，主动sleep，系统调用等
流程：
- G主动将状态由`_Grunning`切换为`_Gwaiting` 或者 `_Grunnable` 或者 `_Gsyscall`

协作式让出时，M 不一定与 P 分离，只有当 G 进入_Gwaiting（如 Channel 阻塞）或_Gsyscall（系统调用）时，M 才会与 P 解绑；若 G 只是_Grunnable（如Gosched()），M 仍绑定 P，直接调用schedule()获取新 G 执行。

若P与M分离，M调用schedule()函数，进入调度循环

系统调用时，M和P分离，但M和G依然绑定，因为G需要M来进行系统调用，当系统调用结束时，M优先寻找空闲的P，有的话就直接拿过来继续执行G，没有的话就将G放入全局队列，M进入空闲状态
其他情况，M和P分离后，G自己阻塞住，P寻找新的M，M直接进入空闲状态

系统调用P和M分离流程：P进入`_Psyscall`状态，当sysmon发现P处于`_Psyscall`状态，为P寻找一个空闲的M，将P与M绑定

#### 抢占式调度的流程
编译时对函数序言插入检查代码
sysmon后台线程轮询检查所有P，通过P指向M，M指向正在运行的G，若G运行超过10ms，则设置G的preempt为true，表示需要被抢占
每次函数调用前都会检查G的preempt，如果为true，则执行调度函数：
- 对于处于长循环，无函数调用的G，直接发送信号到M，M收到信号后，先修改 G 的执行上下文（如 PC 寄存器指向asyncPreempt函数），让 G 从循环中跳转到安全点后，检查G的preempt，如果为true，执行调度函数：保留G的上下文，将G移入本地队列末尾或者全局队列，然后执行下个G
- 对于有函数调用的G，将preempt设置为true即可，后续当G执行到函数调用点（安全点）时，就会触发调度



#### 发生阻塞时的调度