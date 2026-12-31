package cmd

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	rbacV1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// The context, cluster and user names differ, as in a kubeadm kubeconfig, and
// --context-name is not the current context.
func TestCreateUsesClusterOfContextName(t *testing.T) {
	var currentRequests int
	current := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		currentRequests++
		http.NotFound(w, r)
	}))
	defer current.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// "Y2VydA==" is "cert"
		_, _ = io.WriteString(w, `{"metadata":{"name":"alice"},"status":{"certificate":"Y2VydA=="}}`)
	}))
	defer target.Close()

	config := clientcmdapi.NewConfig()
	config.Clusters["current"] = &clientcmdapi.Cluster{Server: current.URL}
	config.Clusters["kubernetes"] = &clientcmdapi.Cluster{Server: target.URL}
	config.AuthInfos["admin"] = &clientcmdapi.AuthInfo{Token: "token"}
	config.Contexts["current"] = &clientcmdapi.Context{Cluster: "current", AuthInfo: "admin"}
	config.Contexts["admin@kubernetes"] = &clientcmdapi.Context{Cluster: "kubernetes", AuthInfo: "admin"}
	config.CurrentContext = "current"

	dir := t.TempDir()
	t.Chdir(dir)
	file := dir + "/config"
	if err := clientcmd.WriteToFile(*config, file); err != nil {
		t.Fatal(err)
	}
	oldCfgFile := cfgFile
	cfgFile = file
	defer func() { cfgFile = oldCfgFile }()

	ce := &CreateCommand{}
	ce.Init()
	for name, value := range map[string]string{
		"user":         "alice",
		"namespace":    "default",
		"cluster-role": "view",
		"context-name": "admin@kubernetes",
	} {
		if err := ce.command.Flags().Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := ce.runCreate(ce.command, nil); err != nil {
		t.Fatalf("runCreate() error = %v", err)
	}

	if currentRequests != 0 {
		t.Errorf("current context's cluster got %d requests, want 0", currentRequests)
	}
	created, err := clientcmd.LoadFromFile("alice-kubeconfig.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cluster := created.Clusters[created.Contexts["alice"].Cluster]
	if cluster.Server != target.URL {
		t.Errorf("server = %q, want %q", cluster.Server, target.URL)
	}
}

func TestCreateRoleBinding(t *testing.T) {
	// Create a fake clientset
	clientset := fake.NewClientset()

	// Create a CreateOptions instance
	co := &CreateOptions{
		clientSet: clientset,
		userName:  "test-user",
		role:      "test-role",
		namespace: "test-namespace",
	}

	// Call the function
	err := co.createRoleBinding()
	if err != nil {
		t.Fatalf("createRoleBinding() error = %v", err)
	}

	// Get the role binding
	rb, err := clientset.RbacV1().RoleBindings(co.namespace).Get(context.TODO(), co.userName+"-"+co.role, metav1.GetOptions{})
	if err != nil {
		t.Fatalf("Failed to get role binding: %v", err)
	}

	// Check the role binding
	if rb.Name != co.userName+"-"+co.role {
		t.Errorf("Unexpected role binding name: got %v, want %v", rb.Name, co.userName+"-"+co.role)
	}
	if rb.Namespace != co.namespace {
		t.Errorf("Unexpected namespace: got %v, want %v", rb.Namespace, co.namespace)
	}
	if rb.RoleRef.Name != co.role {
		t.Errorf("Unexpected role ref: got %v, want %v", rb.RoleRef.Name, co.role)
	}
	if len(rb.Subjects) != 1 || rb.Subjects[0].Name != co.userName {
		t.Errorf("Unexpected subjects: got %v, want %v", rb.Subjects, []rbacV1.Subject{{Name: co.userName}})
	}
}
