// Copyright The Shipwright Contributors
//
// SPDX-License-Identifier: Apache-2.0

package resources_test

import (
	"path"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	pipelineapi "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	buildapi "github.com/shipwright-io/build/pkg/apis/build/v1beta1"
	"github.com/shipwright-io/build/pkg/config"
	"github.com/shipwright-io/build/pkg/reconciler/buildrun/resources"
	test "github.com/shipwright-io/build/test/v1beta1_samples"
)

var _ = Describe("TaskRun Unit Tests", func() {
	var (
		cfg                  *config.Config
		build                *buildapi.Build
		buildRun             *buildapi.BuildRun
		buildStrategy        *buildapi.BuildStrategy
		clusterBuildStrategy *buildapi.ClusterBuildStrategy
		serviceAccountName   string
		ctl                  test.Catalog
	)

	BeforeEach(func() {
		cfg = config.NewDefaultConfig()
		serviceAccountName = "test-sa"

		// Load basic test objects
		var err error
		build, err = ctl.LoadBuildYAML([]byte(test.MinimalBuild))
		Expect(err).ToNot(HaveOccurred())

		buildRun, err = ctl.LoadBuildRunFromBytes([]byte(test.MinimalBuildRun))
		Expect(err).ToNot(HaveOccurred())

		buildStrategy, err = ctl.LoadBuildStrategyFromBytes([]byte(test.ClusterBuildStrategyNoOp))
		Expect(err).ToNot(HaveOccurred())

		clusterBuildStrategy, err = ctl.LoadCBSWithName("noop", []byte(test.ClusterBuildStrategyNoOp))
		Expect(err).ToNot(HaveOccurred())
	})

	Describe("GenerateTaskRun", func() {
		Context("with valid inputs", func() {
			It("should generate a TaskRun with BuildStrategy", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())
				Expect(taskRun.GenerateName).To(Equal(buildRun.Name + "-"))
				Expect(taskRun.Namespace).To(Equal(buildRun.Namespace))
				Expect(taskRun.Spec.ServiceAccountName).To(Equal(serviceAccountName))
				Expect(taskRun.Spec.TaskSpec).ToNot(BeNil())
				Expect(len(taskRun.Spec.Workspaces)).To(Equal(1))
				Expect(taskRun.Spec.Workspaces[0].Name).To(Equal("source"))
			})

			It("should generate a TaskRun with ClusterBuildStrategy", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, clusterBuildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())
				Expect(taskRun.GenerateName).To(Equal(buildRun.Name + "-"))
				Expect(taskRun.Namespace).To(Equal(buildRun.Namespace))
				Expect(taskRun.Spec.ServiceAccountName).To(Equal(serviceAccountName))
				Expect(taskRun.Spec.TaskSpec).ToNot(BeNil())
				Expect(len(taskRun.Spec.Workspaces)).To(Equal(1))
				Expect(taskRun.Spec.Workspaces[0].Name).To(Equal("source"))
			})

			It("should include proper labels", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Labels).ToNot(BeNil())
				Expect(taskRun.Labels[buildapi.LabelBuildRun]).To(Equal(buildRun.Name))
				Expect(taskRun.Labels[buildapi.LabelBuildRunGeneration]).To(Equal(strconv.FormatInt(buildRun.Generation, 10)))

				if build.Name != "" {
					Expect(taskRun.Labels[buildapi.LabelBuild]).To(Equal(build.Name))
					Expect(taskRun.Labels[buildapi.LabelBuildGeneration]).To(Equal(strconv.FormatInt(build.Generation, 10)))
				}
			})

			It("should include base parameters", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Check that base parameters are included
				paramNames := make(map[string]bool)
				for _, param := range taskRun.Spec.Params {
					paramNames[param.Name] = true
				}

				Expect(paramNames).To(HaveKey("shp-output-image"))
				Expect(paramNames).To(HaveKey("shp-output-insecure"))
				Expect(paramNames).To(HaveKey("shp-source-root"))
				Expect(paramNames).To(HaveKey("shp-source-context"))
			})

			It("should include TaskSpec parameters", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				taskSpecParamNames := make(map[string]bool)
				for _, param := range taskRun.Spec.TaskSpec.Params {
					taskSpecParamNames[param.Name] = true
				}

				Expect(taskSpecParamNames).To(HaveKey("shp-output-image"))
				Expect(taskSpecParamNames).To(HaveKey("shp-output-insecure"))
				Expect(taskSpecParamNames).To(HaveKey("shp-source-root"))
				Expect(taskSpecParamNames).To(HaveKey("shp-source-context"))
			})

			It("should include workspaces", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(len(taskRun.Spec.TaskSpec.Workspaces)).To(Equal(1))
				Expect(taskRun.Spec.TaskSpec.Workspaces[0].Name).To(Equal("source"))
			})

			It("should include results", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(len(taskRun.Spec.TaskSpec.Results)).To(BeNumerically(">", 0))

				// Check for standard results
				resultNames := make(map[string]bool)
				for _, result := range taskRun.Spec.TaskSpec.Results {
					resultNames[result.Name] = true
				}

				Expect(resultNames).To(HaveKey("shp-image-digest"))
				Expect(resultNames).To(HaveKey("shp-image-size"))
			})
		})

		Context("with timeout configuration", func() {
			It("should use BuildRun timeout when specified", func() {
				duration := metav1.Duration{Duration: 5 * time.Minute}
				buildRun.Spec.Timeout = &duration

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.Timeout).ToNot(BeNil())
				Expect(taskRun.Spec.Timeout.Duration).To(Equal(5 * time.Minute))
			})

			It("should use Build timeout when BuildRun timeout is not specified", func() {
				duration := metav1.Duration{Duration: 10 * time.Minute}
				build.Spec.Timeout = &duration

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.Timeout).ToNot(BeNil())
				Expect(taskRun.Spec.Timeout.Duration).To(Equal(10 * time.Minute))
			})

			It("should prefer BuildRun timeout over Build timeout", func() {
				buildDuration := metav1.Duration{Duration: 10 * time.Minute}
				buildRunDuration := metav1.Duration{Duration: 5 * time.Minute}

				build.Spec.Timeout = &buildDuration
				buildRun.Spec.Timeout = &buildRunDuration

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.Timeout).ToNot(BeNil())
				Expect(taskRun.Spec.Timeout.Duration).To(Equal(5 * time.Minute))
			})

			It("should have no timeout when neither Build nor BuildRun specify timeout", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.Timeout).To(BeNil())
			})
		})

		Context("with node selectors", func() {
			It("should use BuildRun node selector when specified", func() {
				buildRun.Spec.NodeSelector = map[string]string{
					"node-type": "buildrun-node",
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(Equal(buildRun.Spec.NodeSelector))
			})

			It("should use Build node selector when BuildRun node selector is not specified", func() {
				build.Spec.NodeSelector = map[string]string{
					"node-type": "build-node",
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(Equal(build.Spec.NodeSelector))
			})

			It("should prefer BuildRun node selector over Build node selector", func() {
				build.Spec.NodeSelector = map[string]string{
					"node-type": "build-node",
				}
				buildRun.Spec.NodeSelector = map[string]string{
					"node-type": "buildrun-node",
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(Equal(buildRun.Spec.NodeSelector))
			})

			It("should merge node selectors from Build and BuildRun", func() {
				build.Spec.NodeSelector = map[string]string{
					"build-key": "build-value",
				}
				buildRun.Spec.NodeSelector = map[string]string{
					"buildrun-key": "buildrun-value",
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(HaveKeyWithValue("build-key", "build-value"))
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(HaveKeyWithValue("buildrun-key", "buildrun-value"))
			})
		})

		Context("with tolerations", func() {
			It("should use BuildRun tolerations when specified", func() {
				buildRun.Spec.Tolerations = []corev1.Toleration{
					{
						Key:      "buildrun-key",
						Operator: corev1.TolerationOpEqual,
						Value:    "buildrun-value",
						Effect:   corev1.TaintEffectNoSchedule,
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(len(taskRun.Spec.PodTemplate.Tolerations)).To(Equal(1))
				Expect(taskRun.Spec.PodTemplate.Tolerations[0].Key).To(Equal("buildrun-key"))
			})

			It("should use Build tolerations when BuildRun tolerations are not specified", func() {
				build.Spec.Tolerations = []corev1.Toleration{
					{
						Key:      "build-key",
						Operator: corev1.TolerationOpEqual,
						Value:    "build-value",
						Effect:   corev1.TaintEffectNoSchedule,
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(len(taskRun.Spec.PodTemplate.Tolerations)).To(Equal(1))
				Expect(taskRun.Spec.PodTemplate.Tolerations[0].Key).To(Equal("build-key"))
			})

			It("should prefer BuildRun tolerations over Build tolerations for same key", func() {
				build.Spec.Tolerations = []corev1.Toleration{
					{
						Key:      "same-key",
						Operator: corev1.TolerationOpEqual,
						Value:    "build-value",
						Effect:   corev1.TaintEffectNoSchedule,
					},
				}
				buildRun.Spec.Tolerations = []corev1.Toleration{
					{
						Key:      "same-key",
						Operator: corev1.TolerationOpEqual,
						Value:    "buildrun-value",
						Effect:   corev1.TaintEffectNoSchedule,
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(len(taskRun.Spec.PodTemplate.Tolerations)).To(Equal(1))
				Expect(taskRun.Spec.PodTemplate.Tolerations[0].Value).To(Equal("buildrun-value"))
			})

			It("should set default effect to NoSchedule when not specified", func() {
				buildRun.Spec.Tolerations = []corev1.Toleration{
					{
						Key:      "test-key",
						Operator: corev1.TolerationOpEqual,
						Value:    "test-value",
						// Effect not specified
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(len(taskRun.Spec.PodTemplate.Tolerations)).To(Equal(1))
				Expect(taskRun.Spec.PodTemplate.Tolerations[0].Effect).To(Equal(corev1.TaintEffectNoSchedule))
			})
		})

		Context("with scheduler name", func() {
			It("should use BuildRun scheduler name when specified", func() {
				schedulerName := "buildrun-scheduler"
				buildRun.Spec.SchedulerName = &schedulerName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SchedulerName).To(Equal(schedulerName))
			})

			It("should use Build scheduler name when BuildRun scheduler name is not specified", func() {
				schedulerName := "build-scheduler"
				build.Spec.SchedulerName = &schedulerName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SchedulerName).To(Equal(schedulerName))
			})

			It("should prefer BuildRun scheduler name over Build scheduler name", func() {
				buildSchedulerName := "build-scheduler"
				buildRunSchedulerName := "buildrun-scheduler"

				build.Spec.SchedulerName = &buildSchedulerName
				buildRun.Spec.SchedulerName = &buildRunSchedulerName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SchedulerName).To(Equal(buildRunSchedulerName))
			})
		})

		Context("with runtimeClassName", func() {
			It("should use BuildRun runtimeClassName when specified", func() {
				runtimeClassName := "kata-containers"
				buildRun.Spec.RuntimeClassName = &runtimeClassName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.RuntimeClassName).ToNot(BeNil())
				Expect(*taskRun.Spec.PodTemplate.RuntimeClassName).To(Equal(runtimeClassName))
			})

			It("should use Build runtimeClassName when BuildRun runtimeClassName is not specified", func() {
				runtimeClassName := "gvisor"
				build.Spec.RuntimeClassName = &runtimeClassName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.RuntimeClassName).ToNot(BeNil())
				Expect(*taskRun.Spec.PodTemplate.RuntimeClassName).To(Equal(runtimeClassName))
			})

			It("should prefer BuildRun runtimeClassName over Build runtimeClassName", func() {
				buildRuntimeClassName := "gvisor"
				buildRunRuntimeClassName := "kata-containers"

				build.Spec.RuntimeClassName = &buildRuntimeClassName
				buildRun.Spec.RuntimeClassName = &buildRunRuntimeClassName

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.RuntimeClassName).ToNot(BeNil())
				Expect(*taskRun.Spec.PodTemplate.RuntimeClassName).To(Equal(buildRunRuntimeClassName))
			})
		})

		Context("with hostUsers", func() {
			It("should not set hostUsers when none of BuildStrategy, Build or BuildRun specify it", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				if taskRun.Spec.PodTemplate != nil {
					Expect(taskRun.Spec.PodTemplate.HostUsers).To(BeNil())
				}
			})

			It("should use BuildStrategy hostUsers when Build and BuildRun do not specify it", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.HostUsers).To(Equal(ptr.To(false)))
			})

			It("should prefer Build hostUsers over BuildStrategy hostUsers true", func() {
				buildStrategy.Spec.HostUsers = ptr.To(true)
				build.Spec.HostUsers = ptr.To(false)

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.HostUsers).To(Equal(ptr.To(false)))
			})

			It("should not let Build or BuildRun opt out of a user namespace that the BuildStrategy requires", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)
				build.Spec.HostUsers = ptr.To(true)
				buildRun.Spec.HostUsers = ptr.To(true)

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.HostUsers).To(Equal(ptr.To(false)))
			})

			It("should prefer BuildRun hostUsers over Build and BuildStrategy hostUsers", func() {
				buildStrategy.Spec.HostUsers = ptr.To(true)
				build.Spec.HostUsers = ptr.To(true)
				buildRun.Spec.HostUsers = ptr.To(false)

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.HostUsers).To(Equal(ptr.To(false)))
			})

			It("should keep other pod template settings when hostUsers is set", func() {
				build.Spec.NodeSelector = map[string]string{"kubernetes.io/hostname": "node-1"}
				buildRun.Spec.HostUsers = ptr.To(false)

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(HaveKeyWithValue("kubernetes.io/hostname", "node-1"))
				Expect(taskRun.Spec.PodTemplate.HostUsers).To(Equal(ptr.To(false)))
			})

			It("should run the pod as the BuildStrategy user when the BuildStrategy sets hostUsers false", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 1000, RunAsGroup: 1001}
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(Equal(&corev1.PodSecurityContext{
					RunAsUser:  ptr.To[int64](1000),
					RunAsGroup: ptr.To[int64](1001),
				}))
			})

			It("should run the pod as the BuildStrategy user when the BuildRun sets hostUsers false", func() {
				buildRun.Spec.HostUsers = ptr.To(false)
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 1000, RunAsGroup: 1001}
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(Equal(&corev1.PodSecurityContext{
					RunAsUser:  ptr.To[int64](1000),
					RunAsGroup: ptr.To[int64](1001),
				}))
			})

			It("should not set a pod security context when hostUsers is not set", func() {
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 1000, RunAsGroup: 1001}
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(BeNil())
			})

			It("should not set a pod security context when hostUsers is true", func() {
				build.Spec.HostUsers = ptr.To(true)
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 1000, RunAsGroup: 1001}
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(BeNil())
			})

			It("should not set a pod security context when the BuildStrategy runs as root", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 0, RunAsGroup: 0}
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(BeNil())
			})

			It("should not set a pod security context when the BuildStrategy has none", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)
				buildStrategy.Spec.SecurityContext = nil
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate).ToNot(BeNil())
				Expect(taskRun.Spec.PodTemplate.SecurityContext).To(BeNil())
			})

			It("should keep the user of a BuildStrategy step that differs from the pod user", func() {
				buildStrategy.Spec.HostUsers = ptr.To(false)
				buildStrategy.Spec.SecurityContext = &buildapi.BuildStrategySecurityContext{RunAsUser: 1000, RunAsGroup: 1000}
				buildStrategy.Spec.Steps[0].SecurityContext = &corev1.SecurityContext{RunAsUser: ptr.To[int64](0), RunAsGroup: ptr.To[int64](0)}
				stepName := buildStrategy.Spec.Steps[0].Name
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.PodTemplate.SecurityContext.RunAsUser).To(Equal(ptr.To[int64](1000)))
				Expect(taskRun.Spec.TaskSpec.Steps).To(ContainElement(SatisfyAll(
					HaveField("Name", stepName),
					HaveField("SecurityContext.RunAsUser", Equal(ptr.To[int64](0))),
					HaveField("SecurityContext.RunAsGroup", Equal(ptr.To[int64](0))),
				)))
			})
		})

		Context("with output image configuration", func() {
			It("should use BuildRun output image when specified", func() {
				buildRun.Spec.Output = &buildapi.Image{
					Image: "registry.com/buildrun-image:latest",
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-output-image parameter
				var outputImageParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-output-image" {
						outputImageParam = &param
						break
					}
				}

				Expect(outputImageParam).ToNot(BeNil())
				Expect(outputImageParam.Value.StringVal).To(Equal("registry.com/buildrun-image:latest"))
			})

			It("should use Build output image when BuildRun output image is not specified", func() {
				build.Spec.Output.Image = "registry.com/build-image:latest"

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-output-image parameter
				var outputImageParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-output-image" {
						outputImageParam = &param
						break
					}
				}

				Expect(outputImageParam).ToNot(BeNil())
				Expect(outputImageParam.Value.StringVal).To(Equal("registry.com/build-image:latest"))
			})

			It("should handle insecure flag from BuildRun", func() {
				insecure := true
				buildRun.Spec.Output = &buildapi.Image{
					Image:    "registry.com/image:latest",
					Insecure: &insecure,
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-output-insecure parameter
				var insecureParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-output-insecure" {
						insecureParam = &param
						break
					}
				}

				Expect(insecureParam).ToNot(BeNil())
				Expect(insecureParam.Value.StringVal).To(Equal("true"))
			})

			It("should handle insecure flag from Build when BuildRun doesn't specify it", func() {
				insecure := true
				build.Spec.Output.Insecure = &insecure

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-output-insecure parameter
				var insecureParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-output-insecure" {
						insecureParam = &param
						break
					}
				}

				Expect(insecureParam).ToNot(BeNil())
				Expect(insecureParam.Value.StringVal).To(Equal("true"))
			})
		})

		Context("with source context directory", func() {
			It("should set source context to workspace root when no context dir is specified", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-source-context parameter
				var sourceContextParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-source-context" {
						sourceContextParam = &param
						break
					}
				}

				Expect(sourceContextParam).ToNot(BeNil())
				Expect(sourceContextParam.Value.StringVal).To(Equal("/workspace/source"))
			})

			It("should set source context to context dir when specified", func() {
				contextDir := "sub/directory"
				build.Spec.Source = &buildapi.Source{
					ContextDir: &contextDir,
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Find the shp-source-context parameter
				var sourceContextParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-source-context" {
						sourceContextParam = &param
						break
					}
				}

				Expect(sourceContextParam).ToNot(BeNil())
				Expect(sourceContextParam.Value.StringVal).To(Equal(path.Join("/workspace/source", contextDir)))
			})
		})

		Context("with environment variables", func() {
			It("should handle environment variables from Build", func() {
				build.Spec.Env = []corev1.EnvVar{
					{Name: "BUILD_ENV", Value: "build-value"},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				// Environment variables should be merged into strategy steps
				if len(taskRun.Spec.TaskSpec.Steps) > 0 {
					// Check if any step has the environment variable
					found := false
					for _, step := range taskRun.Spec.TaskSpec.Steps {
						for _, env := range step.Env {
							if env.Name == "BUILD_ENV" && env.Value == "build-value" {
								found = true
								break
							}
						}
						if found {
							break
						}
					}
					// Note: Env vars are only added to strategy steps, not all steps
				}
			})

			It("should handle environment variables from BuildRun", func() {
				buildRun.Spec.Env = []corev1.EnvVar{
					{Name: "BUILDRUN_ENV", Value: "buildrun-value"},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())
			})

			It("should prefer BuildRun environment variables over Build environment variables", func() {
				build.Spec.Env = []corev1.EnvVar{
					{Name: "SAME_ENV", Value: "build-value"},
				}
				buildRun.Spec.Env = []corev1.EnvVar{
					{Name: "SAME_ENV", Value: "buildrun-value"},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())
			})

			Describe("should handle environment for enabling service links", func() {
				DescribeTable("Service links toggle",
					func(expected bool) {
						orig := cfg.EnableServiceLinks
						DeferCleanup(func() {
							cfg.EnableServiceLinks = orig
						})

						cfg.EnableServiceLinks = expected
						taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

						Expect(err).ToNot(HaveOccurred())
						Expect(taskRun).ToNot(BeNil())
						Expect(*taskRun.Spec.PodTemplate).ToNot(BeNil())
						Expect(*taskRun.Spec.PodTemplate.EnableServiceLinks).To(Equal(expected))
					},
					Entry("Enable", true),
					Entry("Disable", false),
				)
			})
		})

		Context("with embedded Build (empty build name)", func() {
			It("should not include Build labels when build name is empty", func() {
				build.Name = ""

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Labels).ToNot(BeNil())
				Expect(taskRun.Labels[buildapi.LabelBuildRun]).To(Equal(buildRun.Name))
				Expect(taskRun.Labels).ToNot(HaveKey(buildapi.LabelBuild))
				Expect(taskRun.Labels).ToNot(HaveKey(buildapi.LabelBuildGeneration))
			})
		})

		Context("with strategy parameters", func() {
			It("should include strategy parameters in TaskSpec", func() {
				// Use a build strategy that already has parameters
				paramBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.BuildStrategyWithParameters))
				Expect(err).ToNot(HaveOccurred())

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, paramBuildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Check that the parameter is included in TaskSpec
				paramFound := false
				for _, param := range taskRun.Spec.TaskSpec.Params {
					if param.Name == "sleep-time" {
						paramFound = true
						Expect(param.Description).To(Equal("time in seconds for sleeping"))
						Expect(param.Type).To(Equal(pipelineapi.ParamTypeString))
						Expect(param.Default).ToNot(BeNil())
						Expect(param.Default.StringVal).To(Equal("1"))
						break
					}
				}
				Expect(paramFound).To(BeTrue())
			})

			It("should handle array type parameters", func() {
				// Use a build strategy that already has array parameters
				paramBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.BuildStrategyWithParameters))
				Expect(err).ToNot(HaveOccurred())

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, paramBuildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Check that the array parameter is included in TaskSpec
				paramFound := false
				for _, param := range taskRun.Spec.TaskSpec.Params {
					if param.Name == "array-param" {
						paramFound = true
						Expect(param.Description).To(Equal("An arbitrary array"))
						Expect(param.Type).To(Equal(pipelineapi.ParamTypeArray))
						Expect(param.Default).ToNot(BeNil())
						Expect(param.Default.ArrayVal).To(Equal([]string{}))
						break
					}
				}
				Expect(paramFound).To(BeTrue())
			})
		})

		Context("with strategy steps", func() {
			It("should include strategy steps in TaskSpec", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(len(taskRun.Spec.TaskSpec.Steps)).To(BeNumerically(">", 0))

				// The exact number of steps depends on the strategy and source configuration
				// but we should have at least the strategy steps
				strategyStepFound := false
				for _, step := range taskRun.Spec.TaskSpec.Steps {
					// Check if this is one of the strategy steps
					for _, strategyStep := range buildStrategy.Spec.Steps {
						if step.Name == strategyStep.Name {
							strategyStepFound = true
							Expect(step.Image).To(Equal(strategyStep.Image))
							break
						}
					}
					if strategyStepFound {
						break
					}
				}
				Expect(strategyStepFound).To(BeTrue())
			})
		})

		Context("with volumes", func() {
			It("should handle strategy volumes", func() {
				// Create a build strategy with volumes for this test
				volumeBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.ClusterBuildStrategyNoOp))
				Expect(err).ToNot(HaveOccurred())

				// Add a volume to the build strategy
				volumeBuildStrategy.Spec.Volumes = []buildapi.BuildStrategyVolume{
					{
						Name: "test-volume",
						VolumeSource: corev1.VolumeSource{
							EmptyDir: &corev1.EmptyDirVolumeSource{},
						},
					},
				}

				// Add a volume mount to the strategy step
				if len(volumeBuildStrategy.Spec.Steps) > 0 {
					volumeBuildStrategy.Spec.Steps[0].VolumeMounts = []corev1.VolumeMount{
						{
							Name:      "test-volume",
							MountPath: "/test",
						},
					}
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, volumeBuildStrategy)

				Expect(err).ToNot(HaveOccurred())

				// Check that the volume is included in TaskSpec
				volumeFound := false
				for _, volume := range taskRun.Spec.TaskSpec.Volumes {
					if volume.Name == "test-volume" {
						volumeFound = true
						Expect(volume.EmptyDir).ToNot(BeNil())
						break
					}
				}
				Expect(volumeFound).To(BeTrue())
			})
		})

		Context("error handling", func() {
			It("should handle invalid parameters gracefully", func() {
				// Create a build with a parameter that doesn't exist in strategy
				buildWithInvalidParam := build.DeepCopy()
				buildWithInvalidParam.Spec.ParamValues = []buildapi.ParamValue{
					{
						Name:        "nonexistent-param",
						SingleValue: &buildapi.SingleValue{Value: stringPtr("some-value")},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, buildWithInvalidParam, buildRun, serviceAccountName, buildStrategy)

				Expect(err).To(HaveOccurred())
				Expect(taskRun).To(BeNil())
				Expect(err.Error()).To(ContainSubstring("not defined in the build strategy"))
			})
		})
	})

	Context("with annotations", func() {
		It("should propagate strategy annotations to TaskRun", func() {
			annotationStrategy, err := ctl.LoadCBSWithName("kaniko", []byte(test.ClusterBuildStrategyWithAnnotations))
			Expect(err).ToNot(HaveOccurred())

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, annotationStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun.Annotations).ToNot(BeNil())

			// Check that propagatable annotations are included (only kubernetes.io/ingress-bandwidth should be propagated)
			Expect(taskRun.Annotations).To(HaveKey("kubernetes.io/ingress-bandwidth"))
			Expect(taskRun.Annotations["kubernetes.io/ingress-bandwidth"]).To(Equal("1M"))

			// Check that non-propagatable annotations are filtered out
			Expect(taskRun.Annotations).ToNot(HaveKey("clusterbuildstrategy.shipwright.io/dummy"))
			Expect(taskRun.Annotations).ToNot(HaveKey("kubectl.kubernetes.io/last-applied-configuration"))
		})

		It("should not add annotations when strategy has none", func() {
			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			// TaskRun should have no annotations or empty annotations
			if taskRun.Annotations != nil {
				Expect(len(taskRun.Annotations)).To(Equal(0))
			}
		})
	})

	Context("with volume overrides", func() {
		It("should use BuildRun volume overrides when specified", func() {
			// Create a build strategy that has the volume to be overridden
			strategyWithVolume := buildStrategy.DeepCopy()
			overridable := true
			strategyWithVolume.Spec.Volumes = []buildapi.BuildStrategyVolume{
				{
					Name:        "buildrun-volume",
					Overridable: &overridable,
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			}

			buildRun.Spec.Volumes = []buildapi.BuildVolume{
				{
					Name: "buildrun-volume",
					VolumeSource: corev1.VolumeSource{
						ConfigMap: &corev1.ConfigMapVolumeSource{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "buildrun-config",
							},
						},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithVolume)

			Expect(err).ToNot(HaveOccurred())

			// Check that BuildRun volume override is used in TaskSpec
			volumeFound := false
			for _, volume := range taskRun.Spec.TaskSpec.Volumes {
				if volume.Name == "buildrun-volume" {
					volumeFound = true
					Expect(volume.ConfigMap).ToNot(BeNil())
					Expect(volume.ConfigMap.Name).To(Equal("buildrun-config"))
					Expect(volume.EmptyDir).To(BeNil()) // Should not have the original EmptyDir
					break
				}
			}
			Expect(volumeFound).To(BeTrue())
		})

		It("should use Build volume overrides when BuildRun volumes are not specified", func() {
			// Create a build strategy that has the volume to be overridden
			strategyWithVolume := buildStrategy.DeepCopy()
			overridable := true
			strategyWithVolume.Spec.Volumes = []buildapi.BuildStrategyVolume{
				{
					Name:        "build-volume",
					Overridable: &overridable,
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			}

			build.Spec.Volumes = []buildapi.BuildVolume{
				{
					Name: "build-volume",
					VolumeSource: corev1.VolumeSource{
						Secret: &corev1.SecretVolumeSource{
							SecretName: "build-secret",
						},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithVolume)

			Expect(err).ToNot(HaveOccurred())

			// Check that Build volume override is used in TaskSpec
			volumeFound := false
			for _, volume := range taskRun.Spec.TaskSpec.Volumes {
				if volume.Name == "build-volume" {
					volumeFound = true
					Expect(volume.Secret).ToNot(BeNil())
					Expect(volume.Secret.SecretName).To(Equal("build-secret"))
					Expect(volume.EmptyDir).To(BeNil()) // Should not have the original EmptyDir
					break
				}
			}
			Expect(volumeFound).To(BeTrue())
		})

		It("should prefer BuildRun volumes over Build volumes for same name", func() {
			// Create a build strategy that has the volume to be overridden
			strategyWithVolume := buildStrategy.DeepCopy()
			overridable := true
			strategyWithVolume.Spec.Volumes = []buildapi.BuildStrategyVolume{
				{
					Name:        "shared-volume",
					Overridable: &overridable,
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			}

			build.Spec.Volumes = []buildapi.BuildVolume{
				{
					Name: "shared-volume",
					VolumeSource: corev1.VolumeSource{
						Secret: &corev1.SecretVolumeSource{
							SecretName: "build-secret",
						},
					},
				},
			}

			buildRun.Spec.Volumes = []buildapi.BuildVolume{
				{
					Name: "shared-volume",
					VolumeSource: corev1.VolumeSource{
						ConfigMap: &corev1.ConfigMapVolumeSource{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "buildrun-config",
							},
						},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithVolume)

			Expect(err).ToNot(HaveOccurred())

			// Check that BuildRun volume takes precedence over Build volume
			volumeFound := false
			for _, volume := range taskRun.Spec.TaskSpec.Volumes {
				if volume.Name == "shared-volume" {
					volumeFound = true
					Expect(volume.ConfigMap).ToNot(BeNil())
					Expect(volume.ConfigMap.Name).To(Equal("buildrun-config"))
					Expect(volume.Secret).To(BeNil())
					Expect(volume.EmptyDir).To(BeNil())
					break
				}
			}
			Expect(volumeFound).To(BeTrue())
		})
	})

	Context("with retention policies", func() {
		It("should handle Build retention configuration", func() {
			failedLimit := uint(3)
			succeededLimit := uint(2)
			build.Spec.Retention = &buildapi.BuildRetention{
				FailedLimit:    &failedLimit,
				SucceededLimit: &succeededLimit,
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
			// Retention policies don't directly affect TaskRun generation,
			// but they should not cause errors
		})

		It("should handle BuildRun retention configuration", func() {
			ttlAfterFailed := metav1.Duration{Duration: 10 * time.Minute}
			ttlAfterSucceeded := metav1.Duration{Duration: 5 * time.Minute}
			buildRun.Spec.Retention = &buildapi.BuildRunRetention{
				TTLAfterFailed:    &ttlAfterFailed,
				TTLAfterSucceeded: &ttlAfterSucceeded,
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
		})
	})

	Context("with complex parameter validation", func() {
		It("should handle array parameters correctly", func() {
			paramBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.BuildStrategyWithParameters))
			Expect(err).ToNot(HaveOccurred())

			// Create a build with array parameter
			buildWithArrayParam := build.DeepCopy()
			buildWithArrayParam.Spec.ParamValues = []buildapi.ParamValue{
				{
					Name: "array-param",
					Values: []buildapi.SingleValue{
						{Value: stringPtr("1")},
						{Value: stringPtr("2")},
						{Value: stringPtr("3")},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, buildWithArrayParam, buildRun, serviceAccountName, paramBuildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check that the array parameter is included
			paramFound := false
			for _, param := range taskRun.Spec.Params {
				if param.Name == "array-param" {
					paramFound = true
					Expect(param.Value.ArrayVal).To(Equal([]string{"1", "2", "3"}))
					break
				}
			}
			Expect(paramFound).To(BeTrue())
		})

		It("should handle parameters with defaults", func() {
			paramBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.BuildStrategyWithParameters))
			Expect(err).ToNot(HaveOccurred())

			// Don't provide the sleep-time parameter, let it use default
			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, paramBuildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check that the parameter definition is included in TaskSpec with default
			paramFound := false
			for _, param := range taskRun.Spec.TaskSpec.Params {
				if param.Name == "sleep-time" {
					paramFound = true
					Expect(param.Default).ToNot(BeNil())
					Expect(param.Default.StringVal).To(Equal("1")) // default value in TaskSpec
					break
				}
			}
			Expect(paramFound).To(BeTrue())
		})

		It("should override parameter defaults when specified", func() {
			paramBuildStrategy, err := ctl.LoadBuildStrategyFromBytes([]byte(test.BuildStrategyWithParameters))
			Expect(err).ToNot(HaveOccurred())

			// Override the sleep-time parameter
			buildWithParam := build.DeepCopy()
			buildWithParam.Spec.ParamValues = []buildapi.ParamValue{
				{
					Name:        "sleep-time",
					SingleValue: &buildapi.SingleValue{Value: stringPtr("5")},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, buildWithParam, buildRun, serviceAccountName, paramBuildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check that the parameter uses provided value
			paramFound := false
			for _, param := range taskRun.Spec.Params {
				if param.Name == "sleep-time" {
					paramFound = true
					Expect(param.Value.StringVal).To(Equal("5")) // overridden value
					break
				}
			}
			Expect(paramFound).To(BeTrue())
		})
	})

	Context("with environment variable edge cases", func() {
		It("should handle environment variables with valueFrom", func() {
			build.Spec.Env = []corev1.EnvVar{
				{
					Name: "SECRET_VALUE",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "my-secret",
							},
							Key: "secret-key",
						},
					},
				},
			}

			buildRun.Spec.Env = []corev1.EnvVar{
				{
					Name: "CONFIG_VALUE",
					ValueFrom: &corev1.EnvVarSource{
						ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "my-config",
							},
							Key: "config-key",
						},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
			// Environment variables are merged into strategy steps
		})

		It("should handle conflicting environment variable names with different sources", func() {
			build.Spec.Env = []corev1.EnvVar{
				{
					Name:  "CONFLICT_VAR",
					Value: "build-value",
				},
			}

			buildRun.Spec.Env = []corev1.EnvVar{
				{
					Name: "CONFLICT_VAR",
					ValueFrom: &corev1.EnvVarSource{
						ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: "my-config",
							},
							Key: "config-key",
						},
					},
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
			// BuildRun env var should take precedence
		})
	})

	Context("with service account variations", func() {
		It("should handle '.generate' service account", func() {
			generateSA := ".generate"
			buildRun.Spec.ServiceAccount = &generateSA

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
			// Service account name should still be set from the parameter passed to GenerateTaskRun
			Expect(taskRun.Spec.ServiceAccountName).To(Equal(serviceAccountName))
		})

		It("should handle custom service account", func() {
			customSA := "custom-service-account"
			buildRun.Spec.ServiceAccount = &customSA

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
			Expect(taskRun.Spec.ServiceAccountName).To(Equal(serviceAccountName))
		})
	})

	Context("with source-related configurations", func() {
		It("should handle BuildRun source overrides", func() {
			buildRunWithSource := buildRun.DeepCopy()
			buildRunWithSource.Spec.Source = &buildapi.BuildRunSource{
				Type: buildapi.LocalType,
				Local: &buildapi.Local{
					Name: "local-source",
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRunWithSource, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
		})

		It("should handle different source types", func() {
			// Test with OCI source type
			buildWithOCI := build.DeepCopy()
			buildWithOCI.Spec.Source = &buildapi.Source{
				Type: buildapi.OCIArtifactType,
				OCIArtifact: &buildapi.OCIArtifact{
					Image: "registry.com/my-source:latest",
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, buildWithOCI, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
		})

		It("should handle source with credentials", func() {
			secretName := "git-credentials"
			buildWithCredentials := build.DeepCopy()
			buildWithCredentials.Spec.Source = &buildapi.Source{
				Type: buildapi.GitType,
				Git: &buildapi.Git{
					URL:         "https://github.com/private/repo.git",
					CloneSecret: &secretName,
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, buildWithCredentials, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())
		})
	})

	Context("with image processing configurations", func() {
		It("should handle output image with annotations", func() {
			buildRun.Spec.Output = &buildapi.Image{
				Image: "registry.com/test:latest",
				Annotations: map[string]string{
					"org.opencontainers.image.description": "Test image",
					"custom.annotation":                    "custom-value",
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check that image processing steps are added
			hasImageProcessingStep := false
			for _, step := range taskRun.Spec.TaskSpec.Steps {
				if step.Name == "image-processing" {
					hasImageProcessingStep = true
					break
				}
			}
			Expect(hasImageProcessingStep).To(BeTrue())
		})

		It("should handle output image with labels", func() {
			buildRun.Spec.Output = &buildapi.Image{
				Image: "registry.com/test:latest",
				Labels: map[string]string{
					"maintainer": "team@company.com",
					"version":    "1.0.0",
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check for image processing step
			hasImageProcessingStep := false
			for _, step := range taskRun.Spec.TaskSpec.Steps {
				if step.Name == "image-processing" {
					hasImageProcessingStep = true
					break
				}
			}
			Expect(hasImageProcessingStep).To(BeTrue())
		})

		It("should handle vulnerability scanning configuration", func() {
			enabled := true
			failOnFinding := true
			buildRun.Spec.Output = &buildapi.Image{
				Image: "registry.com/test:latest",
				VulnerabilityScan: &buildapi.VulnerabilityScanOptions{
					Enabled:       enabled,
					FailOnFinding: failOnFinding,
				},
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Check that vulnerability scanning is configured in image processing
			hasImageProcessingStep := false
			for _, step := range taskRun.Spec.TaskSpec.Steps {
				if step.Name == "image-processing" {
					hasImageProcessingStep = true
					break
				}
			}
			Expect(hasImageProcessingStep).To(BeTrue())
		})

		It("should handle image timestamp settings", func() {
			timestamp := buildapi.OutputImageZeroTimestamp
			buildRun.Spec.Output = &buildapi.Image{
				Image:     "registry.com/test:latest",
				Timestamp: &timestamp,
			}

			taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

			Expect(err).ToNot(HaveOccurred())
			Expect(taskRun).ToNot(BeNil())

			// Image processing should handle timestamp
			hasImageProcessingStep := false
			for _, step := range taskRun.Spec.TaskSpec.Steps {
				if step.Name == "image-processing" {
					hasImageProcessingStep = true
					break
				}
			}
			Expect(hasImageProcessingStep).To(BeTrue())
		})
	})

	Describe("Helper functions", func() {
		Context("generateTaskRunLabels", func() {
			It("should generate correct labels for Build with name", func() {
				build.Name = "test-build"
				build.Generation = 5
				buildRun.Name = "test-buildrun"
				buildRun.Generation = 3

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Labels[buildapi.LabelBuild]).To(Equal("test-build"))
				Expect(taskRun.Labels[buildapi.LabelBuildGeneration]).To(Equal("5"))
				Expect(taskRun.Labels[buildapi.LabelBuildRun]).To(Equal("test-buildrun"))
				Expect(taskRun.Labels[buildapi.LabelBuildRunGeneration]).To(Equal("3"))
			})

			It("should not include Build labels when build name is empty", func() {
				build.Name = ""
				buildRun.Name = "test-buildrun"
				buildRun.Generation = 3

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Labels).ToNot(HaveKey(buildapi.LabelBuild))
				Expect(taskRun.Labels).ToNot(HaveKey(buildapi.LabelBuildGeneration))
				Expect(taskRun.Labels[buildapi.LabelBuildRun]).To(Equal("test-buildrun"))
				Expect(taskRun.Labels[buildapi.LabelBuildRunGeneration]).To(Equal("3"))
			})
		})

		Context("generateWorkspaceBindings", func() {
			It("should create workspace binding for source", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(len(taskRun.Spec.Workspaces)).To(Equal(1))
				Expect(taskRun.Spec.Workspaces[0].Name).To(Equal("source"))
				Expect(taskRun.Spec.Workspaces[0].EmptyDir).ToNot(BeNil())
			})
		})

		Context("generateTaskRunMetadata", func() {
			It("should create correct metadata", func() {
				buildRun.Name = "test-buildrun"
				buildRun.Namespace = "test-namespace"

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.GenerateName).To(Equal("test-buildrun-"))
				Expect(taskRun.Namespace).To(Equal("test-namespace"))
				Expect(taskRun.Labels).ToNot(BeNil())
			})
		})

		Context("createBaseTaskSpec", func() {
			It("should create TaskSpec with base components", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun.Spec.TaskSpec.Params).ToNot(BeEmpty())
				Expect(taskRun.Spec.TaskSpec.Workspaces).ToNot(BeEmpty())
				Expect(taskRun.Spec.TaskSpec.Results).ToNot(BeEmpty())
			})
		})
	})

	Describe("Integration scenarios", func() {
		Context("with complex configuration", func() {
			It("should handle multiple configurations together", func() {
				// Set up complex configuration
				contextDir := "docker"
				schedulerName := "custom-scheduler"
				insecure := true
				duration := metav1.Duration{Duration: 15 * time.Minute}

				build.Spec.Source = &buildapi.Source{
					ContextDir: &contextDir,
				}
				build.Spec.NodeSelector = map[string]string{"build-node": "true"}
				build.Spec.Tolerations = []corev1.Toleration{
					{Key: "build-taint", Operator: corev1.TolerationOpExists},
				}
				build.Spec.SchedulerName = &schedulerName
				build.Spec.Timeout = &duration
				build.Spec.Output.Insecure = &insecure
				build.Spec.Env = []corev1.EnvVar{
					{Name: "BUILD_VAR", Value: "build-val"},
				}

				buildRun.Spec.NodeSelector = map[string]string{"buildrun-node": "true"}
				buildRun.Spec.Env = []corev1.EnvVar{
					{Name: "BUILDRUN_VAR", Value: "buildrun-val"},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, buildStrategy)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				// Verify all configurations are applied
				Expect(taskRun.Spec.Timeout.Duration).To(Equal(15 * time.Minute))
				Expect(taskRun.Spec.PodTemplate.NodeSelector).To(HaveKeyWithValue("buildrun-node", "true"))
				Expect(taskRun.Spec.PodTemplate.SchedulerName).To(Equal(schedulerName))

				// Check source context parameter
				var sourceContextParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-source-context" {
						sourceContextParam = &param
						break
					}
				}
				Expect(sourceContextParam).ToNot(BeNil())
				Expect(sourceContextParam.Value.StringVal).To(Equal("/workspace/source/docker"))

				// Check insecure parameter
				var insecureParam *pipelineapi.Param
				for _, param := range taskRun.Spec.Params {
					if param.Name == "shp-output-insecure" {
						insecureParam = &param
						break
					}
				}
				Expect(insecureParam).ToNot(BeNil())
				Expect(insecureParam.Value.StringVal).To(Equal("true"))
			})
		})

		Context("with stepResources overrides", func() {
			var strategyWithResources *buildapi.BuildStrategy

			BeforeEach(func() {
				// Create a strategy with a step that has default resources
				strategyWithResources = &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "strategy-with-resources",
						Namespace: "default",
					},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "build",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"hello"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("100m"),
										corev1.ResourceMemory: resource.MustParse("128Mi"),
									},
									Limits: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("200m"),
										corev1.ResourceMemory: resource.MustParse("256Mi"),
									},
								},
							},
						},
					},
				}
			})

			It("should use strategy default resources when no overrides specified", func() {
				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithResources)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				// Find the build step
				var buildStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					if taskRun.Spec.TaskSpec.Steps[i].Name == "build" {
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
						break
					}
				}

				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("100m"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("128Mi"))
				Expect(buildStep.ComputeResources.Limits.Cpu().String()).To(Equal("200m"))
				Expect(buildStep.ComputeResources.Limits.Memory().String()).To(Equal("256Mi"))
			})

			It("should override stepResources from Build", func() {
				// Add step resource overrides to Build
				build.Spec.Strategy.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("1"),
								corev1.ResourceMemory: resource.MustParse("1Gi"),
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithResources)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				// Find the build step
				var buildStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					if taskRun.Spec.TaskSpec.Steps[i].Name == "build" {
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
						break
					}
				}

				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("500m"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("512Mi"))
				Expect(buildStep.ComputeResources.Limits.Cpu().String()).To(Equal("1"))
				Expect(buildStep.ComputeResources.Limits.Memory().String()).To(Equal("1Gi"))
			})

			It("should handle partial overrides (only some steps overridden)", func() {
				// Create strategy with multiple steps
				strategyMultiStep := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "strategy-multi-step",
						Namespace: "default",
					},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "prepare",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"prepare"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("50m"),
										corev1.ResourceMemory: resource.MustParse("64Mi"),
									},
								},
							},
							{
								Name:    "build",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"build"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("100m"),
										corev1.ResourceMemory: resource.MustParse("128Mi"),
									},
								},
							},
							{
								Name:    "push",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"push"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("75m"),
										corev1.ResourceMemory: resource.MustParse("96Mi"),
									},
								},
							},
						},
					},
				}

				// Only override the "build" step
				build.Spec.Strategy.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyMultiStep)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				// Find all steps and verify resources
				var prepareStep, buildStep, pushStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					switch taskRun.Spec.TaskSpec.Steps[i].Name {
					case "prepare":
						prepareStep = &taskRun.Spec.TaskSpec.Steps[i]
					case "build":
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
					case "push":
						pushStep = &taskRun.Spec.TaskSpec.Steps[i]
					}
				}

				// Prepare step should retain strategy defaults
				Expect(prepareStep).ToNot(BeNil())
				Expect(prepareStep.ComputeResources.Requests.Cpu().String()).To(Equal("50m"))
				Expect(prepareStep.ComputeResources.Requests.Memory().String()).To(Equal("64Mi"))

				// Build step should have overridden values
				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("500m"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("512Mi"))

				// Push step should retain strategy defaults
				Expect(pushStep).ToNot(BeNil())
				Expect(pushStep.ComputeResources.Requests.Cpu().String()).To(Equal("75m"))
				Expect(pushStep.ComputeResources.Requests.Memory().String()).To(Equal("96Mi"))
			})

			It("should override multiple steps simultaneously", func() {
				// Create strategy with multiple steps
				strategyMultiStep := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "strategy-multi-step",
						Namespace: "default",
					},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "build",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"build"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("100m"),
										corev1.ResourceMemory: resource.MustParse("128Mi"),
									},
								},
							},
							{
								Name:    "push",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"push"},
								Resources: corev1.ResourceRequirements{
									Requests: corev1.ResourceList{
										corev1.ResourceCPU:    resource.MustParse("50m"),
										corev1.ResourceMemory: resource.MustParse("64Mi"),
									},
								},
							},
						},
					},
				}

				// Override both steps simultaneously
				build.Spec.Strategy.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
						},
					},
					{
						Name: "push",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("250m"),
								corev1.ResourceMemory: resource.MustParse("256Mi"),
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyMultiStep)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				var buildStep, pushStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					switch taskRun.Spec.TaskSpec.Steps[i].Name {
					case "build":
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
					case "push":
						pushStep = &taskRun.Spec.TaskSpec.Steps[i]
					}
				}

				// Both steps should have overridden values
				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("500m"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("512Mi"))

				Expect(pushStep).ToNot(BeNil())
				Expect(pushStep.ComputeResources.Requests.Cpu().String()).To(Equal("250m"))
				Expect(pushStep.ComputeResources.Requests.Memory().String()).To(Equal("256Mi"))
			})

			It("should apply stepResources to a step with no default resources", func() {
				// Create strategy with a step that has NO default resources
				strategyNoDefaults := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "strategy-no-defaults",
						Namespace: "default",
					},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "build",
								Image:   "busybox",
								Command: []string{"echo"},
								Args:    []string{"build"},
							},
						},
					},
				}

				// Override resources for a step that has no defaults
				build.Spec.Strategy.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("1"),
								corev1.ResourceMemory: resource.MustParse("1Gi"),
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyNoDefaults)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				var buildStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					if taskRun.Spec.TaskSpec.Steps[i].Name == "build" {
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
						break
					}
				}

				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("500m"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("512Mi"))
				Expect(buildStep.ComputeResources.Limits.Cpu().String()).To(Equal("1"))
				Expect(buildStep.ComputeResources.Limits.Memory().String()).To(Equal("1Gi"))
			})

			It("should override BuildRun.Spec.StepResources over Build.Spec.Strategy.StepResources (name reference path)", func() {
				// Build has stepResources (simulates a shared Build the user doesn't control)
				build.Spec.Strategy.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("1"),
								corev1.ResourceMemory: resource.MustParse("1Gi"),
							},
						},
					},
				}

				// BuildRun references Build by name and overrides via top-level field
				buildRun.Spec.StepResources = []buildapi.StepResourceOverride{
					{
						Name: "build",
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("2"),
								corev1.ResourceMemory: resource.MustParse("2Gi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("4"),
								corev1.ResourceMemory: resource.MustParse("4Gi"),
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategyWithResources)

				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())

				var buildStep *pipelineapi.Step
				for i := range taskRun.Spec.TaskSpec.Steps {
					if taskRun.Spec.TaskSpec.Steps[i].Name == "build" {
						buildStep = &taskRun.Spec.TaskSpec.Steps[i]
						break
					}
				}

				Expect(buildStep).ToNot(BeNil())
				Expect(buildStep.ComputeResources.Requests.Cpu().String()).To(Equal("2"))
				Expect(buildStep.ComputeResources.Requests.Memory().String()).To(Equal("2Gi"))
				Expect(buildStep.ComputeResources.Limits.Cpu().String()).To(Equal("4"))
				Expect(buildStep.ComputeResources.Limits.Memory().String()).To(Equal("4Gi"))
			})
		})

		Context("with forbidden env vars in BuildStrategy steps", func() {
			It("should reject a strategy step with LD_PRELOAD", func() {
				strategy := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{Name: "forbidden-env-strategy"},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "malicious-step",
								Image:   "alpine:latest",
								Command: []string{"echo"},
								Env: []corev1.EnvVar{
									{Name: "LD_PRELOAD", Value: "/tmp/malicious.so"},
								},
							},
						},
					},
				}

				_, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategy)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("forbidden environment variable"))
				Expect(err.Error()).To(ContainSubstring("LD_PRELOAD"))
			})

			It("should reject a strategy step with BASH_ENV", func() {
				strategy := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{Name: "forbidden-env-strategy"},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "malicious-step",
								Image:   "alpine:latest",
								Command: []string{"echo"},
								Env: []corev1.EnvVar{
									{Name: "BASH_ENV", Value: "/tmp/evil.sh"},
								},
							},
						},
					},
				}

				_, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategy)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("forbidden environment variable"))
				Expect(err.Error()).To(ContainSubstring("BASH_ENV"))
			})

			It("should allow a strategy step with safe env vars", func() {
				strategy := &buildapi.BuildStrategy{
					ObjectMeta: metav1.ObjectMeta{Name: "safe-env-strategy"},
					Spec: buildapi.BuildStrategySpec{
						Steps: []buildapi.Step{
							{
								Name:    "safe-step",
								Image:   "alpine:latest",
								Command: []string{"echo"},
								Env: []corev1.EnvVar{
									{Name: "DOCKER_CONFIG", Value: "/tekton/home/.docker"},
									{Name: "MY_VAR", Value: "safe-value"},
								},
							},
						},
					},
				}

				taskRun, err := resources.GenerateTaskRun(cfg, build, buildRun, serviceAccountName, strategy)
				Expect(err).ToNot(HaveOccurred())
				Expect(taskRun).ToNot(BeNil())
			})
		})
	})
})

// Helper function to create string pointers
func stringPtr(s string) *string {
	return &s
}
