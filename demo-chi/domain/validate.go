package domain

import (
	"fmt"
	"path/filepath"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
)

func ValidateCreateOfferRequest(request CreateOfferRequest) error {
	cfg := &load.Config{
		Dir: filepath.Join("..", "shared-domain-package", "cue"),
	}
	instances := load.Instances([]string{"cuetsy.cue"}, cfg)
	if len(instances) != 1 || instances[0].Err != nil {
		return fmt.Errorf("failed to load cue schema: %v", instances[0].Err)
	}
	ctx := cuecontext.New()
	schema := ctx.BuildInstance(instances[0])
	if err := schema.Err(); err != nil {
		return err
	}
	value := schema.LookupPath(cue.MakePath(cue.Str("CreateOfferRequest")))
	data := ctx.Encode(request)
	return value.Unify(data).Validate()
}
