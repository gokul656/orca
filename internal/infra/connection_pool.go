package infra

import (
	sync "sync"
	"time"

	grpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

type GrpcPool struct {
	mu      sync.RWMutex
	clients map[string]*grpc.ClientConn
}

func NewRPCPool() *GrpcPool {
	return &GrpcPool{
		mu:      sync.RWMutex{},
		clients: make(map[string]*grpc.ClientConn),
	}
}
func (p *GrpcPool) GetOrCreate(addr string) (*grpc.ClientConn, error) {
	p.mu.RLock()
	conn, ok := p.clients[addr]
	p.mu.RUnlock()

	if ok {
		return conn, nil
	}

	// not found: create new
	p.mu.Lock()
	defer p.mu.Unlock()

	// check again in case it was created in the meantime
	if conn, ok := p.clients[addr]; ok {
		return conn, nil
	}

	newConn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(
			keepalive.ClientParameters{
				Time:    30 * time.Second, // ping the server every 30s if idle
				Timeout: 10 * time.Second, // wait 10s for ping ack before considering dead
			},
		),
	)
	if err != nil {
		return nil, err
	}

	p.clients[addr] = newConn
	return newConn, nil
}
