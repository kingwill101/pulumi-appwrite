# Pulumi Appwrite provider (bridged from the Appwrite Terraform provider).
#
# The Terraform provider sources live at the repository root (module
# github.com/appwrite/terraform-provider-appwrite, vendored from
# https://github.com/appwrite/terraform-provider-appwrite at v2.9.0).
# The Pulumi bridge lives in ./pulumi.

VERSION ?= 2.9.0

.PHONY: tfgen schema build_provider

tfgen:
	cd pulumi && go build -o ../bin/pulumi-tfgen-appwrite ./cmd/pulumi-tfgen-appwrite

schema: tfgen
	./bin/pulumi-tfgen-appwrite schema --out pulumi/cmd/pulumi-resource-appwrite
	cp pulumi/cmd/pulumi-resource-appwrite/schema.json pulumi/cmd/pulumi-resource-appwrite/schema-embed.json
	rm -f pulumi/cmd/pulumi-resource-appwrite/Pulumi.yaml

build_provider:
	cd pulumi && go build -o ../bin/pulumi-resource-appwrite ./cmd/pulumi-resource-appwrite
