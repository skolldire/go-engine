package rds

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	sdk "github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/jackc/pgx/v5"
	"github.com/skolldire/go-engine/aws/core"
	"github.com/skolldire/go-engine/database/postgres"
)

func TestEmulatorTokenPerPhysicalConnection(t *testing.T) {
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
	client := sdk.NewFromConfig(session.Raw())
	name := fmt.Sprintf("go-engine-iam-%d", time.Now().UnixNano())
	const password = "disposable-master-password"
	_, err = client.CreateDBInstance(ctx, &sdk.CreateDBInstanceInput{
		DBInstanceIdentifier: &name, DBInstanceClass: aws.String("db.t3.micro"), Engine: aws.String("postgres"), DBName: aws.String("orders"),
		AllocatedStorage: aws.Int32(20), MasterUsername: aws.String("dbmaster"), MasterUserPassword: aws.String(password),
		EnableIAMDatabaseAuthentication: aws.Bool(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_, err := client.DeleteDBInstance(cleanup, &sdk.DeleteDBInstanceInput{DBInstanceIdentifier: &name, SkipFinalSnapshot: aws.Bool(true)})
		if err != nil {
			t.Error(err)
		}
	})
	describe := &sdk.DescribeDBInstancesInput{DBInstanceIdentifier: &name}
	waiter := sdk.NewDBInstanceAvailableWaiter(client, func(options *sdk.DBInstanceAvailableWaiterOptions) {
		options.MinDelay, options.MaxDelay = 100*time.Millisecond, 500*time.Millisecond
	})
	if err := waiter.Wait(ctx, describe, 20*time.Second); err != nil {
		t.Fatal(err)
	}
	output, err := client.DescribeDBInstances(ctx, describe)
	if err != nil {
		t.Fatal(err)
	}
	if len(output.DBInstances) != 1 || output.DBInstances[0].Endpoint == nil {
		t.Fatal("RDS endpoint was not published")
	}
	target := output.DBInstances[0].Endpoint
	host, port := aws.ToString(target.Address), int(aws.ToInt32(target.Port))
	security := emulatorTLS(t, ctx, host, port)
	native, err := pgx.ParseConfig("host=localhost user=postgres dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	master := postgres.DefaultConfig()
	master.Host, master.Port, master.Database, master.Username, master.Password = host, port, "orders", "dbmaster", password
	deps := postgres.Dependencies{ConnConfig: native, TLSConfig: security}
	admin, err := postgres.Open(ctx, master, deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Error(err)
		}
	})
	for _, query := range []string{"CREATE USER app_user WITH LOGIN", "GRANT rds_iam TO app_user", "GRANT CONNECT ON DATABASE orders TO app_user"} {
		if _, err := admin.DB().ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := testSnapshot(t, map[string]any{
		"host": host, "port": port, "database": "orders", "username": "app_user",
		"pool": map[string]any{"max_open": 2, "max_idle": 2},
	})
	cfg, deps, err := prepare(snapshot, session, Config{Instance: "rds-check"}, deps)
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int64
	sign := deps.PasswordProvider
	deps.PasswordProvider = func(ctx context.Context) (string, error) {
		token, err := sign(ctx)
		if err == nil {
			calls.Add(1)
		}
		return token, err
	}
	pool, err := postgres.Open(ctx, cfg, deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
	db := pool.DB()
	first, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = first.Close() }()
	second, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.Close() }()
	for _, connection := range []*sql.Conn{first, second} {
		var user string
		if err := connection.QueryRowContext(ctx, "SELECT current_user").Scan(&user); err != nil || user != "app_user" {
			t.Fatalf("IAM login user %q: %v", user, err)
		}
	}
	if calls.Load() != 2 || db.Stats().OpenConnections != 2 {
		t.Fatalf("tokens %d, pool stats %+v", calls.Load(), db.Stats())
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.PingContext(ctx); err != nil || calls.Load() != 2 {
		t.Fatalf("reusing a connection generated a token: %d, %v", calls.Load(), err)
	}
	db.SetMaxIdleConns(0)
	if err := db.PingContext(ctx); err != nil || calls.Load() != 3 {
		t.Fatalf("opening replacement connection: %d tokens, %v", calls.Load(), err)
	}
}

// The emulator generates a self-signed certificate per instance. Pin that
// certificate from the disposable loopback fixture before testing verify-full.
func emulatorTLS(t *testing.T, ctx context.Context, host string, port int) *tls.Config {
	t.Helper()
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		t.Fatal("emulated PostgreSQL endpoint is outside loopback")
	}
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write([]byte{0, 0, 0, 8, 4, 210, 22, 47}); err != nil {
		t.Fatal(err)
	}
	var marker [1]byte
	if _, err := io.ReadFull(conn, marker[:]); err != nil || marker[0] != 'S' {
		t.Fatalf("PostgreSQL TLS negotiation: %q %v", marker, err)
	}
	// #nosec G402 -- this reads the disposable loopback peer certificate to pin it for the verified connection.
	probe := tls.Client(conn, &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12})
	if err := probe.HandshakeContext(ctx); err != nil {
		t.Fatal(err)
	}
	certs := probe.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		t.Fatal("emulator returned no PostgreSQL certificate")
	}
	roots := x509.NewCertPool()
	roots.AddCert(certs[0])
	return &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
}
