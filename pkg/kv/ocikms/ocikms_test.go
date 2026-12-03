// Copyright © 2024 Bank-Vaults Maintainers
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ocikms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/oracle/oci-go-sdk/v65/common/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigurationProviderDefaultFallback(t *testing.T) {
	t.Setenv(auth.ResourcePrincipalVersionEnvVar, "")

	provider, err := configurationProvider()
	require.NoError(t, err)
	require.NotNil(t, provider)

	_, isWorkloadIdentity := provider.(auth.ConfigurationProviderWithClaimAccess)
	assert.False(t, isWorkloadIdentity)
}

func TestConfigurationProviderOkeWorkloadIdentity(t *testing.T) {
	certPath := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(certPath, []byte("test-ca"), 0o600))

	t.Setenv(auth.ResourcePrincipalVersionEnvVar, auth.ResourcePrincipalVersion2_2)
	t.Setenv(auth.ResourcePrincipalRegionEnvVar, "eu-frankfurt-1")
	t.Setenv(auth.KubernetesServiceHostEnvVar, "127.0.0.1")
	t.Setenv(auth.OciKubernetesServiceAccountCertPath, certPath)

	provider, err := configurationProvider()
	require.NoError(t, err)
	require.NotNil(t, provider)

	_, isWorkloadIdentity := provider.(auth.ConfigurationProviderWithClaimAccess)
	assert.True(t, isWorkloadIdentity)

	region, err := provider.Region()
	require.NoError(t, err)
	assert.Equal(t, "eu-frankfurt-1", region)
}

func TestConfigurationProviderOkeWorkloadIdentityError(t *testing.T) {
	t.Setenv(auth.ResourcePrincipalVersionEnvVar, auth.ResourcePrincipalVersion2_2)
	t.Setenv(auth.OciKubernetesServiceAccountCertPath, filepath.Join(t.TempDir(), "missing-ca.crt"))

	provider, err := configurationProvider()
	require.Error(t, err)
	assert.Nil(t, provider)
}

func TestNewReturnsProviderError(t *testing.T) {
	t.Setenv(auth.ResourcePrincipalVersionEnvVar, "invalid")

	svc, err := New(nil, "ocid1.key.oc1..example", "https://example-crypto.kms.eu-frankfurt-1.oraclecloud.com")
	require.Error(t, err)
	assert.Nil(t, svc)
	assert.Contains(t, err.Error(), "error creating oracle configuration provider")
}

func TestNewReturnsClientError(t *testing.T) {
	certPath := filepath.Join(t.TempDir(), "ca.crt")
	require.NoError(t, os.WriteFile(certPath, []byte("test-ca"), 0o600))

	t.Setenv(auth.ResourcePrincipalVersionEnvVar, auth.ResourcePrincipalVersion2_2)
	t.Setenv(auth.ResourcePrincipalRegionEnvVar, "eu-frankfurt-1")
	t.Setenv(auth.KubernetesServiceHostEnvVar, "invalid host")
	t.Setenv(auth.OciKubernetesServiceAccountCertPath, certPath)

	svc, err := New(nil, "ocid1.key.oc1..example", "https://example-crypto.kms.eu-frankfurt-1.oraclecloud.com")
	require.Error(t, err)
	assert.Nil(t, svc)
	assert.Contains(t, err.Error(), "error creating oracle secret client")
	assert.Contains(t, err.Error(), "resourcePrincipalSessionTokens")
}
