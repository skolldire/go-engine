package main

import (
	"fmt"
	"github.com/skolldire/go-engine/aws/bedrockagent"
)

func main() {
	fmt.Println((bedrockagent.Config{AgentID: "ABCDEFGHIJ", AliasID: "TSTALIASID"}).Validate())
}
