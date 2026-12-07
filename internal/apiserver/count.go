package apiserver

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	kaf "github.com/HariKube/kubernetes-aggregator-framework/pkg/framework"
	apiextv1 "github.com/harikube/api-extension/api/v1"
	clientv3 "go.etcd.io/etcd/client/v3"
	authorizationv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	authorizationclientv1 "k8s.io/client-go/kubernetes/typed/authorization/v1"
	"k8s.io/client-go/restmapper"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

var (
	countLogger              = logf.Log.WithName("api-extension.count")
	countSubjectAccessReview = subjectAccessReview
	countGetResource         = getResurce
	countGet                 = func(ctx context.Context, client *clientv3.Client, key string, opts ...clientv3.OpOption) (*clientv3.GetResponse, error) {
		return client.Get(ctx, key, opts...)
	}
)

// nolint:gocyclo
func getCountHandler(authClient *authorizationclientv1.AuthorizationV1Client, harikubeClient *clientv3.Client, coreResources []string, mapper *restmapper.DeferredDiscoveryRESTMapper) *kaf.APIKind {
	coreResourcesMap := map[string]bool{}
	for i := range coreResources {
		coreResourcesMap[coreResources[i]] = true
	}

	return &kaf.APIKind{
		ApiResource: metav1.APIResource{
			Name:         "counts",
			SingularName: "count",
			Namespaced:   true,
			Kind:         "Count",
			Verbs:        []string{"list"},
		},
		CustomResource: &kaf.CustomResource{
			ListHandler: func(namespace, name string, w http.ResponseWriter, r *http.Request) {
				start := time.Now()
				statusCode := http.StatusOK
				defer func() {
					observeRequest("count", "list", statusCode, start)
				}()

				query := r.URL.Query()

				fieldSelectors := strings.Split(query.Get("fieldSelector"), ",")

				apiVersion := ""
				kind := ""
				fieldSelector := ""
				for i := range fieldSelectors {
					fs := strings.TrimSpace(fieldSelectors[i])

					if strings.HasPrefix(fs, "apiVersion") {
						if _, value, ok := strings.Cut(fs, "="); ok {
							apiVersion = value
						}
					} else if strings.HasPrefix(fs, "kind") {
						if _, value, ok := strings.Cut(fs, "="); ok {
							kind = value
						}
					} else {
						if fieldSelector != "" {
							fieldSelector += ","
						}
						fieldSelector += fs
					}
				}
				if apiVersion == "" {
					statusCode = http.StatusBadRequest
					http.Error(w, "missing apiVersion", http.StatusBadRequest)

					return
				} else if kind == "" {
					statusCode = http.StatusBadRequest
					http.Error(w, "missing kind", http.StatusBadRequest)

					return
				}

				gvk := schema.GroupVersionKind{Kind: kind}
				if parts := strings.Split(apiVersion, "/"); len(parts) == 1 {
					p := parts[0]
					// If the single-part apiVersion looks like a core version (e.g. v1, v1beta1)
					// treat it as Version with empty Group; otherwise treat it as a
					// group-only identifier (e.g. cert-manager.io) and leave Version empty
					// so the RESTMapper can pick the preferred version for the group.
					if strings.HasPrefix(p, "v") && len(p) > 1 && p[1] >= '0' && p[1] <= '9' {
						gvk.Version = p
					} else {
						gvk.Group = p
					}
				} else {
					gvk.Group = parts[0]
					gvk.Version = parts[1]
				}

				// resolve the RESTMapping first so we use the mapping-derived group/version/resource
				resource, err := countGetResource(gvk, mapper)
				if err != nil {
					statusCode = http.StatusInternalServerError
					http.Error(w, err.Error(), http.StatusInternalServerError)

					return
				} else if resource == nil {
					statusCode = http.StatusNotFound
					http.Error(w, "resource not found", http.StatusNotFound)

					return
				}

				ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
				defer cancel()

				if result, err := countSubjectAccessReview(ctx, authClient,
					&authorizationv1.ResourceAttributes{
						Namespace: namespace,
						Verb:      "list",
						Group:     resource.Resource.Group,
						Version:   resource.Resource.Version,
						Resource:  resource.Resource.Resource,
					}, r.Header); err != nil {
					statusCode = http.StatusNotFound
					http.Error(w, "resource not found", http.StatusNotFound)

					return
				} else if !result.Status.Allowed {
					statusCode = http.StatusForbidden
					http.Error(w, "resource forbidden", http.StatusForbidden)

					return
				}

				// construct the etcd key using the mapping-aligned identity (use mapping's group/version)
				alignedGVK := schema.GroupVersionKind{Group: resource.Resource.Group, Version: resource.Resource.Version, Kind: gvk.Kind}
				if resource.Scope.Name() == meta.RESTScopeNameRoot {
					namespace = ""
				}

				prefix, err := etcdKeyForGroupVersionKind(alignedGVK, namespace, resource, coreResourcesMap)
				if err != nil {
					statusCode = http.StatusInternalServerError
					http.Error(w, err.Error(), http.StatusInternalServerError)

					return
				}

				ls := query.Get("labelSelector")
				hasLabelSelector := ls != ""
				hasFieldSelector := fieldSelector != ""

				logger := countLogger.WithValues(
					"gvk", gvk.String(),
					"namespace", namespace,
					"rawLabelSelector", ls,
					"parsedFieldSelector", fieldSelector,
					"resolvedResource", resource.Resource.Resource,
					"resolvedGroup", resource.Resource.Group,
					"resolvedVersion", resource.Resource.Version,
					"resourceScope", resource.Scope.Name(),
					"prefix", prefix,
					"hasLabelSelector", hasLabelSelector,
					"hasFieldSelector", hasFieldSelector,
				)
				logger.Info("Counting")

				opts := []clientv3.OpOption{
					clientv3.WithCountOnly(),
					clientv3.WithPrefix(),
				}
				if hasLabelSelector {
					opts = append(opts, clientv3.WithLabelSelector(ls))
				}
				if hasFieldSelector {
					opts = append(opts, clientv3.WithFieldSelector(fieldSelector))
				}

				backendStart := time.Now()
				countResp, err := countGet(ctx, harikubeClient, prefix, opts...)
				observeBackend("harikube", "count", err, backendStart)
				if err != nil {
					statusCode = http.StatusInternalServerError
					countLogger.Error(err, "countGet failed", "prefix", prefix, "rawLabelSelector", ls, "parsedFieldSelector", fieldSelector, "hasLabelSelector", hasLabelSelector, "hasFieldSelector", hasFieldSelector)
					http.Error(w, err.Error(), http.StatusInternalServerError)

					return
				} else if countResp == nil {
					statusCode = http.StatusNotFound
					countLogger.Info("countGet returned nil response", "prefix", prefix, "rawLabelSelector", ls, "parsedFieldSelector", fieldSelector, "hasLabelSelector", hasLabelSelector, "hasFieldSelector", hasFieldSelector)
					http.Error(w, "prefix not found", http.StatusNotFound)

					return
				}

				logger.Info("countGet returned", "count", countResp.Count, "revision", countResp.Header.Revision)

				resp := apiextv1.CountResponse{
					TypeMeta: metav1.TypeMeta{
						APIVersion: apiextv1.SchemeBuilder.GroupVersion.String(),
						Kind:       "CountResponse",
					},
					ObjectMeta: metav1.ObjectMeta{
						Namespace: namespace,
						Name:      kind,
						CreationTimestamp: metav1.Time{
							Time: time.Now(),
						},
						ResourceVersion: fmt.Sprintf("%d", countResp.Header.Revision),
					},
					Spec: apiextv1.CountResponseSpec{
						Count: countResp.Count,
					},
				}

				contentType, contentDetails := responseContent(r.Header)

				columns := []metav1.TableColumnDefinition{
					{
						Name:   "Name",
						Type:   "string",
						Format: "name",
					},
					{
						Name: "Count",
						Type: "integer",
					},
				}
				cells := []interface{}{kind, countResp.Count}

				container, ok, err := tableResponse(contentDetails, resp.ResourceVersion, columns, cells, &resp)
				if err != nil {
					statusCode = http.StatusInternalServerError
					http.Error(w, err.Error(), http.StatusInternalServerError)

					return
				}
				if !ok {
					container = apiextv1.CountResponseList{
						TypeMeta: metav1.TypeMeta{
							APIVersion: apiextv1.SchemeBuilder.GroupVersion.String(),
							Kind:       "CountResponseList",
						},
						ListMeta: metav1.ListMeta{
							ResourceVersion: resp.ResourceVersion,
						},
						Items: []apiextv1.CountResponse{resp},
					}
				}

				if err := writeResponse(w, http.StatusOK, container, contentType); err != nil {
					logger.Info("Write error", "error", err)

					return
				}
			},
		},
	}
}
