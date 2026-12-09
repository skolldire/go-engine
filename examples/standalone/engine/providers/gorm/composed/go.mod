module example.com/provider-gorm-composed

go 1.27.0

replace github.com/skolldire/go-engine/engine/providers/gorm => ../../../../../../engine/providers/gorm

replace github.com/skolldire/go-engine/database/gorm => ../../../../../../database/gorm

replace github.com/skolldire/go-engine/engine => ../../../../../../engine

replace github.com/skolldire/go-engine/config => ../../../../../../config

require (
	github.com/skolldire/go-engine/config v0.1.0
	github.com/skolldire/go-engine/engine v0.1.0
	github.com/skolldire/go-engine/engine/providers/gorm v0.1.2
)

require (
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/skolldire/go-engine/database/atomic v0.1.0 // indirect
	github.com/skolldire/go-engine/database/gorm v0.1.2 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	gorm.io/gorm v1.31.2 // indirect
)

replace github.com/skolldire/go-engine/database/atomic => ../../../../../../database/atomic
