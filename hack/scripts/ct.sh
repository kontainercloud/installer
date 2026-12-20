#!/bin/bash

# Copyright AppsCode Inc. and Contributors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

set -eou pipefail

server_version=$(kubectl version -o json | jq -er '.serverVersion.gitVersion')

for dir in charts/*/; do
    dir=${dir%*/}
    dir=${dir##*/}
    num_files=$(find charts/${dir}/templates -type f | wc -l)
    echo $dir
    if [ $num_files -le 1 ] ||
        [[ "$dir" = "kubevirt-infra-csi-driver" ]] ||
        [[ "$dir" = "kubevirt-tenant-csi-driver" ]] ||
        [[ "$dir" = "kubevirt-cloud-controller-manager" ]] ||
        [[ "$dir" = "openstack-cloud-controller-manager" ]] ||
        [[ "$dir" = "openstack-cinder-csi" ]]; then
        make ct CT_COMMAND=lint TEST_CHARTS=charts/$dir
    else
        extra=""
        if [[ "$dir" = "loadbalancer-controller" ]]; then
            # The controller needs credentials at chart render time. CI never
            # creates a load balancer, so placeholder values are enough.
            credentials=(
                --set=openstackCreds.osAuthUrl=http://keystone.ci.invalid:5000/v3
                --set=openstackCreds.osPassword=ci-placeholder
                --set=openstackCreds.osProjectId=ci-placeholder
            )
            extra="--helm-lint-extra-args='${credentials[*]}'"
            if ! render_error=$(helm template ci "charts/$dir" --kube-version "$server_version" "${credentials[@]}" 2>&1 >/dev/null); then
                if [[ "$render_error" != *"chart requires kubeVersion:"* ]]; then
                    printf '%s\n' "$render_error" >&2
                    exit 1
                fi
                printf 'Linting %s on Kubernetes %s. %s\n' "$dir" "$server_version" "${render_error%%$'\n'*}"
                make ct CT_COMMAND=lint TEST_CHARTS="charts/$dir" CT_EXTRA_ARGS="$extra"
                continue
            fi
            extra+=" --helm-extra-set-args='${credentials[*]}'"
        fi
        ns=app-$(date +%s | head -c 6)
        kubectl create ns "$ns"
        make ct TEST_CHARTS=charts/$dir KUBE_NAMESPACE=$ns CT_EXTRA_ARGS="$extra"
        kubectl delete ns $ns || true
    fi
done
