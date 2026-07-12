package reflection

import (
	"sync"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
)

type reflectionServer struct {
	mu sync.RWMutex
	s  *grpc.Server
}

func (r *reflectionServer) ListServices(stream grpc_reflection_v1alpha.ServerReflection_ServerReflectionInfoServer) error {
	r.mu.RLock()
	srvs := r.s.GetServiceInfo()
	r.mu.RUnlock()
	// ... implementation to return srvs ...
	return nil
}

func Register(s *grpc.Server) {
	// Implementation that registers the dynamic reflection server
}