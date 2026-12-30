package webhook

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	nexusApi "github.com/epam/edp-nexus-operator/api/v1alpha1"
	"github.com/epam/edp-nexus-operator/pkg/client/nexus"
)

// nolint:lll // configuration
// +kubebuilder:webhook:path=/validate-edp-epam-com-v1alpha1-nexusrepository,mutating=false,failurePolicy=fail,sideEffects=None,groups=edp.epam.com,resources=nexusrepositories,verbs=create;update,versions=v1alpha1,name=vnexusrepository.kb.io,admissionReviewVersions=v1

// NexusRepositoryValidationWebhook is a webhook for validating NexusRepository CRD.
type NexusRepositoryValidationWebhook struct {
}

// NewNexusRepositoryValidationWebhook creates a new webhook for validating NexusRepository CR.
func NewNexusRepositoryValidationWebhook() *NexusRepositoryValidationWebhook {
	return &NexusRepositoryValidationWebhook{}
}

// SetupWebhookWithManager sets up the webhook with the manager for NexusRepository CR.
func (r *NexusRepositoryValidationWebhook) SetupWebhookWithManager(mgr ctrl.Manager) error {
	err := ctrl.NewWebhookManagedBy(mgr, &nexusApi.NexusRepository{}).
		WithValidator(r).
		Complete()
	if err != nil {
		return fmt.Errorf("failed to build NexusRepository validation webhook: %w", err)
	}

	return nil
}

var _ admission.Validator[*nexusApi.NexusRepository] = &NexusRepositoryValidationWebhook{}

// ValidateCreate is a webhook for validating the creation of the NexusRepository CR.
func (*NexusRepositoryValidationWebhook) ValidateCreate(
	ctx context.Context,
	obj *nexusApi.NexusRepository,
) (warnings admission.Warnings, err error) {
	req, err := admission.RequestFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("expected admission.Request in ctx: %w", err)
	}

	log := ctrl.LoggerFrom(ctx).WithName("nexus_repository_validation_webhook").
		WithValues("name", req.Name, "namespace", req.Namespace)

	log.Info("Validate create")

	if err = validateCreate(&obj.Spec); err != nil {
		return nil, fmt.Errorf("object NexusRepository %s is invalid: %w", obj.Name, err)
	}

	return deprecatedPasswordWarning(&obj.Spec), nil
}

// ValidateUpdate is a webhook for validating the updating of the NexusRepository CR.
func (*NexusRepositoryValidationWebhook) ValidateUpdate(
	ctx context.Context,
	oldObj, newObj *nexusApi.NexusRepository,
) (warnings admission.Warnings, err error) {
	ctrl.LoggerFrom(ctx).Info("Validate update")

	if err = validateUpdate(&oldObj.Spec, &newObj.Spec); err != nil {
		return nil, fmt.Errorf("object NexusRepository %s is invalid: %w", newObj.Name, err)
	}

	return deprecatedPasswordWarning(&newObj.Spec), nil
}

// ValidateDelete is a webhook for validating the deleting of the NexusRepository CR.
// It is skipped for now. Add kubebuilder:webhook:verbs=delete to enable it.
func (*NexusRepositoryValidationWebhook) ValidateDelete(
	_ context.Context,
	_ *nexusApi.NexusRepository,
) (warnings admission.Warnings, err error) {
	return nil, nil
}

// deprecatedPasswordWarning returns an admission warning when a proxy sets httpClient.authentication.password.
//
// Deprecated: removed together with HTTPClientAuthentication.Password.
func deprecatedPasswordWarning(spec *nexusApi.NexusRepositorySpec) admission.Warnings {
	repoData, err := nexus.GetRepoData(spec)
	if err != nil {
		return nil
	}

	if auth := repoData.Authentication(); auth == nil || auth.Password == "" {
		return nil
	}

	return admission.Warnings{"httpClient.authentication.password is deprecated; use passwordRef"}
}
