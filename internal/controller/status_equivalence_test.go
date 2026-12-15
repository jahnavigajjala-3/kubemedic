package controller

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	observabilityv1alpha1 "github.com/jahnavigajjala-3/kubemedic/api/v1alpha1"
)

var _ = Describe("healthReportStatusEquivalent", func() {
	It("does not mutate the compared statuses", func() {
		ts := metav1.NewTime(time.Now())
		a := observabilityv1alpha1.HealthReportStatus{
			Phase:      "Running",
			Conditions: []metav1.Condition{{Type: "Ready", LastTransitionTime: ts}},
		}
		b := observabilityv1alpha1.HealthReportStatus{
			Phase:      "Pending",
			Conditions: []metav1.Condition{{Type: "Ready", LastTransitionTime: ts}},
		}
		Expect(healthReportStatusEquivalent(a, b)).To(BeFalse())
		Expect(a.Conditions[0].LastTransitionTime.IsZero()).To(BeFalse())
		Expect(b.Conditions[0].LastTransitionTime.IsZero()).To(BeFalse())
	})
})
