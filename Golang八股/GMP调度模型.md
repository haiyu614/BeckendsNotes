### GMP调度模型
#### 基本模型
- G：goroutine协程
- M：machine系统线程
- P：processor逻辑处理器，是G和M之间的桥梁

#### 调度逻辑
- M必须绑定P才能执行G，每个P维护一个自己的本地G队列（长度256），M从P的本地队列取G来执行。当本地队列为空时，M会依次从全局队列、网络轮询器（netpoll）、其它P队列中窃取（work-stealing机制）G来执行。
- 这个模型能让Go在少量线程上调度海量goroutine，是Go高并发的基础。

#### Go scheduler
- Go scheduler是Go运行时的协程调度器，负责在系统线程上调度执行goroutine，是Go运行时的一部分，内嵌在Go程序中，和程序一起运行。
- 主要工作：
  - 决定goroutine在哪个线程上运行，如何上下文切换。
  - scheduler的核心是`findRunnable()` + `schedule()`，在无限循环中寻找可运行的goroutine，找到后通过`execute()`切换到该goroutine执行，goroutine主动让出或被抢占时再回到调度循环。

#### 调度策略：抢占式调度
- Go会启动一个线程（不需要绑定P），一直运行`sysmon`函数，这个函数运行在M上。它周期性巡检所有P，通过P找到M、再找到正在运行的G，若发现G运行超过10ms，会将G的`preempt`置为true（同时`stackguard0 = stackPreempt`），表示需要被抢占。
- Go1.14之前（协作式抢占）：
  - 在G调用函数（函数序言的栈溢出检查会顺带检查抢占标记）时，才会检查G是否需要被抢占；如果需要，则将自己与M分离、推入全局队列，抢占完成。
  - 缺点是，goroutine执行一个大循环但不包含任何函数调用时不会被抢占，导致其他的G调度延迟（严重时连GC都无法STW）。
- Go1.14之后（信号异步抢占）：
  - sysmon检测到G运行超过10ms，会调用`signalM`向G所在的M发送`SIGURG`信号；M收到信号后进入`sighandler`，通过修改信号上下文把PC指向`asyncPreempt`（并保存全部寄存器现场），相当于在循环中间凭空插了一次函数调用。
  - G随即执行`asyncPreempt` → `asyncPreempt2`：若`gp.preemptStop`（GC需要停掉这个G）则走`mcall(preemptPark)`把G挂起；否则走`mcall(gopreempt_m)` → `goschedImpl`，将G置为`_Grunnable`、与M分离后放入**全局运行队列**，M回到`schedule()`继续调度下一个G。

#### 发生调度的时机
- 主动让出：`runtime.Gosched()`
- 阻塞等待：channel收发、select、sync原语（Mutex/RWMutex/WaitGroup/Cond）、`time.Sleep`、网络IO → `gopark`
- 系统调用 / cgo调用 → `entersyscall` / `exitsyscall`
- 创建与唤醒：`go`关键字（newproc，新G优先放`runnext`）、`goready`唤醒被阻塞的G（唤醒者可能顺带`wakep`启动新M）
- G执行结束：`goexit` 销毁G，M回到调度循环
- 抢占：sysmon时间片超过10ms、GC需要STW或栈扫描、栈扩展时检查到`stackPreempt`

#### M寻找可用G的过程（findRunnable）
1. 先取P的`runnext`（优先级最高，用于IO唤醒/新创建的G插队）
2. 取P的本地队列（256长度环形队列，`runqget`从runqhead取）
3. 每调度61次，强制先看一次**全局队列**，并按`len(grq)/GOMAXPROCS+1`（最多一半）批量搬一批到本地队列，防止全局队列饥饿
4. 查全局队列（`globrunqget`）
5. 非阻塞查netpoll，取回IO事件就绪的G
6. work-stealing：随机选一个起点遍历其他P，从某个P的本地队列**偷一半**的G
7. 再查一轮全局队列 / netpoll / GC与定时器到期任务
8. 仍无G可跑：M与P解绑（P置`_Pidle`放入空闲P链表），M先自旋（spinning，最多GOMAXPROCS个自旋M）再`stopm`休眠，被唤醒后重试

#### GMP能不能去掉P
- 能，但不是好设计。Go1.0就是GM模型（只有全局队列 + 一把全局锁），Go1.1引入P。
- 去掉P的问题：
  1. 所有M抢一把全局队列锁，多核下锁竞争严重；
  2. 没有本地队列，无法实现work-stealing，G在M之间乱跳，缓存局部性差；
  3. M阻塞（系统调用）时，它手上剩余的G无法交给其他线程执行，只能新建/切换线程，线程数爆炸；
  4. 无法天然表达并行度（GOMAXPROCS）。
- P的本质：一组"运行G所需资源"的载体——本地runq、`mcache`（内存分配免锁）、defer池、定时器堆、GC相关状态。有了P，调度才能做到锁竞争低、局部性好、并行度可控。

#### m0
- 程序启动时由汇编`rt0_go`创建的主线程，编号0，对应全局变量`m0`，静态分配在.data段，不在堆上。
- 职责：执行`schedinit`做运行时初始化 → 创建main goroutine → `mstart`进入调度循环执行`main.main`；并负责拉起`sysmon`（`newm(sysmon, nil)`）。
- `m0.g0 = g0`，即m0的调度栈就是全局的`g0`。

#### g0
- 每个M都有且只有一个`g0`，它是**调度用的栈**，不是普通goroutine：使用系统栈（固定8KB、不可增长），不参与调度、不在任何runq里。
- 调度器代码（`schedule`/`findRunnable`/`newproc`/栈扩容/`mcall`等）都跑在g0栈上；通过`systemstack()`或`mcall()`在用户G栈与g0栈之间切换，函数末尾的`gogo`负责切回目标G。
- 普通G里也有`g.m.g0`字段，用来找到自己M的调度栈；另有`gsignal`栈专门处理信号。
- 为什么需要g0：调度动作必须有一块"不属于任何G"的中立栈，否则G被换下时自己的栈可能被回收/扫描，无法安全完成上下文切换。

#### 协作式调度
- 协作式场景：栈扩展、Channel、Sync原语阻塞、netpoller网络IO、主动sleep、系统调用等
- 流程：
  - G主动将状态由`_Grunning`切换为`_Gwaiting` 或 `_Grunnable` 或 `_Gsyscall`
  - 协作式让出时，M不一定与P分离：只有当G进入`_Gwaiting`（如Channel阻塞）或`_Gsyscall`（系统调用）时，M才会与P解绑；若G只是`_Grunnable`（如`Gosched()`），M仍绑定P，直接调用`schedule()`获取新G执行。
  - 若P与M分离，M调用`schedule()`函数，进入调度循环
  - 系统调用时，M和P分离，但M和G依然绑定，因为G需要M来进行系统调用；当系统调用结束时，M优先寻找空闲的P，有的话就直接拿过来继续执行G，没有的话就将G放入全局队列，M进入空闲状态。
  - 其他情况，M和P分离后，G自己阻塞住，P寻找新的M，M直接进入空闲状态。
  - 系统调用P和M分离流程：P进入`_Psyscall`状态，当sysmon发现P处于`_Psyscall`状态，为P寻找一个空闲的M，将P与M绑定

#### 抢占式调度的流程
- 编译时对函数序言插入检查代码
- sysmon后台线程轮询检查所有P，通过P指向M，M指向正在运行的G，若G运行超过10ms，则设置G的`preempt`为true，表示需要被抢占
- 每次函数调用前都会检查G的`preempt`，如果为true，则执行调度函数：
  - 对于处于长循环、无函数调用的G，直接发送信号到M；M收到信号后，先修改G的执行上下文（如PC寄存器指向`asyncPreempt`函数），让G从循环中跳转到安全点后，检查G的`preempt`，如果为true，执行调度函数：保留G的上下文，将G移入全局队列，然后执行下个G
  - 对于有函数调用的G，将`preempt`设置为true即可，后续当G执行到函数调用点（安全点）时，就会触发调度

#### 发生阻塞时的调度
- 用户态阻塞（channel/sync/select/Sleep）：`gopark` → G置`_Gwaiting`并解绑M，M继续`schedule()`取下一个G执行；唤醒时`goready`把G置`_Grunnable`放入唤醒者P的`runnext`（本地队列满则降级到全局队列），必要时`wakep`唤醒/新建M。
- 系统调用：`entersyscall`（G→`_Gsyscall`，M与P解绑，P置`_Psyscall`，但M与G仍绑定）→ `exitsyscall`：优先抢回原P，其次从空闲P列表取一个，都没有则把G放入全局队列、M进入休眠。
  - sysmon兜底（retake）：巡检到P处于`_Psyscall`时，若P本地队列为空且已有自旋M/空闲P（说明暂时没别的活儿），最多容忍约10ms；否则立即`handoffp`给空闲M接管，原M退出系统调用时只能把G塞进全局队列。
- 网络IO：G挂到netpoller（epoll/kqueue）上等待，M和P**不解绑也不阻塞**，继续执行其他G；就绪的G由`findRunnable`里的`netpoll(0)`或sysmon取回并`goready`。这就是Go的网络IO不会吃满线程的原因。
- cgo调用：走类似系统调用的路径，M阻塞在C代码里，P被摘走交给其他M。
- GC：需要STW或栈扫描时，通过`preemptStop`抢占所有G，走`preemptPark`挂起。
