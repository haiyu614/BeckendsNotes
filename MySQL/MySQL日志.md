### undo log
#### 存储引擎层实现，只有InnoDB支持
#### 作用
- 保障事务的原子性，即用来进行事务的回滚
- MVCC（多版本并发控制）
  - ReadView + undo log实现MVCC
#### 何时写入
- 每当 InnoDB 引擎对一条记录进行操作（修改、删除、新增）时，要把回滚时需要的信息都记录到 undo log 里。
- 一条记录的每一次更新操作产生的 undo log 格式都有一个 roll_pointer 指针和一个 trx_id 事务id：
  - 通过 trx_id 可以知道该记录是被哪个事务修改的；
  - 通过 roll_pointer 指针可以将这些 undo log 串成一个链表，这个链表就被称为版本链；
#### 何时刷盘
- undo log 和数据页（即普通的写入数据）的刷盘策略是一样的，都需要通过 redo log 保证持久化。
- undo log和数据页都是先写入Buffer Pool。
  - 当读取数据时，如果数据存在于 Buffer Pool 中，客户端就会直接读取 Buffer Pool 中的数据，否则再去磁盘中读取。
  - 当修改数据时，如果数据存在于 Buffer Pool 中，那直接修改 Buffer Pool 中数据所在的页，然后将其页设置为脏页（该页的内存数据和磁盘上的数据已经不一致），为了减少磁盘I/O，不会立即将脏页写入磁盘，后续由后台线程选择一个合适的时机将脏页写入到磁盘。
- Buffer Pool结构
![alt text](static/bufferpool内容.drawio.webp)


### redo log
- redo log 是 Innodb 存储引擎实现的日志
#### 作用
- 保障事务的**持久性**，redo log 是**物理日志**，记录了某个数据页做了什么修改，比如对 XXX 表空间中的 YYY 数据页 ZZZ 偏移量的地方做了AAA 更新
- WAL （Write-Ahead Logging）技术：WAL 技术指的是， MySQL 的写操作并不是立刻写到磁盘上，而是先写日志，然后在合适的时间再写到磁盘上。
- redo log 要写到磁盘，数据也要写磁盘，为什么要多此一举呢？原因是将写操作从「随机写」变成了「顺序写」，提升 MySQL 写入磁盘的性能。直接将数据写磁盘是随机写，开销更大，而将redo log写到磁盘是顺序写，开销更小。

#### 何时写入
- 实际上， 执行一个事务的过程中，产生的 redo log 也不是直接写入磁盘的，因为这样会产生大量的 I/O 操作，而且磁盘的运行速度远慢于内存。
- redo log 也有自己的缓存—— redo log buffer，每当产生一条 redo log 时，会先写入到 redo log buffer，这是独立于buffer pool的一块缓冲区。
#### 何时刷盘
- 单独执行一个更新语句的时候，InnoDB 引擎会自己启动一个事务，在执行更新语句的过程中，生成的 redo log 先写入到 redo log buffer 中，*然后等事务提交的时候*，再将缓存在 redo log buffer 中的 redo log 按组的方式「顺序写」到磁盘。
#### InnoDB 3种刷盘策略
- 由参数 innodb_flush_log_at_trx_commit 参数控制，可取的值有：0、1、2，默认值为 1，这三个值分别代表的策略如下：
  - 当设置该参数为 0 时，表示每次事务提交时 ，还是将 redo log 留在 redo log buffer 中 ，该模式下在事务提交时**不会主动触发写入磁盘**的操作。
  - 当设置该参数为 1 时，表示**每次事务提交**时，都将缓存在 redo log buffer 里的 redo log 直接持久化到磁盘，这样可以保证 MySQL 异常重启之后数据不会丢失。
  - 当设置该参数为 2 时，表示每次事务提交时，都只是把缓存在 redo log buffer 里的 redo log 写到 **redo log 文件**，注意写入到「 redo log 文件」并不意味着写入到了磁盘，因为操作系统的文件系统中有个 Page Cache（如果你想了解 Page Cache，可以看这篇 (opens new window)），Page Cache 是专门用来缓存文件数据的，所以写入「 redo log文件」意味着写入到了*操作系统的文件缓存*。
- 3种刷盘策略对比：
  - 数据安全性：参数 1 > 参数 2 > 参数 0
  - 写入性能：参数 0 > 参数 2> 参数 1

#### redo log 文件（文件缓存）
##### redo log 文件结构
- 默认情况下， InnoDB 存储引擎有 1 个重做日志文件组（ redo log Group），「重做日志文件组」由有 2 个 redo log 文件组成，这两个 redo 日志的文件名叫 ：ib_logfile0 和 ib_logfile1 。
- 在重做日志组中，每个 redo log File 的大小是固定且一致的，假设每个 redo log File 设置的上限是 1 GB，那么总共就可以记录 2GB 的操作。
- 重做日志文件组是以循环写的方式工作的，从头开始写，写到末尾就又回到开头，相当于一个环形。
##### redo log 文件写满了怎么办
![alt text](static/checkpoint.webp)
- writepos 是接下来的文件写入位置
- checkpoint 是已经写到磁盘的位置，接下来需要刷盘的位置从 checkpoint 开始
- writepos 顺时针到 checkpoint 之间的位置就是空闲位置，可以写入 redo log
- 如果 write pos 追上了 checkpoint，就意味着 redo log 文件满了，这时 MySQL 不能再执行新的更新操作，也就是说 MySQL 会被**阻塞**（因此所以针对并发量大的系统，适当设置 redo log 的文件大小非常重要），此时会停下来将 Buffer Pool 中的脏页刷新到磁盘中，然后标记 redo log 哪些记录可以被擦除，接着对旧的 redo log 记录进行擦除，等擦除完旧记录腾出了空间，checkpoint 就会往后移动（图中顺时针），然后 MySQL 恢复正常运行，继续执行新的更新操作。
##### 为什么要默认设置两个 redo log 文件
- 循环交替写入：2 个文件会被标记为 “当前活跃文件” 和 “待回收文件”。当第一个文件写满后，InnoDB 会切换到第二个文件继续写入；
- 后台回收旧日志：在切换文件的同时，InnoDB 会通过 Checkpoint 机制，将第一个文件中 “已刷盘到数据文件（.ibd）的旧日志” 标记为可覆盖。后续再次写满第二个文件时，会切换回第一个文件，覆盖旧日志，以此循环；
- 避免无限膨胀：如果只设计 1 个文件，写满后需要暂停写入等待回收，会导致事务阻塞；若不回收则文件会无限增大，最终耗尽磁盘空间。2 个文件的 “交替写入 + 后台回收” 可实现无阻塞的持续日志记录。
### binlog
- binlog 是 MySQL 的 Server 层实现的日志，所有存储引擎都可以使用
#### 作用
- 保障数据的一致性，即用来进行数据恢复
- **主从复制**

#### 何时写入
- 事务执行过程中，先把日志写到 binlog cache（Server 层的 cache），事务提交的时候，再把 binlog cache 写到 binlog 文件中。
- 每个线程有自己 binlog cache，但是共用同一份 binlog 文件

#### 何时刷盘
- MySQL提供一个 sync_binlog 参数来控制数据库的 binlog 刷到磁盘上的频率：
  - sync_binlog = 0 的时候，表示每次提交事务都只 write，不 fsync，后续交由操作系统决定何时将数据持久化到磁盘
  - sync_binlog = 1 的时候，表示每次提交事务都会 write，然后马上执行 fsync
  - sync_binlog =N(N>1) 的时候，表示每次提交事务都 write，但累积 N 个事务后才 fsync

### 两阶段提交
#### 作用
- 保证 redo log 和 binlog 的数据一致性
- 事务提交后，redo log 和 binlog 都要持久化到磁盘，但是这两个是独立的逻辑，可能出现半成功的状态，这样就造成两份日志之间的逻辑不一致。
- 如果redo log 和 bin log 数据不一致，MySQL宕机重启后，主节点根据redo log恢复数据，从节点根据binlog同步数据，就会造成主从数据不一致。
#### 两阶段提交的过程
![alt text](static/两阶段提交.drawio.webp)
- 「准备（Prepare）阶段」和「提交（Commit）阶段」
  - prepare 阶段：将 XID（内部 XA 事务的 ID） 写入到 redo log，同时将 redo log 对应的事务状态设置为 prepare，然后将 redo log 持久化到磁盘（innodb_flush_log_at_trx_commit = 1 的作用）；
  - commit 阶段：把 XID 写入到 binlog，然后将 binlog 持久化到磁盘（sync_binlog = 1 的作用），接着调用引擎的提交事务接口，将 redo log 状态设置为 commit，此时该状态（commit状态成功刷盘的话，当恢复时可以不再检查binlog的XID）并不需要持久化到磁盘，只需要 write 到文件系统的 page cache 中就够了，因为只要 binlog 写磁盘成功，就算 redo log 的状态还是 prepare 也没有关系，一样会被认为事务已经执行成功
-  MySQL 重启后会按顺序扫描 redo log 文件，碰到处于 prepare 状态的 redo log，就拿着 redo log 中的 XID 去 binlog 查看是否存在此 XID，对于处于 prepare 阶段的 redo log，即可以提交事务，也可以回滚事务，这取决于是否能在 binlog 中查找到与 redo log 相同的 XID，如果有就提交事务，如果没有就回滚事务。这样就可以保证 redo log 和 binlog 这两份日志的一致性了。
#### 深入理解
-  MySQL 的两阶段提交（对应 XA 事务协议的简化实现）通过严格的顺序控制和状态校验，将 redo log 与 binlog 的刷盘过程 “逻辑绑定”，但两者的物理刷盘操作本身仍是独立的 I/O 行为，不是"真正的原子操作"
  

### 组提交
#### 背景：两阶段提交的问题
- 磁盘 I/O 次数高：对于“双1”配置，每个事务提交都会进行两次 fsync（刷盘），一次是 redo log 刷盘，另一次是 binlog 刷盘。
- 锁竞争激烈：两阶段提交虽然能够保证「单事务」两个日志的内容一致，但在「多事务」的情况下，却不能保证两者的提交顺序一致，因此，在两阶段提交的流程基础上，还需要加一个锁来保证提交的原子性
#### binlog组提交
- 组提交（Group Commit）机制，在「一组」事务提交时，将多个事务的 binlog 刷盘操作合并成一个，从而减少磁盘 I/O 次数和锁竞争。
- 引入了组提交机制后，prepare 阶段不变，只针对 commit 阶段，将 commit 阶段拆分为三个过程：
  - flush 阶段：多个事务按进入的顺序将 binlog 从 cache 写入文件（不刷盘）
  - sync 阶段：对 binlog 文件做 fsync 操作（多个事务的 binlog 合并一次刷盘）
  - commit 阶段：各个事务按顺序做 InnoDB commit 操作
- 上面的每个阶段都有一个队列，每个阶段有锁进行保护，对每个阶段引入了队列后，锁就只针对每个队列进行保护，不再锁住提交事务的整个过程，可以看的出来，锁粒度减小了，这样就使得多个阶段可以并发执行，从而提升效率。
#### redo log组提交：MySQL 5.7 后有 redo log 组提交
- 在 prepare 阶段不再让事务各自执行 redo log 刷盘操作，而是推迟到组提交的 flush 阶段，也就是说 prepare 阶段融合在了 flush 阶段。这个优化是将 redo log 的刷盘延迟到了 flush 阶段之中，sync 阶段之前。通过延迟写 redo log 的方式，为 redolog 做了一次组写入，这样 binlog 和 redo log 都进行了优化。
- 一组事务的 binlog 写入到 binlog 文件后，并不会马上执行刷盘的操作，而是会等待一段时间，这个等待的时长由 Binlog_group_commit_sync_delay 参数控制，目的是为了组合更多事务的 binlog，然后再一起刷盘，不过，在等待的过程中，如果事务的数量提前达到了 Binlog_group_commit_sync_no_delay_count 参数设置的值，就不用继续等待了，就马上将 binlog 刷盘
#### 各阶段队列的作用
- flush 阶段：flush 阶段队列的作用是用于支撑 redo log 的组提交。
- sync 阶段：sync 阶段队列的作用是用于支持 binlog 的组提交。
- commit阶段：commit 阶段队列的作用是承接 sync 阶段的事务，完成最后的引擎提交，使得 sync 可以尽早的处理下一组事务，最大化组提交的效率。

### redo log和binlog的区别
#### 适用对象不同：
- binlog 是 MySQL 的 Server 层实现的日志，所有存储引擎都可以使用；
- redo log 是 Innodb 存储引擎实现的日志；
#### 文件格式不同
- binlog 有 3 种格式类型，分别是 STATEMENT（默认格式）、ROW、 MIXED
  - STATEMENT：逻辑日志，记录具体的SQL，无法重现uuid，now这些动态函数
  - ROW：记录行数据最终被修改成什么样了，不会出现动态函数问题，缺点是每行数据的变化结果都会被记录，比如执行批量 update 语句，更新多少行数据就会产生多少条记录，使 binlog 文件过大，而在 STATEMENT 格式下只会记录一个 update 语句而已
  - MIXED：包含了 STATEMENT 和 ROW 模式，它会根据不同的情况自动使用 ROW 模式和 STATEMENT 模式
- redo log 是物理日志，记录的是在某个数据页做了什么修改，比如对 XXX 表空间中的 YYY 数据页 ZZZ 偏移量的地方做了AAA 更新
#### 写入方式不同
- binlog 是追加写，写满一个文件，就创建一个新的文件继续写，不会覆盖以前的日志，保存的是全量的日志
- redo log 是循环写，日志空间大小是固定，全部写满就从头开始，保存未被刷入磁盘的脏页日志
#### 用途不同
- binlog 用于备份恢复、主从复制
- redo log 用于掉电等故障恢复


### binlog 如何实现主从复制

#### 写入 Binlog：
- 主库写 binlog 日志，提交事务，并更新本地存储数据

#### 同步 Binlog
- 从库会创建一个专门的 I/O 线程，连接主库的 log dump 线程，来接收主库的 binlog 日志，再把 binlog 信息写入 relay log 的中继日志里，再返回给主库“复制成功”的响应。
- 使用relay log 的原因：
  - “解耦 IO/SQL 线程，读写分离”：从库的IO读取binlog线程和读取relay log写SQL线程是分离的，不会因为relay log的写入速度慢，而影响从库的SQL线程的执行速度
  - “保护主库”：若没有 relay log，从库需实时从主库拉取 binlog 并立即执行，当从库数量多时（如 10 个从库），主库需同时向多个从库传输 binlog，且需等待从库确认 “执行完成”，会占用主库大量网络带宽和 CPU 资源；有了 relay log 后，**主库只需向从库 IO 线程传输 binlog（一次传输，从库本地缓存）**，无需关心从库何时执行，大幅降低主库的 “同步压力”
  - “支持断点续传”：通过relaylog可以知道上次同步的进度
  - “支撑级联复制”：中间从库复用 relay log 作为 “伪 binlog”，减少主库的网络和连接压力
#### 回放 Binlog
- 从库会创建一个用于回放 binlog 的线程，去读 relay log 中继日志，然后回放 binlog 更新存储引擎中的数据，最终实现主从的数据一致性

#### 主从如何使用
- 在完成主从复制之后，你就可以在**写数据时只写主库**，在**读数据时只读从库**，这样即使写请求会锁表或者锁记录，也不会影响读请求的执行。
- 在实际使用中，一个主库一般跟 2～3 个从库（1 套数据库，1 主 2 从 1 备主），这就是一主多从的 MySQL 集群结构

#### 从库不是越多越好  
从库数量增加，从库连接上来的 I/O 线程也比较多，主库也要创建同样多的 log dump 线程来处理复制的请求，对主库资源消耗比较高，同时还受限于主库的网络带宽。

### MySQL的磁盘I/O很高，怎么办？
- 事务在提交的时候，需要将 binlog 和 redo log 持久化到磁盘，那么如果出现 MySQL 磁盘 I/O 很高的现象，我们可以通过控制 binlog_group_commit_sync_delay 和 binlog_group_commit_sync_no_delay_count 参数，来 “延迟” binlog 和 redo log 刷盘的时机，从而降低磁盘 I/O 的频率