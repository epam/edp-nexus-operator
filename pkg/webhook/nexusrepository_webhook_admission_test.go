package webhook

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-nexus-operator/api/common"
	nexusApi "github.com/epam/edp-nexus-operator/api/v1alpha1"
)

var _ = Describe("NexusRepository admission", func() {
	newRepository := func(name string, spec nexusApi.NexusRepositorySpec) *nexusApi.NexusRepository {
		spec.NexusRef = common.NexusRef{Name: "nexus"}

		return &nexusApi.NexusRepository{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
			Spec:       spec,
		}
	}

	goProxy := func() nexusApi.NexusRepositorySpec {
		return nexusApi.NexusRepositorySpec{Go: &nexusApi.GoSpec{
			Proxy: &nexusApi.GoProxyRepository{ProxySpec: nexusApi.ProxySpec{
				Name:  "go-proxy",
				Proxy: nexusApi.Proxy{RemoteURL: "https://proxy.example.com"},
			}},
		}}
	}

	It("validates a create", func() {
		err := k8sClient.Create(ctx, newRepository("no-format", nexusApi.NexusRepositorySpec{}))
		Expect(err).To(MatchError(ContainSubstring("repository format is not specified")))

		valid := newRepository("valid-create", goProxy())
		Expect(k8sClient.Create(ctx, valid)).To(Succeed())
		Expect(k8sClient.Delete(ctx, valid)).To(Succeed())
	})

	It("validates an update", func() {
		repository := newRepository("valid-update", goProxy())
		Expect(k8sClient.Create(ctx, repository)).To(Succeed())

		DeferCleanup(func() {
			Expect(ctrlclient.IgnoreNotFound(k8sClient.Delete(ctx, repository))).To(Succeed())
		})

		changedType := repository.DeepCopy()
		changedType.Spec.Go = &nexusApi.GoSpec{
			Group: &nexusApi.GoGroupRepository{GroupSpec: nexusApi.GroupSpec{
				Name:  "go-group",
				Group: nexusApi.Group{MemberNames: []string{"go-proxy"}},
			}},
		}
		Expect(k8sClient.Update(ctx, changedType)).
			To(MatchError(ContainSubstring("repository type proxy cannot be changed to another")))

		repository.Spec.Go.Proxy.Online = true
		Expect(k8sClient.Update(ctx, repository)).To(Succeed())
	})
})
