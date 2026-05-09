package db

import (
	"context"
	"log"
	"time"

	"aggregator/pkg/config"
	repeatable "aggregator/pkg/utils"

	"github.com/gocql/gocql"
)

type ClientCassandra interface {
	Exec(ctx context.Context, query string, args ...interface{}) error
	Query(ctx context.Context, query string, args ...interface{}) (*gocql.Iter, error)
	NewBatch(ctx context.Context, batchType gocql.BatchType) *gocql.Batch
	ExecuteBatch(ctx context.Context, batch *gocql.Batch) error
	Close() error
}

type cassandraClient struct {
	session *gocql.Session
}

func (c *cassandraClient) Exec(ctx context.Context, query string, args ...interface{}) error {
	return c.session.Query(query, args...).WithContext(ctx).Exec()
}

func (c *cassandraClient) Query(ctx context.Context, query string, args ...interface{}) (*gocql.Iter, error) {
	return c.session.Query(query, args...).WithContext(ctx).Iter(), nil
}

func (c *cassandraClient) NewBatch(ctx context.Context, batchType gocql.BatchType) *gocql.Batch {
	return c.session.NewBatch(batchType).WithContext(ctx)
}

func (c *cassandraClient) ExecuteBatch(ctx context.Context, batch *gocql.Batch) error {
	return c.session.ExecuteBatch(batch)
}

func (c *cassandraClient) Close() error {
	c.session.Close()
	return nil
}

func NewClient(ctx context.Context, maxAttempts int, sc config.Config) (ClientCassandra, error) {
	cluster := gocql.NewCluster(sc.CassandraHosts...)
	cluster.Keyspace = sc.CassandraKeyspace
	cluster.Consistency = gocql.Quorum
	cluster.Timeout = 5 * time.Second
	cluster.ReconnectInterval = 5 * time.Second
	cluster.NumConns = 2 // Pool size
	// Если auth: cluster.Authenticator = gocql.PasswordAuthenticator{Username: sc.CassandraUser, Password: sc.CassandraPass}

	var client *cassandraClient
	err := repeatable.DoWithTries(func() error {
		session, err := cluster.CreateSession()
		if err != nil {
			return err
		}
		client = &cassandraClient{session: session}
		return nil
	}, maxAttempts, 5*time.Second)

	if err != nil {
		log.Fatal("Error creating Cassandra client")
		return nil, err
	}

	return client, nil
}
