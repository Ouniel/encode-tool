package concurrency

import (
	"context"
	"sync"
)

// Task 表示一个可执行的任务，返回一个结果
type Task func() interface{}

// Result 表示任务执行的结果
type Result struct {
	Value interface{} // 任务返回的值
	Err   error       // 任务执行过程中的错误
}

// WorkerPool 表示一个工作池，管理一组工作协程
type WorkerPool struct {
	numWorkers int           // 工作协程数量
	tasks      chan Task     // 任务通道
	results    chan Result   // 结果通道
	done       chan struct{} // 完成信号
	wg         sync.WaitGroup
}

// NewWorkerPool 创建一个新的工作池
func NewWorkerPool(numWorkers int) *WorkerPool {
	return &WorkerPool{
		numWorkers: numWorkers,
		tasks:      make(chan Task, numWorkers*2),
		results:    make(chan Result, numWorkers*2),
		done:       make(chan struct{}),
	}
}

// Start 启动工作池
func (p *WorkerPool) Start() {
	// 启动工作协程
	for i := 0; i < p.numWorkers; i++ {
		p.wg.Add(1)
		go p.worker()
	}
}

// worker 工作协程，处理任务并发送结果
func (p *WorkerPool) worker() {
	defer p.wg.Done()

	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			// 执行任务并发送结果
			result := task()
			
			// 根据结果类型处理
			switch r := result.(type) {
			case Result:
				// 如果任务直接返回Result类型
				p.results <- r
			case error:
				// 如果任务返回错误
				p.results <- Result{Err: r}
			default:
				// 其他情况，将结果包装为Result
				p.results <- Result{Value: result}
			}
		case <-p.done:
			return
		}
	}
}

// Submit 提交一个任务到工作池
func (p *WorkerPool) Submit(task Task) bool {
	select {
	case p.tasks <- task:
		return true
	case <-p.done:
		return false
	default:
		// 如果任务通道已满，尝试非阻塞发送
		select {
		case p.tasks <- task:
			return true
		case <-p.done:
			return false
		default:
			// 创建一个新的goroutine来尝试发送，避免阻塞当前goroutine
			go func(t Task) {
				select {
				case p.tasks <- t:
				case <-p.done:
				}
			}(task)
			return true
		}
	}
}

// SubmitWithContext 提交一个带上下文的任务到工作池
func (p *WorkerPool) SubmitWithContext(ctx context.Context, task Task) bool {
	// 首先检查上下文是否已取消
	select {
	case <-ctx.Done():
		return false
	default:
	}
	
	// 然后尝试提交任务
	select {
	case p.tasks <- task:
		return true
	case <-p.done:
		return false
	case <-ctx.Done():
		return false
	default:
		return false
	}
}

// Results 返回结果通道，用于获取任务执行结果
func (p *WorkerPool) Results() <-chan Result {
	return p.results
}

// Stop 停止工作池
func (p *WorkerPool) Stop() {
	// 先关闭done通道，通知所有工作协程退出
	close(p.done)
	
	// 安全地关闭任务通道
	close(p.tasks)
	
	// 等待所有工作协程退出
	p.wg.Wait()
	
	// 关闭结果通道
	close(p.results)
}

// TaskProcessor 任务处理器，用于批量处理任务
type TaskProcessor struct {
	workerPool *WorkerPool
	bufferSize int
	ctx        context.Context
}

// NewTaskProcessor 创建一个新的任务处理器
func NewTaskProcessor(numWorkers, bufferSize int, ctx context.Context) *TaskProcessor {
	return &TaskProcessor{
		workerPool: NewWorkerPool(numWorkers),
		bufferSize: bufferSize,
		ctx:        ctx,
	}
}

// ProcessTasks 处理一组任务并返回结果
func (p *TaskProcessor) ProcessTasks(tasks []Task) []Result {
	// 启动工作池
	p.workerPool.Start()
	defer p.workerPool.Stop()

	// 提交任务
	var submitted int
	for _, task := range tasks {
		if p.workerPool.SubmitWithContext(p.ctx, task) {
			submitted++
		} else {
			break
		}
	}

	// 收集结果
	results := make([]Result, 0, submitted)
	for i := 0; i < submitted; i++ {
		select {
		case result, ok := <-p.workerPool.Results():
			if !ok {
				return results
			}
			results = append(results, result)
		case <-p.ctx.Done():
			return results
		}
	}

	return results
}

// ProcessTasksWithCallback 处理一组任务并通过回调函数处理结果
func (p *TaskProcessor) ProcessTasksWithCallback(tasks []Task, callback func(Result)) {
	// 启动工作池
	p.workerPool.Start()
	defer p.workerPool.Stop()

	// 提交任务
	var submitted int
	for _, task := range tasks {
		if p.workerPool.SubmitWithContext(p.ctx, task) {
			submitted++
		} else {
			break
		}
	}

	// 通过回调处理结果
	for i := 0; i < submitted; i++ {
		select {
		case result, ok := <-p.workerPool.Results():
			if !ok {
				return
			}
			callback(result)
		case <-p.ctx.Done():
			return
		}
	}
}

// BatchProcessor 批处理器，用于分批处理大量任务
type BatchProcessor struct {
	processor  *TaskProcessor
	batchSize  int
	maxWorkers int
}

// NewBatchProcessor 创建一个新的批处理器
func NewBatchProcessor(maxWorkers, batchSize int) *BatchProcessor {
	return &BatchProcessor{
		maxWorkers: maxWorkers,
		batchSize:  batchSize,
	}
}

// ProcessBatches 分批处理任务
func (p *BatchProcessor) ProcessBatches(ctx context.Context, tasks []Task) []Result {
	var allResults []Result

	// 计算批次数
	numBatches := (len(tasks) + p.batchSize - 1) / p.batchSize

	for i := 0; i < numBatches; i++ {
		// 检查上下文是否已取消
		select {
		case <-ctx.Done():
			return allResults
		default:
		}

		// 计算当前批次的起始和结束索引
		start := i * p.batchSize
		end := (i + 1) * p.batchSize
		if end > len(tasks) {
			end = len(tasks)
		}

		// 处理当前批次
		batchTasks := tasks[start:end]
		processor := NewTaskProcessor(p.maxWorkers, p.batchSize, ctx)
		results := processor.ProcessTasks(batchTasks)

		// 合并结果
		allResults = append(allResults, results...)
	}

	return allResults
}