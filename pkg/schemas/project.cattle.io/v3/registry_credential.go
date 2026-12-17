package schema

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"github.com/rancher/norman/httperror"
	"github.com/rancher/norman/types"
	"github.com/rancher/norman/types/convert"
)

type RegistryCredentialMapper struct {
}

func (e RegistryCredentialMapper) FromInternal(data map[string]interface{}) {
}

func (e RegistryCredentialMapper) ToInternal(data map[string]interface{}) error {
	if data == nil {
		return nil
	}

	if data["kind"] != "dockerCredential" {
		return nil
	}

	return addAuthInfo(data)
}

func addAuthInfo(data map[string]interface{}) error {

	registryMap := convert.ToMapInterface(data["registries"])
	for registry, regCred := range registryMap {
		if err := validateRegistryURL(registry); err != nil {
			return err
		}

		regCredMap := convert.ToMapInterface(regCred)

		username := convert.ToString(regCredMap["username"])
		if username == "" {
			continue
		}
		password := convert.ToString(regCredMap["password"])
		if password == "" {
			continue
		}
		auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", username, password)))
		regCredMap["auth"] = auth
	}

	return nil
}

// validateRegistryURL rejects registry addresses that would make image pulls fail, such as ones with stray whitespace.
func validateRegistryURL(registry string) error {
	if registry == "" || strings.IndexFunc(registry, unicode.IsSpace) >= 0 {
		return httperror.NewFieldAPIError(httperror.InvalidFormat, "registries", fmt.Sprintf("invalid registry URL %q: must not be empty or contain whitespace", registry))
	}
	raw := registry
	if !strings.Contains(raw, "://") {
		raw = "//" + raw
	}
	if u, err := url.Parse(raw); err != nil || u.Host == "" {
		return httperror.NewFieldAPIError(httperror.InvalidFormat, "registries", fmt.Sprintf("invalid registry URL %q", registry))
	}
	return nil
}

func (e RegistryCredentialMapper) ModifySchema(schema *types.Schema, schemas *types.Schemas) error {
	return nil
}
