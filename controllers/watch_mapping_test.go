package controllers

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	k8sv1alpha2 "github.com/elastx/elx-nodegroup-controller/api/v1alpha2"
)

// A node that only matches a NodeGroup through spec.nodeGroupNames must
// still map to that NodeGroup, so a replaced node gets reconciled.
func TestFindNodeGroupsForMember_NodeGroupNames(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(scheme)
	_ = k8sv1alpha2.AddToScheme(scheme)

	byName := &k8sv1alpha2.NodeGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "by-name"},
		Spec:       k8sv1alpha2.NodeGroupSpec{NodeGroupNames: []string{"worker"}},
	}
	byMember := &k8sv1alpha2.NodeGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "by-member"},
		Spec:       k8sv1alpha2.NodeGroupSpec{Members: []string{"c1-worker-sto2-abcde"}},
	}
	other := &k8sv1alpha2.NodeGroup{
		ObjectMeta: metav1.ObjectMeta{Name: "other"},
		Spec:       k8sv1alpha2.NodeGroupSpec{NodeGroupNames: []string{"gpu"}},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(byName, byMember, other).
		WithIndex(&k8sv1alpha2.NodeGroup{}, membersField, func(o client.Object) []string {
			return o.(*k8sv1alpha2.NodeGroup).Spec.Members
		}).Build()
	r := &NodeGroupReconciler{Client: c, Scheme: scheme}

	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "c1-worker-sto2-abcde"}}
	got := map[string]int{}
	for _, req := range r.findNodeGroupsForMember(context.Background(), node) {
		got[req.Name]++
	}
	if got["by-name"] != 1 || got["by-member"] != 1 || got["other"] != 0 || len(got) != 2 {
		t.Fatalf("requests = %v, want by-name and by-member once each", got)
	}
}
