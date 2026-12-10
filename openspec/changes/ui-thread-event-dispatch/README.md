# ui-thread-event-dispatch

UI 线程与协程分工：UI 更新全部在 UI 线程，事件动作分发到协程执行，避免耗时数据处理阻塞 UI 线程
