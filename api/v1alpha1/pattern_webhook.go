/*
Copyright 2022.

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

package v1alpha1

import (
	"context"
	"fmt"
	"os"
	"strings"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

var patternlog = logf.Log.WithName("pattern-resource")

const (
	defaultOperatorNamespace = "openshift-operators"
	operatorSAName           = "patterns-operator-controller-manager"
)

// trustedGroups are Kubernetes groups whose members may create/update Pattern CRs.
var trustedGroups = []string{
	"system:masters",
	"cluster-admins",
}

// trustedUsers are individual usernames that may create/update Pattern CRs.
var trustedUsers = []string{
	"kube:admin",
	"kubeadmin",
	"system:admin",
}

// +kubebuilder:object:generate=false
// +k8s:deepcopy-gen=false
// +k8s:openapi-gen=false
// PatternValidator validates Pattern resources to enforce singleton semantics
// and restricts CR creation/update to trusted requesters (CVE-2026-133354).
type PatternValidator struct {
	Client            client.Client
	OperatorNamespace string
}

//nolint:lll
// +kubebuilder:webhook:verbs=create;update;delete,path=/validate-gitops-hybrid-cloud-patterns-io-v1alpha1-pattern,mutating=false,failurePolicy=fail,groups=gitops.hybrid-cloud-patterns.io,resources=patterns,versions=v1alpha1,name=vpattern.gitops.hybrid-cloud-patterns.io,admissionReviewVersions=v1,sideEffects=none

var _ admission.Validator[*Pattern] = &PatternValidator{}

// SetupWebhookWithManager will setup the manager to manage the webhooks
func (r *PatternValidator) SetupWebhookWithManager(mgr ctrl.Manager) error {
	r.Client = mgr.GetClient()
	return ctrl.NewWebhookManagedBy(mgr, &Pattern{}).
		WithValidator(r).
		Complete()
}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *PatternValidator) ValidateCreate(ctx context.Context, p *Pattern) (admission.Warnings, error) {
	patternlog.Info("validate create", "name", p.Name)

	if err := r.checkTrustedRequester(ctx); err != nil {
		return nil, err
	}

	if err := validateVariantAlias(p); err != nil {
		patternlog.Error(err, "validate create failed", "name", p.Name)
		return nil, err
	}

	var patterns PatternList
	if err := r.Client.List(ctx, &patterns); err != nil {
		return nil, fmt.Errorf("failed to list Pattern resources: %v", err)
	}
	if len(patterns.Items) > 0 {
		return nil, fmt.Errorf("only one Pattern resource is allowed")
	}

	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *PatternValidator) ValidateUpdate(ctx context.Context, _, p *Pattern) (admission.Warnings, error) {
	patternlog.Info("validate update", "name", p.Name)

	if err := r.checkTrustedRequester(ctx); err != nil {
		return nil, err
	}

	if err := validateVariantAlias(p); err != nil {
		patternlog.Error(err, "validate update failed", "name", p.Name)
		return nil, err
	}

	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *PatternValidator) ValidateDelete(_ context.Context, p *Pattern) (admission.Warnings, error) {
	patternlog.Info("validate delete", "name", p.Name)

	if !strings.EqualFold(p.Annotations[PruneAnnotation], "true") {
		return nil, fmt.Errorf("deletion denied: set the annotation %s=\"true\" on the pattern \"%s\" CR in the \"%s\" namespace before deleting",
			PruneAnnotation, p.Name, p.Namespace)
	}

	return nil, nil
}

func validateVariantAlias(p *Pattern) error {
	if p.Spec.ClusterGroupName == "" && p.Spec.Variant == "" {
		return fmt.Errorf("one of spec.variant or spec.clusterGroupName must be set")
	}
	return nil
}

// checkTrustedRequester denies the request unless the caller is the operator
// itself, a cluster administrator, or a member of a trusted group.
// Mitigates CVE-2026-133354 (RHSB-2026-022).
func (r *PatternValidator) checkTrustedRequester(ctx context.Context) error {
	req, err := admission.RequestFromContext(ctx)
	if err != nil {
		patternlog.Info("no admission request in context, skipping trust check")
		return nil
	}

	user := req.UserInfo

	operatorSAUser := fmt.Sprintf("system:serviceaccount:%s:%s", r.operatorNamespace(), operatorSAName)
	if user.Username == operatorSAUser {
		return nil
	}

	for _, u := range trustedUsers {
		if user.Username == u {
			return nil
		}
	}

	for _, g := range user.Groups {
		for _, trusted := range trustedGroups {
			if g == trusted {
				return nil
			}
		}
	}

	patternlog.Info("denied untrusted requester", "user", user.Username, "groups", user.Groups)
	return fmt.Errorf("Pattern resources can only be managed by cluster administrators (user %q is not authorized)", user.Username)
}

func (r *PatternValidator) operatorNamespace() string {
	if r.OperatorNamespace != "" {
		return r.OperatorNamespace
	}
	if ns := os.Getenv("OPERATOR_NAMESPACE"); ns != "" {
		return ns
	}
	data, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/namespace")
	if err == nil && len(data) > 0 {
		return strings.TrimSpace(string(data))
	}
	return defaultOperatorNamespace
}
