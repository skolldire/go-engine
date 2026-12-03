package main

import (
	"go/token"
	"go/types"
	"testing"
)

func TestSDKType(t *testing.T) {
	const path = "github.com/aws/aws-sdk-go-v2/service/sqs"
	sdk := types.NewPackage(path, "sqs")
	native := types.NewNamed(types.NewTypeName(token.NoPos, sdk, "Client", nil), types.NewStruct(nil, nil), nil)
	own := types.NewPackage("github.com/skolldire/go-engine/aws/queue", "queue")
	wrapper := types.NewNamed(types.NewTypeName(token.NoPos, own, "Client", nil), types.NewStruct(
		[]*types.Var{types.NewField(token.NoPos, own, "sdk", types.NewPointer(native), false)}, nil,
	), nil)
	signature := types.NewSignatureType(types.NewVar(token.NoPos, own, "", wrapper),
		nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, own, "", native)), false)
	wrapper.AddMethod(types.NewFunc(token.NoPos, own, "Raw", signature))
	if got := sdkType(wrapper, make(map[types.Type]bool)); got != "" {
		t.Fatalf("Raw and the private field are allowed: %s", got)
	}
	alias := types.NewAlias(types.NewTypeName(token.NoPos, own, "Alias", nil), types.NewPointer(native))
	if got := sdkType(types.NewSlice(alias), make(map[types.Type]bool)); got != path {
		t.Fatalf("expected rejected SDK package but got %q", got)
	}
	wrapper.AddMethod(types.NewFunc(token.NoPos, own, "SDK", signature))
	if got := sdkType(wrapper, make(map[types.Type]bool)); got != path {
		t.Fatalf("unexpected SDK exposure: %q", got)
	}
}

func TestAWSExportSurface(t *testing.T) {
	if err := awsAPI("../.."); err != nil {
		t.Fatal(err)
	}
}
