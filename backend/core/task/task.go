package task

import (
	"context"
	"fmt"
	"sync"

	"cube/core"
)

func Run(ctx context.Context, fns ...func(ctx context.Context) error) error {
	g := NewGroup(ctx)
	for _, fn := range fns {
		g.Go(fn)
	}

	return g.Wait()
}

func Both[A, B any](ctx context.Context, fnA func(ctx context.Context) (A, error), fnB func(ctx context.Context) (B, error)) (A, B, error) {
	var (
		a A
		b B
	)
	err := Run(ctx,
		func(ctx context.Context) (err error) {
			a, err = fnA(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			b, err = fnB(ctx)
			return err
		},
	)
	if err != nil {
		var zeroA A
		var zeroB B
		return zeroA, zeroB, err
	}

	return a, b, nil
}

type Group struct {
	ctx    context.Context
	cancel context.CancelCauseFunc
	wg     sync.WaitGroup
	once   sync.Once
	first  error
}

func NewGroup(ctx context.Context) *Group {
	ctx, cancel := context.WithCancelCause(ctx)

	return &Group{ctx: ctx, cancel: cancel}
}

func (g *Group) Go(fn func(ctx context.Context) error) {
	g.wg.Go(func() {
		err := execute(g.ctx, fn)
		if err != nil {
			g.once.Do(func() {
				g.first = err
				g.cancel(err)
			})
		}
	})
}

func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel(nil)

	return g.first
}

func execute(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	defer func() {
		if panicked := recover(); panicked != nil {
			err = core.HandleError(fmt.Errorf("%s", fmt.Sprint(panicked)))
		}
	}()

	return fn(ctx)
}
