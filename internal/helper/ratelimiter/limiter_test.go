package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInMemoryAllow(t *testing.T) {
	lim := NewInMemoryFixedWindow()
	client := "test-client"
	lim.SetConfig(client, 3, 2*time.Second)

	ctx := context.Background()
	for i := 1; i <= 3; i++ {
		res, err := lim.Allow(ctx, client, 3, 2*time.Second, false)
		require.NoError(t, err)
		require.Equal(t, 3, res.Limit)
		require.Equal(t, 3-i, res.Remaining)
	}
	res, _ := lim.Allow(ctx, client, 3, 2*time.Second, false)
	require.Equal(t, 0, res.Remaining)

	time.Sleep(2100 * time.Millisecond)
	res2, _ := lim.Allow(ctx, client, 3, 2*time.Second, false)
	require.Equal(t, 2, res2.Remaining)
}

func TestContextDeadline(t *testing.T) {
	lim := NewInMemoryFixedWindow()
	client := "ctx-client"
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	_, err := lim.Allow(ctx, client, 1, time.Second, false)
	require.Error(t, err)
}
