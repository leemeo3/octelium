// Copyright Octelium Labs, LLC. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package install

import (
	"bytes"
	"testing"

	"github.com/octelium/octelium/apis/cluster/cbootstrapv1"
	"github.com/octelium/octelium/apis/main/corev1"
	"github.com/octelium/octelium/apis/main/metav1"
	"github.com/stretchr/testify/require"
)

func TestRenderManifests(t *testing.T) {
	var out bytes.Buffer

	err := RenderManifests(&out, &Opts{
		ClusterDomain: "example.com",
		Version:       "v0.35.0",
		Region: &corev1.Region{
			Metadata: &metav1.Metadata{
				Name: "default",
			},
		},
		Bootstrap: &cbootstrapv1.Config{
			Spec: &cbootstrapv1.Config_Spec{
				PrimaryStorage: &cbootstrapv1.Config_Spec_PrimaryStorage{
					Type: &cbootstrapv1.Config_Spec_PrimaryStorage_Postgresql_{
						Postgresql: &cbootstrapv1.Config_Spec_PrimaryStorage_Postgresql{
							Username: "octelium",
							PasswordType: &cbootstrapv1.Config_Spec_PrimaryStorage_Postgresql_Password{
								Password: "postgres-password",
							},
							Host: "postgres.default.svc",
						},
					},
				},
				SecondaryStorage: &cbootstrapv1.Config_Spec_SecondaryStorage{
					Type: &cbootstrapv1.Config_Spec_SecondaryStorage_Redis_{
						Redis: &cbootstrapv1.Config_Spec_SecondaryStorage_Redis{
							PasswordType: &cbootstrapv1.Config_Spec_SecondaryStorage_Redis_Password{
								Password: "redis-password",
							},
							Host: "redis.default.svc",
						},
					},
				},
			},
		},
	})
	require.NoError(t, err)

	rendered := out.String()
	require.Contains(t, rendered, "kind: Secret")
	require.Contains(t, rendered, "name: octelium-init")
	require.Contains(t, rendered, "kind: ServiceAccount")
	require.Contains(t, rendered, "kind: ClusterRole")
	require.Contains(t, rendered, "kind: ClusterRoleBinding")
	require.Contains(t, rendered, "kind: Job")
	require.Contains(t, rendered, "name: octelium-genesis")
	require.Contains(t, rendered, "OCTELIUM_DOMAIN")
	require.Contains(t, rendered, "value: example.com")
}
