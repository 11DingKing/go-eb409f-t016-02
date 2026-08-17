# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

deadline 明明还很远的任务被冻结窗口拦下来了，帮我修一下。

现象：

1. 默认配置的 freeze_lead_sec 是 1800，也就是 30 分钟；按规定 deadline 距现在超过 30 分钟的任务都应该能建。但现在 POST /tasks 传一个 45 分钟后的 deadline，返回 422 {"error":"task deadline within freeze window"}。
2. 连明天的 deadline（26 小时后）也被拒。实际被拦下来的范围远远大于配置的这个值。
3. 把 freeze_lead_sec 配成 60，10 分钟后的 deadline 一样被拒。
4. deadline 写成 2099 年这种极远时间是能建的，所以不是完全建不了，是门槛不对。
5. 真正在冻结窗口里的任务（配 60、deadline 30 秒后）确实还是被拒，这部分是对的；deadline 已经过去的任务也照样被拒。
6. 现场排班经常是当天下午的窗口，现在这些任务全建不进来，只能把 deadline 往后瞎填。

复现：把冻结前置时间配成 1800，POST /tasks 传一个 45 分钟后的 RFC3339 deadline（team-1 / cabin-A），看返回码。

期望行为：
- 冻结前置时间按配置的秒数生效：deadline 距当前时间不足该秒数时返回 422，达到或超过时返回 201 并落库为 pending；
- 配 60 时，10 分钟后的 deadline 必须能建、30 秒后的 deadline 必须被拒；
- 配 1800 时，45 分钟后和 26 小时后的 deadline 都必须能建。

修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t016-02
- 仓库地址：https://github.com/11DingKing/go-eb409f-t016-02.git
- parent SHA：056d4de596e8251708342c473ec4aa1e05a9e85e

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t016-02.git bug-repro
cd bug-repro
git checkout --detach 056d4de596e8251708342c473ec4aa1e05a9e85e
go test -timeout=120s ./internal/httpapi/ -run "TestCreateTaskAcceptsDeadlineOutsideFreezeWindow|TestCreateTaskRejectsDeadlineInsideFreezeWindow|TestCreateTaskAcceptedTaskIsRetrievable" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/httpapi/ -run "TestCreateTaskAcceptsDeadlineOutsideFreezeWindow|TestCreateTaskRejectsDeadlineInsideFreezeWindow|TestCreateTaskAcceptedTaskIsRetrievable" -count=1 -v
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=10m0s
    freeze_window_test.go:48: freeze lead 60 seconds, deadline 10m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=2h0m0s
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=45m0s
    freeze_window_test.go:48: freeze lead 1800 seconds, deadline 45m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=26h0m0s
    freeze_window_test.go:48: freeze lead 1800 seconds, deadline 26h0m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
--- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow (0.01s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=10m0s (0.01s)
    --- PASS: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=2h0m0s (0.00s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=45m0s (0.00s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=26h0m0s (0.00s)
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=60s/deadline=30s
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=10m0s
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=-1h0m0s
--- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=60s/deadline=30s (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=10m0s (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=-1h0m0s (0.00s)
=== RUN   TestCreateTaskAcceptedTaskIsRetrievable
    freeze_window_test.go:84: expected 201 for a deadline 40m ahead of a 1800s freeze lead, got 422: {"error":"task deadline within freeze window"}
--- FAIL: TestCreateTaskAcceptedTaskIsRetrievable (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpapi	0.065s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/httpapi/ -run "TestCreateTaskAcceptsDeadlineOutsideFreezeWindow|TestCreateTaskRejectsDeadlineInsideFreezeWindow|TestCreateTaskAcceptedTaskIsRetrievable" -count=1 -v
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=10m0s
    freeze_window_test.go:48: freeze lead 60 seconds, deadline 10m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=2h0m0s
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=45m0s
    freeze_window_test.go:48: freeze lead 1800 seconds, deadline 45m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
=== RUN   TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=26h0m0s
    freeze_window_test.go:48: freeze lead 1800 seconds, deadline 26h0m0s ahead: expected 201, got 422: {"error":"task deadline within freeze window"}
--- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow (0.00s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=10m0s (0.00s)
    --- PASS: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=60s/deadline=2h0m0s (0.00s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=45m0s (0.00s)
    --- FAIL: TestCreateTaskAcceptsDeadlineOutsideFreezeWindow/lead=1800s/deadline=26h0m0s (0.00s)
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=60s/deadline=30s
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=10m0s
=== RUN   TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=-1h0m0s
--- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=60s/deadline=30s (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=10m0s (0.00s)
    --- PASS: TestCreateTaskRejectsDeadlineInsideFreezeWindow/lead=1800s/deadline=-1h0m0s (0.00s)
=== RUN   TestCreateTaskAcceptedTaskIsRetrievable
    freeze_window_test.go:84: expected 201 for a deadline 40m ahead of a 1800s freeze lead, got 422: {"error":"task deadline within freeze window"}
--- FAIL: TestCreateTaskAcceptedTaskIsRetrievable (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpapi	0.005s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/httpapi/ -run 'TestCreateTaskAcceptsDeadlineOutsideFreezeWindow|TestCreateTaskRejectsDeadlineInsideFreezeWindow|TestCreateTaskAcceptedTaskIsRetrievable' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开 HTTP 行为：POST /tasks 在窗口内外的状态码（422 / 201），覆盖 60 秒与 1800 秒两组配置、窗口内外与已过期三类 deadline 边界，并检查被接受的任务可以 GET /tasks/{id} 查到且状态为 pending
6. 不得通过修改或跳过测试、放宽断言使结果变绿
