### Group By
GROUP BY 分组后，SELECT 子句中只能包含两种类型的字段 / 表达式：

- 分组字段（即 GROUP BY 后指定的字段，如示例中的 order_date）
- 聚合函数（如 SUM()、COUNT()、MAX() 等）

例如，一张表order：

| order_id | customer_id | product  | amount | order_date |
|----------|-------------|----------|--------|------------|
| 1        | 101         | 手机     | 3000   | 2023-01-05 |
| 2        | 102         | 电脑     | 5000   | 2023-01-05 |
| 3        | 101         | 耳机     | 500    | 2023-01-06 |
| 4        | 103         | 手机     | 3000   | 2023-01-06 |
| 5        | 102         | 键盘     | 200    | 2023-01-07 |

```sql
// 这种查询是错误的
SELECT 
  order_date, 
  product
FROM 
  orders
GROUP BY 
  order_date;  

```

### HAVING
HAVING 子句用于对 GROUP BY 分组后的结果进行过滤，类似于 WHERE 子句用于过滤表中的记录。

- **但是HAVING只能和GROUP BY一起使用，不能单独使用。**

### HAVING和WHERE的区别
- WHERE用于分组前过滤行，HAVING用于分组后过滤分组
- HAVING通常用于过滤条件使用到聚合函数时，但是WHERE不能使用聚合函数。
- 当过滤的字段同时也是分组的字段时，HAVING也可以用于过滤条件不使用聚合函数时，但是WHERE更适合用于过滤条件不使用聚合函数时
- HAVING必须配合GROUP BY使用
#### 执行阶段不同
- WHERE在分组前进行过滤行
- HAVING在分组后进行过滤组
#### 操作对象不同
- WHERE用于过滤表中的原始行
- HAVING用于过滤分组后的结果

#### 执行效率不同
- WHERE的执行效率更高，因为WHERE在分组前进行过滤行，减少了分组后的数据量
- HAVING的执行效率较低，因为HAVING在分组后进行过滤组，GROUP BY 仍需处理所有原始数据（即使最终会被过滤）

### 执行顺序
- **FROM → WHERE → GROUP BY → HAVING → SELECT → ORDER BY**


### DISTINCT

DISTINCT 用于返回唯一不同的值，即去重。

- 加在一个字段前，就是去重这个字段
- 加在多个字段前，就是去重这些字段组合起来的值（不是每个字段都去重）


### JOIN
- INNER JOIN（内连接）：返回两个表中匹配的记录
- LEFT JOIN（左连接）：返回左表中的所有记录，即使右表中没有匹配的记录，左表有多条匹配记录，也都会列出
- RIGHT JOIN（右连接）：返回右表中的所有记录，即使左表中没有匹配的记录

- 关于左表和右表
  - 在FROM后的是左表，在JOIN后的是右表
#### 举例
```sql
SELECT c.name, o.product
FROM customers c  -- 非保留表：只匹配有客户的记录
RIGHT JOIN orders o  -- 右表：orders（必须保留所有订单）
ON c.customer_id = o.customer_id;
```


### 11.2日总结 -- 牛客《sql必知必会50题》
- 子查询和别名：当子查询作为派生表时，必须指定别名
- 连接
  - 显式连接：join
    - 内连接（inner join）：from tab1 inner join tab2 on tab1.id = tab2.id
    - 外连接（outer join）：MySQL没有outer join，只有left join和right join，如果想实现双向的outer join，需要将两个表分别进行left join和right join，然后使用union合并结果
    - 自然连接（natural join）：自动匹配两个表中所有同名的列，然后进行内连接
    - join using：使用指定列的自然连接
  - 隐式连接：from tab1, tab2 where tab1.id = tab2.id
- 分组与聚合
  - select中所有的非聚合字段，必须全部出现在group by中，受sql_mode=only_full_group_by的约束。
  - group by 多个字段，所有字段值相同才同组
  - where和having的区别：where在分组前过滤行，having在分组后过滤组
- union
  - union：合并两个或多个select语句的结果集，自动去重
  - union all：合并两个或多个select语句的结果集，不去重
  - union之后的全局order by，字段名为第一个select语句的字段名，不能用子查询内部的表别名
- IF函数
  - if(expr1, expr2, expr3)：如果expr1为true，则返回expr2，否则返回expr3
  - 可直接用在字段处
- DISTINCT
  - DISTINCT 必须放在 SELECT 后的第一个字段前，且会对所有选中的列组合去重（即只有当 cust_id 和 order_num 都相同时，才认为是重复行）。单独对某一列加 DISTINCT 不符合语法规则。
  - 不能用于 GROUP BY 子句：GROUP BY 的核心是按指定列分组（本质上也是一种 “去重”，但会对分组后的数据聚合），而 DISTINCT 是对结果行去重，两者功能冲突，且语法上不允许同时在 GROUP BY 中使用 DISTINCT。
  - COUNT(DISTINCT)：专门用于去重统计

#### 几个sql语句
```sql
select
    a.cust_id,
    b.total_ordered --* 一般习惯将子查询作为派生表来使用，而不是直接当成字段
from
    Orders a,
    -- *返回一个子查询的派生表，根据需求查询字段来构造派生表的结构(这里是2列，分别为order_num 和 total_ordered，order_num是用来关联的，total_ordered是外层查询需要的)
    (
        select
            order_num,
            sum(item_price * quantity) as total_ordered
        from
            OrderItems
        group by
            order_num
    ) b
where
    a.order_num = b.order_num
order by
    total_ordered desc
```



```sql
select average(grade) from students where id = ;
```



#### OUTER JOIN
UNION外的列名是以第一个子查询的名称为准
```sql
(
    select
        a.prod_name,
        b.order_num
    from
        Products a
        left join OrderItems b on a.prod_id = b.prod_id
)
union
(
    select
        a.prod_name,
        b.order_num
    from
        Products a
        right join OrderItems b on a.prod_id = b.prod_id
)
order by 
    prod_name

```

#### IF语句
```sql
select 
    a.prod_name, if (b.orders is not null, b.orders, 0)
from 
    Products a
left join 
    (
        select 
            prod_id, count(*) as orders
        from 
            OrderItems
        group by
            prod_id
    ) b
on 
    a.prod_id = b.prod_id
order by
    a.prod_name
```

另一种写法：相当于通过join合成了一张新表
```sql
select
    prod_name, count(prod_name) as orders
from
    Products a
  left join
    OrderItems b
  on
    a.prod_id = b.prod_id
group by
    a.prod_name
order by 
    a.prod_name
```

