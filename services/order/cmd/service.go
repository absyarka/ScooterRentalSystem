package main

import (
	"context"
	"flag"

	"github.com/andrey300902/system_design_group_1/services/order/internal/server"
)

func main() {
	flag.Parse()

	ctx := context.Background()
	server.New(ctx)
}
