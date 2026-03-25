### 1、定位占用CPU的进程（系统层面）
对于linux系统，使用top指令，查看哪个进程占用cpu过高
### 2、定位占用CPU的线程/函数（进程层面）
对于Go项目，可以使用**pprof**工具，定位占用CPU的线程/函数
- 1. 开启 pprof 监控：在服务中引入net/http/pprof，启动后通过http://localhost:6060/debug/pprof/访问。
- 2. 采集 CPU profiling 数据采集 CPU profiling 数据，命令：go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30（采集 30 秒的 CPU 数据）。
- 3. 进入交互模式后，执行top查看高 CPU 函数：
```bash
flat  flat%   sum%        cum   cum%
10.2s  45.2% 45.2%      10.2s  45.2%  github.com/example/api/handler.UserQuery
```
- 4. 定位到具体的接口

### 3、根据接口函数定位到具体代码

### 4、使用wrk压测