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
	"testing"

	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

func TestValidateCreate_AllowsFirstPattern(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}

	warnings, err := validator.ValidateCreate(context.Background(), p)
	if err != nil {
		t.Errorf("expected no error for first pattern, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateCreate_DeniesSecondPattern(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	existing := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "existing-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(existing).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "second-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo2",
				TargetRevision: "main",
			},
		},
	}

	_, err := validator.ValidateCreate(context.Background(), p)
	if err == nil {
		t.Error("expected error when creating second pattern, got nil")
	}
}

func TestValidateCreate_AllowsVariantOnly(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			Variant: "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}

	warnings, err := validator.ValidateCreate(context.Background(), p)
	if err != nil {
		t.Errorf("expected no error when only variant is set, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateCreate_AllowsBothSet(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			Variant:          "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}

	warnings, err := validator.ValidateCreate(context.Background(), p)
	if err != nil {
		t.Errorf("expected no error when both variant and clusterGroupName are set, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateCreate_RejectsBothEmpty(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}

	_, err := validator.ValidateCreate(context.Background(), p)
	if err == nil {
		t.Error("expected error when neither variant nor clusterGroupName is set, got nil")
	}
}

func TestValidateUpdate_AllowsBothSet(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			Variant:          "factory",
		},
	}

	warnings, err := validator.ValidateUpdate(context.Background(), p, p)
	if err != nil {
		t.Errorf("expected no error when both variant and clusterGroupName are set on update, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateUpdate_Allows(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			Variant: "hub",
		},
	}

	warnings, err := validator.ValidateUpdate(context.Background(), p, p)
	if err != nil {
		t.Errorf("expected no error on update, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateDelete_AllowsWithPruneAnnotation(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
			Annotations: map[string]string{
				PruneAnnotation: "true",
			},
		},
	}

	warnings, err := validator.ValidateDelete(context.Background(), p)
	if err != nil {
		t.Errorf("expected no error on delete, got: %v", err)
	}
	if warnings != nil {
		t.Errorf("expected no warnings, got: %v", warnings)
	}
}

func TestValidateDelete_DeniesWithoutPruneAnnotation(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	fakeClient := fake.NewClientBuilder().WithScheme(scheme).Build()
	validator := &PatternValidator{Client: fakeClient}

	p := &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
	}

	_, err := validator.ValidateDelete(context.Background(), p)
	if err == nil {
		t.Error("expected error on delete without prune annotation, got nil")
	}
}

func ctxWithUser(username string, groups []string) context.Context {
	return admission.NewContextWithRequest(context.Background(), admission.Request{
		AdmissionRequest: admissionv1.AdmissionRequest{
			UserInfo: authenticationv1.UserInfo{
				Username: username,
				Groups:   groups,
			},
		},
	})
}

func newTestPattern() *Pattern {
	return &Pattern{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pattern",
			Namespace: "default",
		},
		Spec: PatternSpec{
			ClusterGroupName: "hub",
			GitConfig: GitConfig{
				TargetRepo:     "https://github.com/example/repo",
				TargetRevision: "main",
			},
		},
	}
}

func TestCheckTrustedRequester_AllowsOperatorSA(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	validator := &PatternValidator{
		Client:            fake.NewClientBuilder().WithScheme(scheme).Build(),
		OperatorNamespace: "openshift-operators",
	}

	ctx := ctxWithUser("system:serviceaccount:openshift-operators:patterns-operator-controller-manager", []string{"system:serviceaccounts"})
	_, err := validator.ValidateCreate(ctx, newTestPattern())
	if err != nil {
		t.Errorf("expected operator SA to be allowed, got: %v", err)
	}
}

func TestCheckTrustedRequester_AllowsClusterAdmin(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	validator := &PatternValidator{
		Client:            fake.NewClientBuilder().WithScheme(scheme).Build(),
		OperatorNamespace: "openshift-operators",
	}

	tests := []struct {
		name   string
		user   string
		groups []string
	}{
		{"system:masters group", "some-admin", []string{"system:masters", "system:authenticated"}},
		{"cluster-admins group", "another-admin", []string{"cluster-admins", "system:authenticated"}},
		{"kube:admin user", "kube:admin", []string{"system:authenticated"}},
		{"kubeadmin user", "kubeadmin", []string{"system:authenticated"}},
		{"system:admin user", "system:admin", []string{"system:authenticated"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := ctxWithUser(tt.user, tt.groups)
			_, err := validator.ValidateCreate(ctx, newTestPattern())
			if err != nil {
				t.Errorf("expected %s to be allowed, got: %v", tt.name, err)
			}
		})
	}
}

func TestCheckTrustedRequester_DeniesUntrustedUser(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	validator := &PatternValidator{
		Client:            fake.NewClientBuilder().WithScheme(scheme).Build(),
		OperatorNamespace: "openshift-operators",
	}

	ctx := ctxWithUser("developer-user", []string{"system:authenticated", "system:authenticated:oauth"})
	_, err := validator.ValidateCreate(ctx, newTestPattern())
	if err == nil {
		t.Error("expected untrusted user to be denied, got nil")
	}
}

func TestCheckTrustedRequester_DeniesOnUpdate(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	validator := &PatternValidator{
		Client:            fake.NewClientBuilder().WithScheme(scheme).Build(),
		OperatorNamespace: "openshift-operators",
	}

	p := newTestPattern()
	ctx := ctxWithUser("developer-user", []string{"system:authenticated"})
	_, err := validator.ValidateUpdate(ctx, p, p)
	if err == nil {
		t.Error("expected untrusted user to be denied on update, got nil")
	}
}

func TestCheckTrustedRequester_SkipsWithoutAdmissionContext(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	validator := &PatternValidator{
		Client:            fake.NewClientBuilder().WithScheme(scheme).Build(),
		OperatorNamespace: "openshift-operators",
	}

	_, err := validator.ValidateCreate(context.Background(), newTestPattern())
	if err != nil {
		t.Errorf("expected no error when no admission context, got: %v", err)
	}
}
