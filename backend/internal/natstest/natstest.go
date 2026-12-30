// Package natstest runs an in-process NATS server for tests.
package natstest

import (
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	gonats "github.com/nats-io/nats.go"
)

// Start runs a JetStream-enabled server on a random port and returns its URL
// and a client that talks to it directly, bypassing the bridge and its cache.
// Both are shut down when the test ends.
func Start(t *testing.T) (string, gonats.JetStreamContext) {
	t.Helper()
	srv, err := server.NewServer(&server.Options{
		Host:      "127.0.0.1",
		Port:      server.RANDOM_PORT,
		JetStream: true,
		StoreDir:  t.TempDir(),
		NoLog:     true,
		NoSigs:    true,
	})
	if err != nil {
		t.Fatalf("create NATS server: %v", err)
	}
	srv.Start()
	t.Cleanup(func() {
		srv.Shutdown()
		srv.WaitForShutdown()
	})
	if !srv.ReadyForConnections(10 * time.Second) {
		t.Fatal("NATS server did not start")
	}

	nc, err := gonats.Connect(srv.ClientURL())
	if err != nil {
		t.Fatalf("connect to NATS: %v", err)
	}
	t.Cleanup(nc.Close)
	js, err := nc.JetStream()
	if err != nil {
		t.Fatalf("JetStream: %v", err)
	}
	return srv.ClientURL(), js
}

// AddStream creates an in-memory stream with the given durable consumers.
func AddStream(t *testing.T, js gonats.JetStreamContext, stream string, consumers ...string) {
	t.Helper()
	_, err := js.AddStream(&gonats.StreamConfig{
		Name:     stream,
		Subjects: []string{"subject-of-" + stream + ".>"},
		Storage:  gonats.MemoryStorage,
	})
	if err != nil {
		t.Fatalf("add stream %s: %v", stream, err)
	}
	for _, c := range consumers {
		AddConsumer(t, js, stream, c)
	}
}

// AddConsumer creates a durable pull consumer.
func AddConsumer(t *testing.T, js gonats.JetStreamContext, stream, consumer string) {
	t.Helper()
	_, err := js.AddConsumer(stream, &gonats.ConsumerConfig{Durable: consumer, AckPolicy: gonats.AckExplicitPolicy})
	if err != nil {
		t.Fatalf("add consumer %s/%s: %v", stream, consumer, err)
	}
}
