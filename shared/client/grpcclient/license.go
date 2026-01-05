package grpcclient

import (
	"context"
	"fmt"
	"sync"

	pb "shared/proto/license"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

var (
	instance *LicenseClient
	once     sync.Once
	initErr  error
)

type LicenseClient struct {
	conn   *grpc.ClientConn
	client pb.LicenseServiceClient
}

// InitLicenseClient initializes the singleton client (call once at startup)
func InitLicenseClient(serverAddr string) error {
	once.Do(func() {
		ctx := context.Background()
		instance, initErr = newLicenseClient(ctx, serverAddr)
	})
	return initErr
}

// GetLicenseClient returns the singleton instance
func GetLicenseClient() (*LicenseClient, error) {
	if instance == nil {
		return nil, fmt.Errorf("license client not initialized, call InitLicenseClient first")
	}
	return instance, nil
}

// newLicenseClient creates a new gRPC client connection
func newLicenseClient(ctx context.Context, serverAddr string) (*LicenseClient, error) {

	ka := keepalive.ClientParameters{
		Time:                2 * time.Minute, // very safe
		Timeout:             10 * time.Second,
		PermitWithoutStream: false, // KEY: no pings when no active RPC
	}

	conn, err := grpc.NewClient(
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(ka),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(10*1024*1024),
			grpc.MaxCallSendMsgSize(10*1024*1024),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	client := pb.NewLicenseServiceClient(conn)

	return &LicenseClient{
		conn:   conn,
		client: client,
	}, nil
}

// Close closes the gRPC connection
func (lc *LicenseClient) Close() error {
	if lc.conn != nil {
		return lc.conn.Close()
	}
	return nil
}

// GetLicense fetches license by company code
func (lc *LicenseClient) GetLicense(ctx context.Context, companyCode string) (*pb.LicenseResponse, error) {
	req := &pb.LicenseRequest{
		CompanyCode: companyCode,
	}

	resp, err := lc.client.GetLicense(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("GetLicense RPC failed: %w", err)
	}

	return resp, nil
}

// CloseClient closes the singleton client connection
func CloseClient() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}
