package main

import (
	"context"
	"flag"
	"log"

	"github.com/Sequenzy/terraform-provider-sequenzy/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// version is set via ldflags by GoReleaser during release builds.
var version = "dev"

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/Sequenzy/sequenzy",
		Debug:   debug,
	}

	if err := providerserver.Serve(context.Background(), provider.New(version), opts); err != nil {
		log.Fatal(err.Error())
	}
}
