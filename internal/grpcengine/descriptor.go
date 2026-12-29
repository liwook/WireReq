package grpcengine

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
	"github.com/jhump/protoreflect/grpcreflect"
	"github.com/liwook/WireReq/internal/workspace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// Resolver caches Protobuf descriptors loaded from reflection or local files.
type Resolver struct {
	mu    sync.Mutex
	cache map[string][]*desc.FileDescriptor
}

func NewResolver() *Resolver {
	return &Resolver{cache: make(map[string][]*desc.FileDescriptor)}
}

// Clear drops all cached descriptors so the next call reloads them.
func (r *Resolver) Clear() {
	r.mu.Lock()
	clear(r.cache)
	r.mu.Unlock()
}

// dialTarget avoids gRPC's DNS backoff on localhost when a server listens on
// only one address family (e.g. IPv4 only while localhost resolves to ::1
// first). The system dialer handles Happy Eyeballs instead.
func dialTarget(address string) string {
	if strings.Contains(address, "://") {
		return address
	}
	return "passthrough:///" + address
}

func dialOptions(g *workspace.GRPCRequest, extra []grpc.DialOption) ([]grpc.DialOption, error) {
	opts := make([]grpc.DialOption, 0, len(extra)+1)
	if g.TLS {
		cfg := &tls.Config{InsecureSkipVerify: g.SkipTLSVerify} //nolint:gosec // explicitly configured by the user
		if g.CACertPath != "" {
			pem, err := os.ReadFile(g.CACertPath)
			if err != nil {
				return nil, fmt.Errorf("grpcengine: read CA cert: %w", err)
			}
			pool := x509.NewCertPool()
			if !pool.AppendCertsFromPEM(pem) {
				return nil, fmt.Errorf("grpcengine: invalid CA cert")
			}
			cfg.RootCAs = pool
		}
		opts = append(opts, grpc.WithTransportCredentials(credentials.NewTLS(cfg)))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	return append(opts, extra...), nil
}

// Files returns the descriptors for g, using the cache when possible.
func (r *Resolver) Files(ctx context.Context, g *workspace.GRPCRequest, extra []grpc.DialOption) ([]*desc.FileDescriptor, error) {
	if g == nil {
		return nil, ErrEmptyAddress
	}
	if g.ProtoSource != workspace.ProtoFiles && strings.TrimSpace(g.Address) == "" {
		return nil, ErrEmptyAddress
	}
	key := cacheKey(g)
	r.mu.Lock()
	files, ok := r.cache[key]
	r.mu.Unlock()
	if ok {
		return files, nil
	}

	var err error
	if g.ProtoSource == workspace.ProtoFiles {
		files, err = filesFromProto(g)
	} else {
		files, err = filesFromReflection(ctx, g, extra)
	}
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.cache[key] = files
	r.mu.Unlock()
	return files, nil
}

func filesFromProto(g *workspace.GRPCRequest) ([]*desc.FileDescriptor, error) {
	if len(g.ProtoFiles) == 0 {
		return nil, fmt.Errorf("%w: no .proto files configured", ErrNoDescriptors)
	}
	importPaths := append([]string(nil), g.ProtoImportPaths...)
	files := append([]string(nil), g.ProtoFiles...)
	if len(importPaths) == 0 {
		for i, f := range files {
			if filepath.IsAbs(f) {
				importPaths = append(importPaths, filepath.Dir(f))
				files[i] = filepath.Base(f)
			}
		}
	}
	parser := protoparse.Parser{
		ImportPaths:      importPaths,
		InferImportPaths: len(importPaths) == 0,
	}
	return parser.ParseFiles(files...)
}

func filesFromReflection(ctx context.Context, g *workspace.GRPCRequest, extra []grpc.DialOption) ([]*desc.FileDescriptor, error) {
	target := g.ReflectionAddress
	if strings.TrimSpace(target) == "" {
		target = g.Address
	}
	opts, err := dialOptions(g, extra)
	if err != nil {
		return nil, err
	}
	conn, err := grpc.NewClient(dialTarget(target), opts...)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	ref := grpcreflect.NewClientAuto(ctx, conn)
	defer ref.Reset()
	services, err := ref.ListServices()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	var files []*desc.FileDescriptor
	for _, name := range services {
		if strings.HasPrefix(name, "grpc.reflection.") || seen[name] {
			continue
		}
		seen[name] = true
		fd, err := ref.FileContainingSymbol(name)
		if err != nil {
			return nil, err
		}
		files = append(files, fd)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%w: server exposed no services", ErrNoDescriptors)
	}
	return files, nil
}

func cacheKey(g *workspace.GRPCRequest) string {
	return strings.Join([]string{
		g.Address, g.ReflectionAddress, fmt.Sprintf("%t/%t/%s", g.TLS, g.SkipTLSVerify, g.CACertPath),
		string(g.ProtoSource), strings.Join(g.ProtoFiles, ","), strings.Join(g.ProtoImportPaths, ","),
	}, "|")
}

func walkFiles(files []*desc.FileDescriptor, fn func(protoreflect.FileDescriptor)) {
	seen := make(map[string]bool)
	var visit func(*desc.FileDescriptor)
	visit = func(fd *desc.FileDescriptor) {
		if fd == nil {
			return
		}
		u := fd.UnwrapFile()
		if seen[u.Path()] {
			return
		}
		seen[u.Path()] = true
		for _, dep := range fd.GetDependencies() {
			visit(dep)
		}
		fn(u)
	}
	for _, fd := range files {
		visit(fd)
	}
}

func findMethod(files []*desc.FileDescriptor, service, method string) (protoreflect.MethodDescriptor, error) {
	var found protoreflect.MethodDescriptor
	walkFiles(files, func(fd protoreflect.FileDescriptor) {
		if found != nil {
			return
		}
		for i := 0; i < fd.Services().Len(); i++ {
			svc := fd.Services().Get(i)
			if string(svc.FullName()) != service && string(svc.Name()) != service {
				continue
			}
			if m := svc.Methods().ByName(protoreflect.Name(method)); m != nil {
				found = m
			}
		}
	})
	if found == nil {
		return nil, fmt.Errorf("%w: %s/%s", ErrMethodNotFound, service, method)
	}
	return found, nil
}

func listMethods(files []*desc.FileDescriptor) []Method {
	var out []Method
	seen := make(map[string]bool)
	walkFiles(files, func(fd protoreflect.FileDescriptor) {
		for i := 0; i < fd.Services().Len(); i++ {
			svc := fd.Services().Get(i)
			sname := string(svc.FullName())
			if strings.HasPrefix(sname, "grpc.reflection.") {
				continue
			}
			for j := 0; j < svc.Methods().Len(); j++ {
				m := svc.Methods().Get(j)
				path := sname + "/" + string(m.Name())
				if seen[path] {
					continue
				}
				seen[path] = true
				stream := streamType(m)
				out = append(out, Method{
					Service:     sname,
					Name:        string(m.Name()),
					FullName:    path,
					IsStreaming: stream != StreamUnary,
					Stream:      stream,
				})
			}
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].FullName < out[j].FullName })
	return out
}

func streamType(m protoreflect.MethodDescriptor) StreamType {
	switch {
	case m.IsStreamingClient() && m.IsStreamingServer():
		return StreamBidi
	case m.IsStreamingClient():
		return StreamClient
	case m.IsStreamingServer():
		return StreamServer
	default:
		return StreamUnary
	}
}
