### map底层实现
- hmap：
```go
type hmap struct {
    count     int    // 元素个数
    flags     uint8  // 状态标志
    B         uint8  // 桶的对数，B=5表示有2^5=32个桶
    noverflow uint16 // 溢出桶的数量
    hash0     uint32 // 哈希种子
    buckets    unsafe.Pointer // 指向桶数组的指针
    oldbuckets unsafe.Pointer // 扩容时指向旧桶数组的指针
    nevacuate  uintptr        // 搬迁进度
    extra *mapextra // 可选的额外信息
}

```
- bmap：
```go
type bmap struct {
    // bucketCnt 固定等于8
    tophash [bucketCnt]uint8 // 存储键的哈希值高8位
    // 接着是8个key
    // 然后是8个value
    // 最后是指向溢出桶的指针
}
```
- hmap的buckets指向一个bmap数组，每个bmap可以存储8个键值对
- bmap中，分别是8个tophash值，8个key，8个value，各自是连续排布的，目的是减少内存对齐带来的空间浪费。
- 每个bmap还会有一个指向溢出桶的指针，这个溢出桶一般在map初始化时，会先在hmap的extra指针指向的空间先提前分配一些空间，避免后续hash冲突时频繁申请空间。
- flag标志位用来标记map是否正在写，因为map是并发不安全的，当map在进行写操作之前会先检查flag，如果flag=1，表明正在写，panic


### map的访问原理：
- 计算key的哈希值，得到hash值
- hash的低B位作为桶的编号(因为桶一共是2^B个)，用来确定key在哪个桶中
- hash的高8位作为tophash，用来快速确定key是否在当前槽中，如果不是，直接下一个；如果是，再继续比较key值，如果key值相等，则返回value值。这种设计可以避免过长的hash值比较，提高查找效率。


### map的扩容机制
#### 2种扩容方式：
- 负载因子超过阈值，即装载因子超过6.5，装载因子=元素个数/桶个数：表明当前键值对数量太多了，冲突概率很大，需要2倍扩容
- 负载因子没超出阈值，但是溢出桶太多
  - 1、原桶数组长度小于2^15，当溢出桶数量超过原桶数组长度时，需要等量扩容
  - 2、原桶数组长度大于等于2^15，当溢出桶数量大于等于2^15时，需要等量扩容
  - 这种扩容情形发生在大量删除键值对的场景，表现为主桶位空，但溢出桶仍有键值对，此时等量扩容相当于重新整理键值对，将溢出桶的数据迁移至主桶。

#### 扩容过程：
- 渐进式迁移
- 根据扩容模式，创建等量或翻倍的桶数组
- 将map标记为"扩容中"
- hamp的oldbuckets指向旧桶数组
- 每次对map进行读写操作时，会顺带迁移一部分数据到新数组
- 当所有原桶数据都迁移到新数组，将hmap的oldbuckets置为nil，扩容结束