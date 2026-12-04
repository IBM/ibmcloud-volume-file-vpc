/**
 * Copyright 2024 IBM Corp.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package e2e

import (
	"context"
	"fmt"
	"os"

	"github.com/IBM/ibmcloud-volume-file-vpc/e2e/testsuites"
	. "github.com/onsi/ginkgo/v2"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	clientset "k8s.io/client-go/kubernetes"
	"k8s.io/kubernetes/test/e2e/framework"
	admissionapi "k8s.io/pod-security-admission/api"
)

var _ = Describe("[ics-e2e] [sc_rfs] Dynamic Provisioning for RFS SC with Deployment", func() {
	f := framework.NewDefaultFramework("ics-e2e-deploy")
	f.NamespacePodSecurityEnforceLevel = admissionapi.LevelPrivileged
	var (
		cs clientset.Interface
		ns *v1.Namespace
	)

	BeforeEach(func() {
		cs = f.ClientSet
		ns = f.Namespace
		DeferCleanup(grantSCCToServiceAccount(cs, ns.Name))
	})

	It("with rfs profile sc: should create a pvc, deployment resources, write and read to volume, delete the pod", func() {
		payload := `{"metadata": {"labels": {"security.openshift.io/scc.podSecurityLabelSync": "false","pod-security.kubernetes.io/enforce": "privileged"}}}`
		_, labelerr := cs.CoreV1().Namespaces().Patch(context.TODO(), ns.Name, types.StrategicMergePatchType, []byte(payload), metav1.PatchOptions{})
		if labelerr != nil {
			panic(labelerr)
		}
		sc := "ibmc-vpc-file-regional"

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE/DELETE WITH DEFAULT BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE/DELETE WITH DEFAULT BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		reclaimPolicy := v1.PersistentVolumeReclaimDelete

		var replicaCount = int32(1)
		pod := testsuites.PodDetails{
			Cmd:      "echo 'hello world' >> /mnt/test-1/data && while true; do sleep 2; done",
			CmdExits: false,
			Volumes: []testsuites.VolumeDetails{
				{
					PVCName:       "ics-vol-rfs-",
					VolumeType:    sc,
					ClaimSize:     "15Gi",
					ReclaimPolicy: &reclaimPolicy,
					MountOptions:  []string{"rw"},
					VolumeMount: testsuites.VolumeMountDetails{
						NameGenerate:      "test-volume-",
						MountPathGenerate: "/mnt/test-",
					},
				},
			},
		}

		test := testsuites.DynamicallyProvisioneDeployWithVolWRTest{
			Pod: pod,
			PodCheck: &testsuites.PodExecCheck{
				Cmd:              []string{"cat", "/mnt/test-1/data"},
				ExpectedString01: "hello world\n",
				ExpectedString02: "hello world\nhello world\n",
			},
			ReplicaCount: replicaCount,
		}
		test.Run(cs, ns)
	})

	It("with rfs profile sc : should create a pvc, deployment resources, write and read to volume, delete the pod with max bandwidth ", func() {
		payload := `{"metadata": {"labels": {"security.openshift.io/scc.podSecurityLabelSync": "false","pod-security.kubernetes.io/enforce": "privileged"}}}`
		_, labelerr := cs.CoreV1().Namespaces().Patch(context.TODO(), ns.Name, types.StrategicMergePatchType, []byte(payload), metav1.PatchOptions{})
		if labelerr != nil {
			panic(labelerr)
		}
		sc := "ibmc-vpc-file-regional-max-bandwidth"

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE/DELETE WITH MAX BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE/DELETE WITH MAX BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		reclaimPolicy := v1.PersistentVolumeReclaimDelete

		var replicaCount = int32(1)
		pod := testsuites.PodDetails{
			Cmd:      "echo 'hello world' >> /mnt/test-1/data && while true; do sleep 2; done",
			CmdExits: false,
			Volumes: []testsuites.VolumeDetails{
				{
					PVCName:       "ics-vol-rfs-",
					VolumeType:    sc,
					ClaimSize:     "15Gi",
					ReclaimPolicy: &reclaimPolicy,
					MountOptions:  []string{"rw"},
					VolumeMount: testsuites.VolumeMountDetails{
						NameGenerate:      "test-volume-",
						MountPathGenerate: "/mnt/test-",
					},
				},
			},
		}

		test := testsuites.DynamicallyProvisioneDeployWithVolWRTest{
			Pod: pod,
			PodCheck: &testsuites.PodExecCheck{
				Cmd:              []string{"cat", "/mnt/test-1/data"},
				ExpectedString01: "hello world\n",
				ExpectedString02: "hello world\nhello world\n",
			},
			ReplicaCount: replicaCount,
		}
		test.Run(cs, ns)
	})

	It("with rfs profile sc: should provide default throughput and should create a pvc, deployment resources, write and read to volume, delete the pod", func() {
		payload := `{"metadata": {"labels": {"security.openshift.io/scc.podSecurityLabelSync": "false","pod-security.kubernetes.io/enforce": "privileged"}}}`
		_, labelerr := cs.CoreV1().Namespaces().Patch(context.TODO(), ns.Name, types.StrategicMergePatchType, []byte(payload), metav1.PatchOptions{})
		if labelerr != nil {
			panic(labelerr)
		}
		params := map[string]string{
			"profile":    "rfs",
			"throughput": "0",
		}
		sc := "custom-rfs-sc"
		createCustomRfsSC(cs, "custom-rfs-sc", params)
		defer deleteCustomRfsSC(cs, sc)

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE/DELETE WITH ZERO BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE/DELETE WITH ZERO BANDWIDTH FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		reclaimPolicy := v1.PersistentVolumeReclaimDelete

		var replicaCount = int32(1)
		pod := testsuites.PodDetails{
			Cmd:      "echo 'hello world' >> /mnt/test-1/data && while true; do sleep 2; done",
			CmdExits: false,
			Volumes: []testsuites.VolumeDetails{
				{
					PVCName:       "ics-vol-rfs-",
					VolumeType:    sc,
					ClaimSize:     "15Gi",
					ReclaimPolicy: &reclaimPolicy,
					MountOptions:  []string{"rw"},
					VolumeMount: testsuites.VolumeMountDetails{
						NameGenerate:      "test-volume-",
						MountPathGenerate: "/mnt/test-",
					},
				},
			},
		}

		test := testsuites.DynamicallyProvisioneDeployWithVolWRTest{
			Pod: pod,
			PodCheck: &testsuites.PodExecCheck{
				Cmd:              []string{"cat", "/mnt/test-1/data"},
				ExpectedString01: "hello world\n",
				ExpectedString02: "hello world\nhello world\n",
			},
			ReplicaCount: replicaCount,
		}
		test.Run(cs, ns)
	})

	It("with rfs profile sc: should fail when bandwidth is set to an invalid high value (9000)", func() {
		params := map[string]string{
			"profile":    "rfs",
			"throughput": "9000",
		}
		sc := "custom-rfs-sc-1"
		createCustomRfsSC(cs, sc, params)
		defer deleteCustomRfsSC(cs, sc)

		defer func() {
			if err := cs.StorageV1().StorageClasses().Delete(context.Background(), "custom-rfs-sc-1", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete StorageClass custom-rfs-sc-1: %v\n", err)
			}
		}()

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			panic(err)
		}

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE FAIL WITH INVALID BANDWIDTH (9000) FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE FAIL WITH INVALID BANDWIDTH (9000) FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		CreateRFSPVC("rfs-test-pvc", "rfs-test-sc", ns.Name, 9000, "10Gi", cs)

		defer func() {
			if err := cs.CoreV1().PersistentVolumeClaims(ns.Name).Delete(context.Background(), "rfs-test-pvc", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete PVC rfs-test-pvc: %v\n", err)
			}
		}()
	})

	It("with rfs profile sc: should fail when iops is provided for rfs profile", func() {
		params := map[string]string{
			"profile":    "rfs",
			"throughput": "100",
			"iops":       "36000",
		}
		sc := "custom-rfs-sc-2"
		createCustomRfsSC(cs, sc, params)
		defer deleteCustomRfsSC(cs, sc)
		defer func() {
			if err := cs.StorageV1().StorageClasses().Delete(context.Background(), "custom-rfs-sc-2", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete StorageClass custom-rfs-sc-1: %v\n", err)
			}
		}()

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE FAIL WITH IOPS PARAM FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE FAIL WITH IOPS PARAM FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		CreateRFSPVC("rfs-test-pvc", "rfs-test-sc", ns.Name, 100, "10Gi", cs)
		defer func() {
			if err := cs.CoreV1().PersistentVolumeClaims(ns.Name).Delete(context.Background(), "rfs-test-pvc", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete PVC rfs-test-pvc: %v\n", err)
			}
		}()
	})

	It("with rfs profile sc: should fail when zone is provided for rfs profile", func() {
		params := map[string]string{
			"profile":    "rfs",
			"throughput": "100",
			"zone":       "us-south-1",
		}
		sc := "custom-rfs-sc-3"
		createCustomRfsSC(cs, sc, params)
		defer deleteCustomRfsSC(cs, sc)
		defer func() {
			if err := cs.StorageV1().StorageClasses().Delete(context.Background(), "custom-rfs-sc-3", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete StorageClass custom-rfs-sc-1: %v\n", err)
			}
		}()

		fpointer, err = os.OpenFile(testResultFile, os.O_APPEND|os.O_WRONLY, 0644)

		DeferCleanup(func() {
			if fpointer != nil {
				if CurrentSpecReport().Failed() {
					fpointer.WriteString(fmt.Sprintf("❌ RFS: VERIFYING PVC CREATE FAIL WITH ZONE PARAM FOR %s STORAGE CLASS\n", sc))
				} else {
					fpointer.WriteString(fmt.Sprintf("✅ RFS: VERIFYING PVC CREATE FAIL WITH ZONE PARAM FOR %s STORAGE CLASS\n", sc))
				}
				fpointer.Close()
			}
		})

		CreateRFSPVC("rfs-test-pvc", "rfs-test-sc", ns.Name, 100, "10Gi", cs)
		defer func() {
			if err := cs.CoreV1().PersistentVolumeClaims(ns.Name).Delete(context.Background(), "rfs-test-pvc", metav1.DeleteOptions{}); err != nil {
				fmt.Printf("Warning: failed to delete PVC rfs-test-pvc: %v\n", err)
			}
		}()
	})
})

// =============================================================================
// VolumeAttributesClass (VAC) tests — rfs profile
//
// The driver does not check the volume's profile. It forwards iops/throughput
// to VPC, and VPC rejects parameters the profile does not accept
// (shares_bad_field_update_for_rfs_profile for rfs). The driver returns that backend
// error as gRPC InvalidArgument and csi-resizer records a VolumeModifyFailed
// event on the PVC; the specs assert on that code (see waitForVACRejected) and
// that the share is left unchanged. Use a separate VAC per profile.
//
// Scenario IDs: SC1–SC4 here (rfs), SC5–SC8 in dp2_test.go (dp2).
//
// SC1 — rfs PVC + VAC(iops + throughput) → rejected, iops is not accepted
// SC2 — rfs PVC + VAC(iops only)         → rejected, iops is not accepted
// SC3 — rfs PVC + VAC(throughput 99999)  → rejected, throughput out of range
// SC4 — rfs PVC + VAC(throughput 512)    → applied, share bandwidth is 512 Mbps
// =============================================================================

// wantCode pins the VPC error code in the event message so InvalidArgument from
// another source (driver validation, VPC 401/403/404/429) cannot satisfy a
// reject case. SC3 has no wantCode yet: set it once the code VPC returns for an
// out-of-range bandwidth is confirmed on a live run.
var rfsVACCases = []vacCase{
	{id: "SC1", profile: "rfs", summary: "iops+throughput", params: map[string]string{"iops": "500", "throughput": "512"}, reject: true, wantCode: "shares_bad_field_update_for_rfs_profile"},
	{id: "SC2", profile: "rfs", summary: "iops only", params: map[string]string{"iops": "500"}, reject: true, wantCode: "shares_bad_field_update_for_rfs_profile"},
	{id: "SC3", profile: "rfs", summary: "throughput out-of-range", params: map[string]string{"throughput": "99999"}, reject: true},
	{id: "SC4", profile: "rfs", summary: "throughput only, in-range", params: map[string]string{"throughput": "512"}, wantBandwidth: 512},
}

var _ = Describe("[ics-e2e] [vac] [rfs] VolumeAttributesClass tests for rfs profile", func() {
	f := framework.NewDefaultFramework("ics-e2e-vac-rfs")
	f.NamespacePodSecurityEnforceLevel = admissionapi.LevelPrivileged

	var (
		cs clientset.Interface
		ns *v1.Namespace
	)

	// rfs StorageClass name — read from env so it can be overridden per cluster.
	rfsSC := os.Getenv("RFS_SC")
	if rfsSC == "" {
		rfsSC = "ibmc-vpc-file-regional"
	}

	BeforeEach(func() {
		cs = f.ClientSet
		ns = f.Namespace
		skipIfVACUnsupported(cs)
		prepareVACNamespace(cs, ns.Name)
		DeferCleanup(grantSCCToServiceAccount(cs, ns.Name))
	})

	for _, c := range rfsVACCases {
		It(c.title(), func() {
			runVACSpec(cs, ns.Name, rfsSC, c)
		})
	}
})
