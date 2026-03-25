### 题目
给一张订单表：id、user_id、order_id、order_time（秒级）
现有三个常用查询：1. 查询某个用户某天的所有订单，2. 查询某一天的所有订单，3. 查询某个用户的所有订单，要怎么建索引
分析以下 SQL 语句的 io 次数： 
select * from table where user_id = 1
select order_id from table where user_id = 1

作者：Andrew1219
链接：https://www.nowcoder.com/?type=recommend
来源：牛客网
### 一、索引设计方案

针对订单表（字段：`id`、`user_id`、`order_id`、`order_time`（秒级））的三个常用查询，建议建立以下索引，兼顾查询效率和索引复用性：


#### 1. 联合索引 `idx_user_time (user_id, order_time)`
- **适用场景**：  
  - 查询3（某个用户的所有订单）：仅需`user_id`过滤，联合索引的前缀`user_id`可单独生效，无需全表扫描。  
  - 查询1（某个用户某天的所有订单）：需`user_id`+`order_time`（按天过滤），联合索引可直接通过`user_id`定位用户，再通过`order_time`的范围（当天起始秒数~次日起始秒数）过滤某天订单，效率最高。  


#### 2. 单字段索引 `idx_time (order_time)`
- **适用场景**：  
  - 查询2（某一天的所有订单）：仅需`order_time`的范围过滤（当天起始秒数~次日起始秒数），单字段索引可直接定位符合条件的记录，避免全表扫描。  


#### 补充说明：
- 主键`id`默认会创建聚簇索引（如InnoDB），无需额外设计。  
- 若`order_id`有唯一性要求（如唯一订单号），可再添加`UNIQUE INDEX idx_orderid (order_id)`，但需根据业务必要性决定（题目未提则可选）。  


### 二、SQL语句的IO次数分析


#### 前提说明：
IO次数取决于是否使用索引、是否需要“回表”（从索引获取主键后，再到聚簇索引查询完整数据），以及数据是否在缓存中（此处假设数据未缓存，需真实磁盘IO）。


#### 1. `select * from table where user_id = 1`
- **情况1：存在索引`idx_user_time (user_id, order_time)`**  
  - 首先通过索引`idx_user_time`定位到`user_id=1`的所有记录的主键`id`（索引扫描，IO次数为索引中存储这些记录的“索引页数量”）。  
  - 然后根据每个`id`到聚簇索引（主键索引）中查询完整字段（`*`包含所有字段），即“回表”，每条记录需1次IO（IO次数等于`user_id=1`的记录总数）。  
  - 总IO次数 ≈ 索引页数量 + 记录总数。  

- **情况2：无索引**  
  - 全表扫描，需遍历所有数据页，IO次数等于表的“总数据页数量”。  


#### 2. `select order_id from table where user_id = 1`
- **情况1：存在联合索引`idx_user_order (user_id, order_id)`（覆盖索引）**  
  - 索引中直接包含`user_id`和`order_id`，无需回表，仅需扫描索引中`user_id=1`的部分，IO次数等于索引中存储这些记录的“索引页数量”。  

- **情况2：仅存在`idx_user_time (user_id, order_time)`（非覆盖索引）**  
  - 先通过索引定位`user_id=1`的主键`id`（索引页IO），再回表查询`order_id`（每条记录1次IO）。  
  - 总IO次数 ≈ 索引页数量 + 记录总数（与第一个SQL类似，但实际数据量略小，因`order_id`字段比全表字段小）。  

- **情况3：无索引**  
  - 全表扫描，IO次数等于表的“总数据页数量”。  


### 总结：
- 索引设计优先保证高频查询的效率，通过联合索引复用减少索引维护成本。  
- SQL的IO次数核心取决于“是否使用索引”和“是否需要回表”，覆盖索引能显著减少IO。