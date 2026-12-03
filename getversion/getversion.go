package getversion

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/senzing-garage/go-helpers/wraperror"
	"github.com/senzing-garage/sz-sdk-go-core/szproduct"
)

const (
	majorMultiplier      = 10000
	minorMultiplier      = 100
	semanticVersionParts = 3
)

type SenzingVersionResponse struct {
	Version string `json:"VERSION"`
}

/*
The GetSenzingVersion function returns an integer in the form MMmmPP where:
- MM is the Major
- mm is the Minor
- PP is the Patch
For instance 40103 is semantic version 4.1.3.

Limitations: neither Major, Minor, nor Patch can be greater than 99.

Input
  - ctx: a context.

Output
  - An integer in the base-ten form MMmmPP.
*/
func GetSenzingVersion(ctx context.Context) int {
	szProduct := &szproduct.Szproduct{}

	versionJSON, err := szProduct.GetVersion(ctx)
	if err != nil {
		panic(err)
	}

	result, err := parseSenzingVersion(versionJSON)
	if err != nil {
		panic(err)
	}

	return result
}

// ----------------------------------------------------------------------------
// Private functions
// ----------------------------------------------------------------------------

/*
The parseSenzingVersion function converts the JSON returned by SzProduct.GetVersion()
into an integer in the form MMmmPP.
A VERSION with fewer than three dot-separated parts yields 0.
*/
func parseSenzingVersion(versionJSON string) (int, error) {
	senzingVersionResponse := SenzingVersionResponse{} //exhaustruct:ignore

	err := json.Unmarshal([]byte(versionJSON), &senzingVersionResponse)
	if err != nil {
		return 0, wraperror.Errorf(err, "unable to parse version JSON: %s", versionJSON)
	}

	// Parse semantic version string (Major.Minor.Patch)
	parts := strings.Split(senzingVersionResponse.Version, ".")
	if len(parts) < semanticVersionParts {
		return 0, nil
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, wraperror.Errorf(err, "invalid major version: %s", parts[0])
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, wraperror.Errorf(err, "invalid minor version: %s", parts[1])
	}

	patch, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, wraperror.Errorf(err, "invalid patch version: %s", parts[2])
	}

	return (major * majorMultiplier) + (minor * minorMultiplier) + patch, nil
}
