package elasticache

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/elasticache"
	"github.com/aws/aws-sdk-go-v2/service/elasticache/types"
	"github.com/skolldire/go-engine/aws/core"
	redis "github.com/skolldire/go-engine/database/redis/native"
)

func TestEmulatorIAMOverTLS(t *testing.T) {
	endpoint := os.Getenv("GO_ENGINE_AWS_EMULATOR_ENDPOINT")
	if endpoint == "" {
		t.Skip("requires AWS Emulator")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	session, err := core.Load(ctx, core.Config{Endpoint: endpoint, Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	native := sdk.NewFromConfig(session.Raw())
	name := fmt.Sprintf("go-engine-%d", time.Now().UnixNano())
	host, port := provisionCache(t, ctx, native, name)
	ca := emulatorCacheCA(t, ctx, host, port)
	snapshot := testSnapshot(t, map[string]any{
		"host": host, "port": port, "username": name, "cache_name": name,
		"pool_size": 1, "conn_max_lifetime": "2s", "tls": map[string]any{"enabled": true, "ca_file": ca},
	})
	cfg, deps, err := prepare(snapshot, session, Config{Instance: "cache-check"})
	if err != nil {
		t.Fatal(err)
	}
	sign := deps.CredentialsProvider
	username, token, err := sign(ctx)
	if err != nil {
		t.Fatal(err)
	}
	assertCacheAUTH(t, ctx, host, port, ca, username, token)
	var mu sync.Mutex
	var tokens []string
	deps.CredentialsProvider = func(ctx context.Context) (string, string, error) {
		username, token, err := sign(ctx)
		if err == nil {
			mu.Lock()
			tokens = append(tokens, token)
			mu.Unlock()
		}
		return username, token, err
	}
	pool, err := redis.Open(ctx, cfg, deps)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := pool.Native().Set(ctx, "order:42", "book", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	read := func() {
		got, err := pool.Native().Get(ctx, "order:42").Result()
		if err != nil || got != "book" {
			t.Fatalf("GET = %q, %v", got, err)
		}
	}
	read()
	mu.Lock()
	initialCount := len(tokens)
	mu.Unlock()
	if initialCount != 1 {
		t.Fatalf("SET/GET used %d signatures", initialCount)
	}
	select {
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	case <-time.After(cfg.ConnMaxLifetime + 100*time.Millisecond):
	}
	read()
	mu.Lock()
	defer mu.Unlock()
	if len(tokens) != 2 || tokens[0] == tokens[1] {
		t.Fatalf("reconnect used %d signatures or reused the token", len(tokens))
	}
}

func provisionCache(t *testing.T, ctx context.Context, native *sdk.Client, name string) (string, int) {
	t.Helper()
	if _, err := native.CreateUser(ctx, &sdk.CreateUserInput{
		UserId: &name, UserName: &name, Engine: aws.String("valkey"), AccessString: aws.String("on ~* +@all"),
		AuthenticationMode: &types.AuthenticationMode{Type: types.InputAuthenticationTypeIam},
	}); err != nil {
		t.Fatal(err)
	}
	defaultID := name + "-default"
	if _, err := native.CreateUser(ctx, &sdk.CreateUserInput{
		UserId: &defaultID, UserName: aws.String("default"), Engine: aws.String("valkey"), AccessString: aws.String("off ~* -@all"),
		NoPasswordRequired: aws.Bool(true),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := native.CreateUserGroup(ctx, &sdk.CreateUserGroupInput{
		UserGroupId: &name, Engine: aws.String("valkey"), UserIds: []string{name, defaultID},
	}); err != nil {
		t.Fatal(err)
	}
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		groups, err := native.DescribeUserGroups(ctx, &sdk.DescribeUserGroupsInput{UserGroupId: &name})
		if err != nil {
			t.Fatal(err)
		}
		if len(groups.UserGroups) == 1 && aws.ToString(groups.UserGroups[0].Status) == "active" {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("user group never became active: %v", ctx.Err())
		case <-ticker.C:
		}
	}
	if _, err := native.CreateReplicationGroup(ctx, &sdk.CreateReplicationGroupInput{
		ReplicationGroupId: &name, ReplicationGroupDescription: aws.String("IAM Valkey test"),
		Engine: aws.String("valkey"), EngineVersion: aws.String("7.2"), CacheNodeType: aws.String("cache.t3.micro"),
		NumCacheClusters: aws.Int32(1), TransitEncryptionEnabled: aws.Bool(true), UserGroupIds: []string{name},
	}); err != nil {
		t.Fatal(err)
	}
	for {
		result, err := native.DescribeReplicationGroups(ctx, &sdk.DescribeReplicationGroupsInput{ReplicationGroupId: &name})
		if err != nil {
			t.Fatal(err)
		}
		if len(result.ReplicationGroups) == 1 {
			cache := result.ReplicationGroups[0]
			if aws.ToString(cache.Status) == "available" && len(cache.NodeGroups) > 0 && cache.NodeGroups[0].PrimaryEndpoint != nil {
				target := cache.NodeGroups[0].PrimaryEndpoint
				return aws.ToString(target.Address), int(aws.ToInt32(target.Port))
			}
		}
		select {
		case <-ctx.Done():
			t.Fatalf("cache never became available: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}

// The emulator can report an available group before Valkey binds its TLS port.
// Retry only refused connections within the provisioning context.
func waitForCacheListener(ctx context.Context, dial func(context.Context) (net.Conn, error)) (net.Conn, error) {
	for {
		conn, err := dial(ctx)
		if !errors.Is(err, syscall.ECONNREFUSED) {
			return conn, err
		}
		select {
		case <-ctx.Done():
			return nil, errors.Join(ctx.Err(), err)
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func TestCacheListenerReadiness(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		client, server := net.Pipe()
		defer func() { _ = client.Close() }()
		defer func() { _ = server.Close() }()
		refused := &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}
		attempts := 0
		conn, err := waitForCacheListener(ctx, func(context.Context) (net.Conn, error) {
			attempts++
			if attempts < 3 {
				return nil, refused
			}
			return client, nil
		})
		if err != nil || conn != client || attempts != 3 {
			t.Fatalf("listener startup: attempts=%d, err=%v", attempts, err)
		}
		tlsErr := errors.New("TLS handshake failed")
		_, err = waitForCacheListener(ctx, func(context.Context) (net.Conn, error) {
			return nil, tlsErr
		})
		if !errors.Is(err, tlsErr) || ctx.Err() != nil {
			t.Fatalf("expected immediate handshake failure, got %v", err)
		}
		_, err = waitForCacheListener(ctx, func(context.Context) (net.Conn, error) {
			return nil, refused
		})
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, syscall.ECONNREFUSED) {
			t.Fatalf("expected deadline and last dial error, got %v", err)
		}
	})
}

func emulatorCacheCA(t *testing.T, ctx context.Context, host string, port int) string {
	t.Helper()
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		t.Fatalf("expected a loopback emulator endpoint, got %q", host)
	}
	// #nosec G402 -- pin the certificate from the isolated loopback fixture before testing verified TLS.
	probe := tls.Dialer{Config: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := waitForCacheListener(ctx, func(ctx context.Context) (net.Conn, error) {
		return probe.DialContext(ctx, "tcp", addr)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	certs := conn.(*tls.Conn).ConnectionState().PeerCertificates
	if len(certs) == 0 {
		t.Fatal("no cache certificate")
	}
	authFile := filepath.Join(t.TempDir(), "cache.pem")
	if err := os.WriteFile(authFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certs[0].Raw}), 0o600); err != nil {
		t.Fatal(err)
	}
	return authFile
}

func assertCacheAUTH(t *testing.T, ctx context.Context, host string, port int, ca, username, token string) {
	t.Helper()
	cert, err := os.ReadFile(ca)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(cert) {
		t.Fatal("invalid cache certificate")
	}
	dial := tls.Dialer{Config: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	conn, err := dial.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	auth := func(secret string) string {
		if _, err := fmt.Fprintf(conn, "*3\r\n$4\r\nAUTH\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(username), username, len(secret), secret); err != nil {
			t.Fatal(err)
		}
		answer, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		return answer
	}
	if answer := auth("invalid-token"); !strings.HasPrefix(answer, "-WRONGPASS") {
		t.Fatal("cache accepted invalid credentials or returned an unexpected reply")
	}
	if answer := auth(token); answer != "+OK\r\n" {
		t.Fatal("cache rejected the signed token")
	}
}
