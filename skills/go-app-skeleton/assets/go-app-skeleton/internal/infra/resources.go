package infra

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

// Resources 收集启动时创建的资源。应用启动后不再登记新资源。
type Resources struct {
	entries   []resourceEntry
	closeOnce sync.Once
	closeErr  error
}

type resourceEntry struct {
	name     string
	closer   io.Closer
	ping     func(context.Context) error
	critical bool
}

// Dependency 表示资源故障对服务就绪状态的影响。
type Dependency bool

const (
	Degradable Dependency = false // 资源故障时业务仍可提供服务。
	Critical   Dependency = true  // 资源故障时服务无法正常提供服务。
)

// Add 登记资源，并指定运行时故障是否影响服务就绪状态。
func (r *Resources) Add(name string, closer io.Closer, ping func(context.Context) error, dependency Dependency) {
	r.entries = append(r.entries, resourceEntry{
		name:     name,
		closer:   closer,
		ping:     ping,
		critical: bool(dependency),
	})
}

// Ping 检查关键资源，首个失败即表示服务未就绪。可降级资源不参与该检查。
func (r *Resources) Ping(ctx context.Context) error {
	for _, entry := range r.entries {
		if !entry.critical {
			continue
		}
		if err := entry.ping(ctx); err != nil {
			return fmt.Errorf("ping %s: %w", entry.name, err)
		}
	}
	return nil
}

// Close 按登记的逆序释放资源，并汇总关闭错误。
func (r *Resources) Close() error {
	r.closeOnce.Do(func() {
		for i := len(r.entries) - 1; i >= 0; i-- {
			entry := r.entries[i]
			if err := entry.closer.Close(); err != nil {
				r.closeErr = errors.Join(r.closeErr, fmt.Errorf("close %s: %w", entry.name, err))
			}
		}
	})
	return r.closeErr
}
