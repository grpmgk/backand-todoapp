package simple_connections

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func CheckConnections() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://grpmgk:pass@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	if err := conn.Ping(ctx); err != nil {
		panic(err)
	}
	fmt.Println("Connection to bd comleted!")
}
