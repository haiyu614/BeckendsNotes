#### Redis实现IP限流

#### Redis实现在线用户列表

#### Redis实现实时消息流

#### 抽奖，点赞，关注

#### 各种数据结构的应用场景
- String：
  - 缓存
  - 计数器：incr自增
    - 计数器限流
  - 分布式锁：setnx
  - 分布式共享Session：token作key，用户信息作value，加上过期时间
- Hash
  - 购物车：用户ID作key，商品ID作field，数量作value
  - 动态配置管理：基于内存，无权限管控

- List
  - 消息队列：lpush，brpop（阻塞式读取）
    - 幂等性：通过唯一ID去重
    - 无消息持久化，死信队列，多个消费者消费同一条消息
    - 高版本redis可用Stream来实现消息队列
  - 实时消息流：用户id作key，消息作value
- Set 
  - 抽奖：spop（不可重复中奖），srandmember（可重复中奖）
  - 数据去重
  - 白名单：查询 O1
  - 共同好友：交集
  - 兴趣标签：交集
- Zset
  - 排行榜：score作分数，用户id作value
  - 滑动窗口限流：IP为key，时间戳作score，请求id为value
  - 浏览记录：用户ID为key，时间戳作score，网页ID作value
  - 用户在线列表