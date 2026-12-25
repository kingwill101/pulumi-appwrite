package pulumi

import (
	_ "embed"

	appwriteprovider "github.com/appwrite/terraform-provider-appwrite/internal/provider"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/info"
	tfbridgetokens "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"

	"github.com/appwrite/terraform-provider-appwrite/pulumi/version"
)

//go:embed cmd/pulumi-resource-appwrite/bridge-metadata.json
var metadata []byte

var trueVal = true

// Provider returns the bridged Appwrite provider info.
func Provider() info.Provider {
	prov := info.Provider{
		P:             tfbridge.ShimProvider(appwriteprovider.New(version.Version)()),
		Name:          "appwrite",
		DisplayName:   "Appwrite",
		Description:   "A Pulumi package for managing Appwrite resources",
		Publisher:     "kingwill101",
		LogoURL:       "https://raw.githubusercontent.com/simple-icons/simple-icons/develop/icons/appwrite.svg",
		Keywords:      []string{"pulumi", "appwrite", "category/database"},
		License:       "Apache-2.0",
		Homepage:      "https://appwrite.io",
		Repository:    "https://github.com/kingwill101/pulumi-appwrite",
		Version:       version.Version,
		PluginDownloadURL: "github://api.github.com/kingwill101/pulumi-appwrite",
		MetadataInfo:  info.NewProviderMetadata(metadata),
		Config: map[string]*info.Schema{
			"api_key":              {Secret: &trueVal},
			"organization_api_key": {Secret: &trueVal},
		},
	}

	prov.MustComputeTokens(tfbridgetokens.SingleModule("appwrite_", "index",
		tfbridgetokens.MakeStandard("appwrite")))
	prov.MustApplyAutoAliases()
	prov.SetAutonaming(255, "-")
	return prov
}
