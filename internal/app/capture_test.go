//go:build capture

// The pictures of the docs: the connector against an envtest API server and the fake homeserver and
// operator, with the names of docs/guides/1-first-answer.md. Run with mise run capture.
package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/szymonrychu/any-agents-matrix-connector/internal/app"
	"github.com/szymonrychu/any-agents-matrix-connector/internal/config"
	"github.com/szymonrychu/any-agents-matrix-connector/internal/crdtest"
	"github.com/szymonrychu/any-agents-matrix-connector/internal/matrix/fakesynapse"
	"github.com/szymonrychu/any-agents-matrix-connector/internal/operator/fakeoperator"
)

func TestCapture(t *testing.T) {
	const ns, roomID = "sessions", "!abc:example.com"
	c := crdtest.New(t)
	c.Namespace = ns
	if err := c.Client.Create(t.Context(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}}); err != nil {
		t.Fatal(err)
	}
	op := fakeoperator.New(t)
	op.AddPool(ns, "chat", "chat-token")
	op.AddSession(ns, "s1", "uid-1", "chat", "matrix/first")
	hs := fakesynapse.New(t)
	hs.AddRoom(roomID, nil, map[string]string{bot: "Bot", alice: "Alice Example", "@carol:example.com": "Carol Example"})
	first := room(c, "first", "chat", roomID)
	con := connector(c, "chat", bot, hs.URL)
	con.Spec.AccessTokenSecretRef.Name = "matrix-bot"
	create(t, c, secret(c, "chat-token", "chat-token"), secret(c, "matrix-bot", hs.Token), con, first)

	tools, files, metrics := freeAddr(t), freeAddr(t), freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- app.Run(ctx, config.Config{
			ShutdownGrace: 5 * time.Second, OperatorURL: op.URL, Namespaces: []string{ns},
			ToolsToken: "tools-token", FilesURL: "http://" + files,
			ToolsAddr: tools, FilesAddr: files, MetricsAddr: metrics,
		}, c.Config)
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	eventually(t, "readyz", func() bool { status, _ := get("http://" + metrics + "/readyz"); return status == http.StatusOK })

	kubeconfig := writeKubeconfig(t, c)
	kubectl := func() string {
		cmd := exec.CommandContext(t.Context(), filepath.Join(os.Getenv("KUBEBUILDER_ASSETS"), "kubectl"), "-n", ns, "get", "amc,amr")
		cmd.Env = []string{"HOME=" + t.TempDir(), "KUBECONFIG=" + kubeconfig}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("kubectl: %v: %s", err, out)
		}
		return string(out)
	}
	var objects string
	// One True for the room, two for the connector.
	eventually(t, "the accepted objects", func() bool { objects = kubectl(); return strings.Count(objects, "True") == 3 })
	picture(t, "step-1-objects.svg", "$ kubectl -n sessions get amc,amr\n"+objects)

	say(hs, roomID, "hello")
	eventually(t, "the message at the pool", func() bool { return posted(op, ns, "hello") })
	session := connect(t, "http://"+tools+"/mcp", headers{
		"Authorization": "Bearer tools-token", "X-Aaso-Namespace": ns,
		"X-Aaso-Session": "s1", "X-Aaso-Session-Uid": "uid-1",
	})
	call(t, session, "matrix_send", map[string]any{"text": "Hello, Alice."})
	var counted []string
	counters := func() string {
		counted = nil
		_, body := get("http://" + metrics + "/metrics")
		for line := range strings.Lines(body) {
			if strings.HasPrefix(line, "amc_inbound_total") || strings.HasPrefix(line, "amc_sends_total") {
				counted = append(counted, line)
			}
		}
		return "$ curl -s localhost:9090/metrics | grep -E '^amc_(inbound|sends)_total'\n" + strings.Join(counted, "")
	}
	var shown string
	eventually(t, "the counters", func() bool { shown = counters(); return len(counted) == 3 })
	picture(t, "step-1-counters.svg", shown)

	// Step 2: only Alice is heard, so a message of Carol is ignored. Nothing tells when the
	// connector has read the change, hence the wait.
	if err := c.Client.Patch(t.Context(), first, client.RawPatch("application/merge-patch+json", []byte(`{"spec":{"allowedSenders":["`+alice+`"]}}`))); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Second)
	hs.PostType(roomID, "@carol:example.com", "m.room.message", map[string]any{"msgtype": "m.text", "body": "hi"}, time.Now().UnixMilli())
	eventually(t, "the ignored message", func() bool {
		shown = counters()
		return strings.Contains(shown, `result="ignored"} 2`)
	})
	if !strings.Contains(shown, `result="posted"} 1`) {
		t.Fatalf("the message of Carol reached the pool:\n%s", shown)
	}
	picture(t, "step-2-counters.svg", shown)

	// Step 3: with trigger Mention, a message without a mention word is ignored.
	patch := func(o client.Object, body string) {
		if err := c.Client.Patch(t.Context(), o, client.RawPatch("application/merge-patch+json", []byte(body))); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
	}
	patch(first, `{"spec":{"trigger":"Mention","mentionWords":["robot","assistant"]}}`)
	say(hs, roomID, "good morning")
	say(hs, roomID, "robot, good morning")
	eventually(t, "the mention at the pool", func() bool {
		shown = counters()
		return posted(op, ns, "robot, good morning") && strings.Contains(shown, `result="posted"} 2`) &&
			strings.Contains(shown, `result="ignored"} 3`)
	})
	picture(t, "step-3-counters.svg", shown)

	// Step 4: the agent asks for an upload address and sends a file through it.
	var file struct{ Command string }
	if err := json.Unmarshal([]byte(call(t, session, "matrix_send_file", map[string]any{"name": "report.txt"})), &file); err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(file.Command)
	upload := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(upload, []byte("Weekly report: nothing to report.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	answer, err := exec.CommandContext(t.Context(), "curl", "-sS", "--fail-with-body", "-T", upload, words[len(words)-1]).CombinedOutput()
	if err != nil {
		t.Fatalf("curl: %v: %s", err, answer)
	}
	// The address carries a signature, so the picture names it instead.
	picture(t, "step-4-upload.svg", "$ curl -sS --fail-with-body -T report.txt <the address the tool answered>\n"+
		string(answer)+"$ curl -s localhost:9090/metrics | grep '^amc_sends_total'\n"+
		grepPrefix(counters(), "amc_sends_total"))

	// Step 5: the ids of a bridge. No bridge runs here: the fake homeserver sends as its users.
	const bridgeRoom, bridgeBot, self, person = "!def:example.com", "@facebookbot:example.com",
		"@facebook_1000:example.com", "@facebook_2000:example.com"
	hs.AddRoom(bridgeRoom, nil, map[string]string{bot: "Bot", bridgeBot: "Bridge", self: "Bot (bridged)", person: "Bob Example"})
	patch(con, `{"spec":{"bridge":{"botIDs":["`+bridgeBot+`"],"selfIDs":["`+self+`"]}}}`)
	messenger := room(c, "messenger", "chat", bridgeRoom)
	messenger.Spec.AllowedSenders = []string{person}
	create(t, c, messenger)
	eventually(t, "the accepted room", func() bool { objects = kubectl(); return strings.Count(objects, "True") == 4 })
	time.Sleep(2 * time.Second)
	picture(t, "step-5-objects.svg", "$ kubectl -n sessions get amc,amr\n"+objects)
}

// grepPrefix keeps the lines of text that start with prefix.
func grepPrefix(text, prefix string) string {
	var kept strings.Builder
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, prefix) {
			kept.WriteString(line)
		}
	}
	return kept.String()
}

func writeKubeconfig(t *testing.T, c *crdtest.Cluster) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kubeconfig")
	err := clientcmd.WriteToFile(clientcmdapi.Config{
		Clusters:       map[string]*clientcmdapi.Cluster{"c": {Server: c.Config.Host, CertificateAuthorityData: c.Config.CAData}},
		AuthInfos:      map[string]*clientcmdapi.AuthInfo{"u": {ClientCertificateData: c.Config.CertData, ClientKeyData: c.Config.KeyData}},
		Contexts:       map[string]*clientcmdapi.Context{"c": {Cluster: "c", AuthInfo: "u"}},
		CurrentContext: "c",
	}, path)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// picture draws the text of a terminal into docs/images/name and prints it for the block under it.
func picture(t *testing.T, name, text string) {
	t.Helper()
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	width := 0
	for _, l := range lines {
		width = max(width, len(l))
	}
	var b strings.Builder
	w, h := width*9+32, len(lines)*20+24
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	b.WriteString(`<rect width="100%" height="100%" rx="6" fill="#0a0f10"/>` + "\n")
	b.WriteString(`<g font-family="ui-monospace,Menlo,Consolas,monospace" font-size="14" fill="#dde7e9">` + "\n")
	for i, l := range lines {
		// textLength keeps the columns and the width whatever monospace font the reader has.
		fmt.Fprintf(&b, `<text x="16" y="%d" textLength="%d" xml:space="preserve">%s</text>`+"\n", i*20+28, len(l)*9, html.EscapeString(l))
	}
	b.WriteString("</g>\n</svg>\n")
	if err := os.WriteFile(filepath.Join("..", "..", "docs", "images", name), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s:\n%s", name, text)
}
