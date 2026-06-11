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

package initcmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/octelium/octelium/apis/cluster/cbootstrapv1"
	"github.com/octelium/octelium/pkg/common/pbutils"
	"github.com/stretchr/testify/require"
)

func TestBootstrapConfigSample(t *testing.T) {
	bootstrapPath := filepath.Join("..", "..", "..", "..", "examples", "bootstrap-config.yaml")
	bootstrapBytes, err := os.ReadFile(bootstrapPath)
	require.NoError(t, err)

	bootstrap := &cbootstrapv1.Config{}
	require.NoError(t, pbutils.UnmarshalYAML(bootstrapBytes, bootstrap))
	require.NoError(t, validateBootstrap(bootstrap))
	require.NotNil(t, bootstrap.Spec.PrimaryStorage.GetPostgresql().GetPasswordFromSecret())
	require.NotNil(t, bootstrap.Spec.SecondaryStorage.GetRedis().GetPasswordFromSecret())
}
