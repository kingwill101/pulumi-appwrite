package main

import (
	"context"
	_ "embed"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"

	"github.com/appwrite/terraform-provider-appwrite/pulumi"
)

//go:embed schema-embed.json
var schema []byte

func main() {
	tfbridge.Main(context.Background(), "appwrite", pulumi.Provider(), tfbridge.ProviderMetadata{
		PackageSchema: schema,
	})
}
