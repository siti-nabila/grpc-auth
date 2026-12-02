package database

import (
	"database/sql"
	"fmt"
	"log"
	"net/netip"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "github.com/godror/godror"
	"github.com/lib/pq"
)

const (
	UserDbSource DbSource = "user"
)

type (
	DbSource string
	DBConfig struct {
		User        string
		Password    string
		Host        string
		Port        string
		Name        string
		Driver      string
		ServiceName string
		SSLMode     string
		SSLRootCert string
	}
)

var (
	dbNatConnections = make(map[DbSource]*sql.DB, 0)
	dbConfigs        = make(map[DbSource]DBConfig, 0)
	mu               sync.RWMutex
)

func DBConnect(src DbSource) {
	if err := DBConnectChecked(src); err != nil {
		panic(err)
	}
}

// DBConnectChecked lets startup release previously opened pools on failure.
func DBConnectChecked(src DbSource) error {

	mu.Lock()
	defer mu.Unlock()

	config, exists := dbConfigs[src]
	if !exists {
		return fmt.Errorf("DB configuration not found")
	}

	switch strings.ToLower(config.Driver) {
	case "postgres":
		return openPostgresConnection(config, src)
	case "oracle":
		return openOracleConnection(config, src)
	default:
		return fmt.Errorf("unsupported database driver")
	}

}

// ValidatePostgres checks configuration without opening a pool or connection.
func (c DBConfig) ValidatePostgres() error {
	_, err := c.postgresConfig()
	return err
}

func (c DBConfig) postgresConfig() (pq.Config, error) {
	invalid := fmt.Errorf("invalid PostgreSQL configuration")
	host := c.Host
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if host == "" || strings.Contains(host, ",") || c.Name == "" || c.User == "" {
		return pq.Config{}, invalid
	}

	socket := filepath.IsAbs(host)
	ip, _ := netip.ParseAddr(host)
	local := socket || strings.EqualFold(host, "localhost") || ip.Unmap().IsLoopback()
	mode := c.SSLMode
	if mode == "" && local {
		mode = "disable"
	}
	if !(mode == "verify-full" && !socket || mode == "disable" && local) {
		return pq.Config{}, fmt.Errorf("PostgreSQL transport requires verify-full for remote TCP hosts")
	}
	opts := url.Values{"host": {host}, "port": {c.Port}, "dbname": {c.Name}, "sslmode": {mode}, "timezone": {"Asia/Jakarta"}}
	if mode == "verify-full" {
		root := c.SSLRootCert
		if root == "" {
			root = "system"
		}
		opts.Set("sslrootcert", root)
	}
	dsn := url.URL{Scheme: "postgres", User: url.UserPassword(c.User, c.Password), RawQuery: opts.Encode()}
	cfg, err := pq.NewConfig(dsn.String())
	if err != nil || cfg.Host != host || cfg.Hostaddr.IsValid() || len(cfg.Multi) != 0 || string(cfg.SSLMode) != mode {
		return pq.Config{}, invalid
	}
	// lib/pq omits empty URL values; do not inherit PGPASSWORD in that case.
	cfg.Password = c.Password
	return cfg, nil
}

func openPostgresConnection(config DBConfig, src DbSource) error {
	cfg, err := config.postgresConfig()
	if err != nil {
		return err
	}
	connector, err := pq.NewConnectorConfig(cfg)
	if err != nil {
		return fmt.Errorf("cannot open PostgreSQL pool")
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(1 * time.Hour)
	dbNatConnections[src] = db
	fmt.Println("Configured PostgreSQL pool:", src)
	return nil
}

func openOracleConnection(config DBConfig, src DbSource) error {
	var (
		dsn string
	)
	dsn = fmt.Sprintf(`user="%s" password="%s" connectString="%s:%s/%s"`,
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.ServiceName,
	)
	db, err := sql.Open("godror", dsn)
	if err != nil {
		return fmt.Errorf("cannot open Oracle pool")
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(1 * time.Hour)
	dbNatConnections[src] = db
	fmt.Println("Connected to Oracle database:", src)
	return nil
}

func DBClose(src DbSource) {
	mu.Lock()
	defer mu.Unlock()
	sqlDB, exists := dbNatConnections[src]
	if !exists {
		return
	}
	_ = sqlDB.Close()
	delete(dbNatConnections, src)
}

func DBAddConnection(src DbSource, cfg DBConfig) {
	mu.Lock()
	defer mu.Unlock()
	dbConfigs[src] = cfg
}

func DBGetNativePool(src DbSource) *sql.DB {
	mu.Lock()
	defer mu.Unlock()

	if db, exists := dbNatConnections[src]; !exists {
		log.Println("error get db: ", src)
		return nil
	} else {
		return db
	}

}

func DBGetConfig(src DbSource) DBConfig {
	mu.RLock()
	defer mu.RUnlock()

	cfg, ok := dbConfigs[src]
	if !ok {
		log.Fatalf("no DB config found with source: %s", src)
	}

	return cfg
}
