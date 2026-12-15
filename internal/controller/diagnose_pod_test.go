package controller

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
)

var _ = Describe("diagnosePod pod-level states", func() {
	It("flags an unschedulable pending pod", func() {
		pod := &corev1.Pod{Status: corev1.PodStatus{
			Phase: corev1.PodPending,
			Conditions: []corev1.PodCondition{{
				Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: "Unschedulable", Message: "0/3 nodes available",
			}},
		}}
		d := diagnosePod(pod)
		Expect(d.Reason).To(Equal("Unschedulable"))
		Expect(d.Severity).To(Equal("Warning"))
	})

	It("reports a plain pending pod as Pending, not Healthy", func() {
		d := diagnosePod(&corev1.Pod{Status: corev1.PodStatus{Phase: corev1.PodPending}})
		Expect(d.Reason).To(Equal("Pending"))
		status := buildHealthReportStatus(&corev1.Pod{}, d)
		Expect(string(status.Conditions[0].Status)).To(Equal("False"))
	})

	It("flags a running pod that is not ready", func() {
		pod := &corev1.Pod{Status: corev1.PodStatus{
			Phase:      corev1.PodRunning,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionFalse}},
		}}
		d := diagnosePod(pod)
		Expect(d.Reason).To(Equal("NotReady"))
		Expect(d.Severity).To(Equal("Warning"))
	})

	It("keeps a ready running pod Healthy", func() {
		pod := &corev1.Pod{Status: corev1.PodStatus{
			Phase:      corev1.PodRunning,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
		}}
		Expect(diagnosePod(pod).Reason).To(Equal("Healthy"))
	})
})
