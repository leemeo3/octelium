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
	"fmt"
	"io"

	"github.com/pkg/errors"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer/json"
)

func RenderManifests(w io.Writer, o *Opts) error {
	objects := []runtime.Object{
		withSecretTypeMeta(getInitSecret(o)),
		withServiceAccountTypeMeta(getGenesisServiceAccount()),
		withClusterRoleTypeMeta(getGenesisRole()),
		withClusterRoleBindingTypeMeta(getGenesisRoleBinding()),
		withJobTypeMeta(getGenesisJob(o.ClusterDomain, o.Region.Metadata.Name, o.Version)),
	}

	for _, obj := range objects {
		if _, err := fmt.Fprintln(w, "---"); err != nil {
			return err
		}
		if err := yamlSerializer.Encode(obj, w); err != nil {
			return errors.Errorf("Could not render manifest: %+v", err)
		}
	}

	return nil
}

var yamlSerializer = json.NewYAMLSerializer(json.DefaultMetaFactory, nil, nil)

func withSecretTypeMeta(obj *corev1.Secret) *corev1.Secret {
	obj.TypeMeta = metav1.TypeMeta{
		APIVersion: "v1",
		Kind:       "Secret",
	}
	return obj
}

func withServiceAccountTypeMeta(obj *corev1.ServiceAccount) *corev1.ServiceAccount {
	obj.TypeMeta = metav1.TypeMeta{
		APIVersion: "v1",
		Kind:       "ServiceAccount",
	}
	return obj
}

func withClusterRoleTypeMeta(obj *rbacv1.ClusterRole) *rbacv1.ClusterRole {
	obj.TypeMeta = metav1.TypeMeta{
		APIVersion: "rbac.authorization.k8s.io/v1",
		Kind:       "ClusterRole",
	}
	return obj
}

func withClusterRoleBindingTypeMeta(obj *rbacv1.ClusterRoleBinding) *rbacv1.ClusterRoleBinding {
	obj.TypeMeta = metav1.TypeMeta{
		APIVersion: "rbac.authorization.k8s.io/v1",
		Kind:       "ClusterRoleBinding",
	}
	return obj
}

func withJobTypeMeta(obj *batchv1.Job) *batchv1.Job {
	obj.TypeMeta = metav1.TypeMeta{
		APIVersion: "batch/v1",
		Kind:       "Job",
	}
	return obj
}
