/*
Copyright AppsCode Inc. and Contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1_test

import (
	"os"
	"testing"

	"github.com/kontainercloud/installer/apis/installer/v1alpha1"
	sc "kmodules.xyz/schema-checker"
)

func TestDefaultValues(t *testing.T) {
	checker := sc.New(
		os.DirFS("../../.."),
		sc.TestCase{Obj: v1alpha1.KubevirtCloudControllerManagerSpec{}},
		sc.TestCase{Obj: v1alpha1.KubevirtInfraCsiDriverSpec{}},
		sc.TestCase{Obj: v1alpha1.KubevirtTenantCsiDriverSpec{}},
		sc.TestCase{Obj: v1alpha1.LoadbalancerControllerSpec{}},
		sc.TestCase{Obj: v1alpha1.OpenstackCinderCsiSpec{}},
		sc.TestCase{Obj: v1alpha1.OpenstackCloudControllerManagerSpec{}},
	)
	checker.TestAll(t)
}
