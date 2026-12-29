package cmd

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"

	ffmt "github.com/gomicro/probe/fmt"

	"github.com/gomicro/trust"
	"github.com/spf13/cobra"
	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	health_pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/resolver"
)

var (
	verbose    bool
	skipVerify bool
	grpcFlag   bool

	// ErrGrpcBadStatus is the error returned when a non serving status is returend by a grpc service
	ErrGrpcBadStatus = errors.New("grpc status: not ok")
	// ErrGrpcConnFailure is the error returned when the grpc dial fails to connect to the specified host
	ErrGrpcConnFailure = errors.New("grpc conn: failure")
	// ErrHTTPBadStatus is the error returned when a non ok status is returned by a http service
	ErrHTTPBadStatus = errors.New("http status: not ok")
	// ErrHTTPGet is the errro returned when an http client encounters an error while performing a GET
	ErrHTTPGet = errors.New("http client: get")
)

// Version identifies the build, or dev-local when no version was injected.
var Version = "dev-local"

func init() {
	cobra.OnInitialize(initEnvs)

	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "show more verbose output")
	rootCmd.Flags().BoolVarP(&skipVerify, "insecure", "k", false, "permit operations for servers otherwise considered insecure")
	rootCmd.Flags().BoolVarP(&grpcFlag, "grpc", "g", false, "use grpc health to check a grpc service")
}

func initEnvs() {
}

var rootCmd = &cobra.Command{
	Use:     "probe [flags] URL",
	Short:   "Lightweight healthchecker for scratch containers",
	Version: Version,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("Expected url to access")
		}

		return nil
	},
	Run: probe,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("Failed to execute: %v\n", err.Error())
		os.Exit(1)
	}
}

func probe(cmd *cobra.Command, args []string) {
	var err error
	ctx := cmd.Context()

	if grpcFlag {
		err = probeGrpc(ctx, args[0])
	} else {
		err = probeHTTP(ctx, args[0])
	}

	if err != nil {
		if errors.Is(err, ErrHTTPGet) || errors.Is(err, ErrGrpcConnFailure) {
			ffmt.Printf("%v", err.Error())
			os.Exit(2)
		}

		ffmt.Verbosef("%v", err.Error())
		os.Exit(1)
	}
}

func probeHTTP(ctx context.Context, host string) error {
	pool := trust.New()

	certs, err := pool.CACerts()
	if err != nil {
		fmt.Printf("Error: failed to create cert pool: %v\n", err.Error())
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				RootCAs:            certs,
				InsecureSkipVerify: skipVerify,
			},
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, host, nil)
	if err != nil {
		return fmt.Errorf("creating http request: %v: %w", err, ErrHTTPGet)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrHTTPGet, err.Error())
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %v", ErrHTTPBadStatus, resp.StatusCode)
	}

	return nil
}

func probeGrpc(ctx context.Context, host string) error {
	target, err := url.Parse(host)
	if err != nil || resolver.Get(target.Scheme) == nil {
		host = "passthrough:///" + host
	}

	conn, err := grpc.NewClient(host, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("creating grpc client: %v: %w", err, ErrGrpcConnFailure)
	}
	defer conn.Close()

	conn.Connect()
	for {
		if ctx.Err() != nil {
			return fmt.Errorf("connecting to grpc service: %v: %w", ctx.Err(), ErrGrpcConnFailure)
		}

		state := conn.GetState()
		if state == connectivity.Ready {
			break
		}

		if !conn.WaitForStateChange(ctx, state) {
			return fmt.Errorf("connecting to grpc service: %v: %w", ctx.Err(), ErrGrpcConnFailure)
		}
	}

	resp, err := health_pb.NewHealthClient(conn).Check(ctx, &health_pb.HealthCheckRequest{})
	if err != nil {
		return ErrGrpcBadStatus
	}

	if resp.GetStatus() != health_pb.HealthCheckResponse_SERVING {
		return fmt.Errorf("%w: status %v", err, resp.GetStatus())
	}

	return nil
}
