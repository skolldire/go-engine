module example.com/provider-rds-composed

go 1.27.0

require (
	github.com/jackc/pgx/v5 v5.13.0
	github.com/skolldire/go-engine/aws/core v0.1.3
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/config/viper v0.1.2
	github.com/skolldire/go-engine/database/postgres v0.1.2
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/aws/rds v0.1.3
)

require (
	github.com/aws/aws-sdk-go-v2 v1.49.1 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.28 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.21.9 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.13 // indirect
	github.com/aws/aws-sdk-go-v2/feature/rds/auth v1.7.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/rds v1.136.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.9 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.55.1 // indirect
	github.com/aws/smithy-go v1.29.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/skolldire/go-engine/aws/rds v0.1.3 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/stretchr/objx v0.8.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace github.com/skolldire/go-engine/aws/core => ../../../../../../../aws/core

replace github.com/skolldire/go-engine/aws/rds => ../../../../../../../aws/rds

replace github.com/skolldire/go-engine/config => ../../../../../../../config

replace github.com/skolldire/go-engine/config/viper => ../../../../../../../config/viper

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../../database/atomic

replace github.com/skolldire/go-engine/database/postgres => ../../../../../../../database/postgres

replace github.com/skolldire/go-engine/engine => ../../../../../../../engine

replace github.com/skolldire/go-engine/engine/providers/aws/rds => ../../../../../../../engine/providers/aws/rds
