package main

import (
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfgen"

	"github.com/appwrite/terraform-provider-appwrite/pulumi"
)

func main() {
	tfgen.Main("appwrite", pulumi.Provider())
}
