package routes

import (
	"cm-api/auth"
	database "cm-api/db"
	"cm-api/kube"
	"cm-api/repository"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

type WSWriter struct {
	ws *websocket.Conn
}

func (w *WSWriter) Write(p []byte) (int, error) {
	err := w.ws.WriteMessage(websocket.BinaryMessage, p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func GetRunningPodNameFromDeployment(
	ctx context.Context,
	client kubernetes.Interface,
	namespace, deploymentName string,
) (string, error) {

	deploy, err := client.AppsV1().
		Deployments(namespace).
		Get(ctx, deploymentName, metav1.GetOptions{})
	if err != nil {
		return "", err
	}

	selector, err := metav1.LabelSelectorAsSelector(deploy.Spec.Selector)
	if err != nil {
		return "", err
	}

	pods, err := client.CoreV1().
		Pods(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: selector.String(),
		})
	if err != nil {
		return "", err
	}

	for _, pod := range pods.Items {
		if pod.Status.Phase == corev1.PodRunning && isPodReady(pod) {
			return pod.Name, nil
		}
	}

	return "", fmt.Errorf("no running ready pod found")
}

func isPodReady(pod corev1.Pod) bool {
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodReady && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func PodShellWS() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ---- Get Kubernetes client from context ----
		clientVal, err := kube.GetKubeClient(c)
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "kube client not found"})
			return
		}

		config, err := kube.GetKubeConfig(c)
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "kube config not found"})
			return
		}
		clientset := clientVal.KubeClient

		db, ok := database.GetDb(c)

		if !ok {
			c.AbortWithStatusJSON(500, gin.H{"error": "No db found on context"})
		}
		// ---- Query params ----
		serviceId, err := strconv.Atoi(c.Query("serviceid"))
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "serviceid not valid"})
			return
		}
		token := c.Query("token")

		_, err = auth.ParseToken(token)

		if err != nil {
			c.AbortWithStatus(401)
			return
		}

		serviceRepo := repository.NewServiceRepository(db)

		service, err := serviceRepo.GetByID(uint(serviceId))

		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "requested service not found"})
			return
		}

		ns := service.Namespace

		pod, err := GetRunningPodNameFromDeployment(c, clientset, ns, fmt.Sprintf("deployment-%s", service.CmId))

		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{"error": "no running pod found in the deployment"})
		}

		container := "app"

		if ns == "" || pod == "" {
			c.AbortWithStatusJSON(400, gin.H{"error": "namespace and pod required"})
			return
		}

		// ---- Upgrade WebSocket ----
		ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer ws.Close()

		// ---- Pipes for stdin ----
		stdinReader, stdinWriter := io.Pipe()

		// ---- Exec output → WebSocket ----
		wsWriter := &WSWriter{ws: ws}

		// ---- Build exec request ----
		req := clientset.CoreV1().
			RESTClient().
			Post().
			Resource("pods").
			Name(pod).
			Namespace(ns).
			SubResource("exec")

		req.VersionedParams(&corev1.PodExecOptions{
			Container: container,
			Command:   []string{"/bin/sh"},
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
			TTY:       true,
		}, scheme.ParameterCodec)

		executor, err := remotecommand.NewSPDYExecutor(
			config,
			http.MethodPost,
			req.URL(),
		)
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte(err.Error()))
			return
		}

		// ---- WS → stdinWriter ----
		go func() {
			defer stdinWriter.Close()

			for {
				msgType, msg, err := ws.ReadMessage()
				if err != nil {
					return
				}

				switch msgType {
				case websocket.TextMessage, websocket.BinaryMessage:
					if _, err := stdinWriter.Write(msg); err != nil {
						return
					}
				default:
					// ignore control frames
				}
			}
		}()

		// ---- Exec stream (blocking) ----
		err = executor.StreamWithContext(c, remotecommand.StreamOptions{
			Stdin:  stdinReader,
			Stdout: wsWriter,
			Stderr: wsWriter,
			Tty:    true,
		})

		// ---- Exec ended ----
		if err != nil {
			ws.WriteMessage(websocket.TextMessage, []byte(err.Error()))
		}
	}
}
