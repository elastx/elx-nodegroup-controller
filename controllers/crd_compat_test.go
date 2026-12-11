package controllers

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/elastx/elx-nodegroup-controller/api/v1alpha2"
)

// The CRD must keep accepting what clusters already run with: manifests
// still written as v1alpha1, and node-role labels, which are a main reason
// to use a NodeGroup.
var _ = Describe("NodeGroup CRD compatibility", func() {
	ctx := context.Background()

	It("still serves v1alpha1", func() {
		ng := &unstructured.Unstructured{}
		ng.SetGroupVersionKind(schema.GroupVersionKind{Group: "k8s.elx.cloud", Version: "v1alpha1", Kind: "NodeGroup"})
		ng.SetName("compat-v1alpha1")
		Expect(unstructured.SetNestedStringSlice(ng.Object, []string{"compat-node"}, "spec", "members")).To(Succeed())
		Expect(k8sClient.Create(ctx, ng)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, ng) })
	})

	It("accepts node-role.kubernetes.io/ labels", func() {
		ng := &v1alpha2.NodeGroup{
			ObjectMeta: metav1.ObjectMeta{Name: "compat-node-role"},
			Spec: v1alpha2.NodeGroupSpec{
				NodeGroupNames: []string{"compatrole"},
				Labels:         map[string]string{"node-role.kubernetes.io/worker": ""},
			},
		}
		Expect(k8sClient.Create(ctx, ng)).To(Succeed())
		DeferCleanup(func() { _ = k8sClient.Delete(ctx, ng) })
	})

	DescribeTable("still rejects reserved label prefixes",
		func(key string) {
			ng := &v1alpha2.NodeGroup{
				ObjectMeta: metav1.ObjectMeta{Name: "compat-reserved"},
				Spec: v1alpha2.NodeGroupSpec{
					NodeGroupNames: []string{"compatreserved"},
					Labels:         map[string]string{key: "x"},
				},
			}
			err := k8sClient.Create(ctx, ng)
			if err == nil {
				_ = k8sClient.Delete(ctx, ng)
			}
			Expect(err).To(MatchError(ContainSubstring("reserved")))
		},
		Entry("kubernetes.io/", "kubernetes.io/hostname"),
		Entry("k8s.io/", "k8s.io/foo"),
		Entry("node.kubernetes.io/", "node.kubernetes.io/instance-type"),
	)
})
