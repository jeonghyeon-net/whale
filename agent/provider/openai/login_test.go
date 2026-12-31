package openai

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jeonghyeon-net/whale/agent/loop"
)

type fakeSignIn struct {
	*fakeOpenAI
	provider *Provider
	address  url.Values
	client   string
	subject  string
	scope    string
	refusals int
}

func startSignIn(t *testing.T) *fakeSignIn {
	fake := &fakeOpenAI{routes: http.NewServeMux()}
	signIn := &fakeSignIn{fakeOpenAI: fake, client: "oaiapp_new", subject: "user_1", scope: requestedScopes}
	fake.Server = httptest.NewServer(fake.routes)
	t.Cleanup(fake.Close)
	fake.routes.HandleFunc("GET /v1/models", fake.models)
	fake.routes.HandleFunc("POST /v1/responses", fake.respond)
	fake.routes.HandleFunc("POST /api/accounts/oauth/token", signIn.exchange)
	signIn.provider = fake.open(t)
	return signIn
}

func (f *fakeSignIn) exchange(writer http.ResponseWriter, request *http.Request) {
	verifier := loginAttempt{verifier: request.FormValue("code_verifier")}
	address, _ := url.Parse(verifier.address(authServer{}, ""))
	isSame := request.FormValue("code") == "code" &&
		request.FormValue("client_id") == f.client &&
		request.FormValue("redirect_uri") == f.address.Get("redirect_uri") &&
		request.FormValue("resource") == planResource &&
		address.Query().Get("code_challenge") == f.address.Get("code_challenge")
	if !isSame || f.refusals > 0 {
		f.refusals--
		http.Error(writer, `{"error":"invalid_grant"}`, http.StatusBadRequest)
		return
	}
	claims := fmt.Sprintf(`{"iss":%q,"aud":[%q],"exp":%d,"nonce":%q,"sub":%q,"email":"e"}`,
		f.URL, f.client, time.Now().Add(time.Hour).Unix(), f.address.Get("nonce"), f.subject)
	fmt.Fprintf(writer, `{"access_token":"signed-in","refresh_token":"r","expires_in":3600,"scope":%q,"id_token":"h.%s.s"}`,
		f.scope, base64.RawURLEncoding.EncodeToString([]byte(claims)))
}

func (f *fakeSignIn) callbackAddress(state string) string {
	return f.address.Get("redirect_uri") + "?" + url.Values{"code": {"code"}, "client_id": {f.client}, "state": {state}}.Encode()
}

func (f *fakeSignIn) login(t *testing.T, name loop.AccountName, browse func()) error {
	t.Helper()
	return f.provider.Login(t.Context(), name, func(address string) {
		f.browseTo(t, address)
		browse()
	}, nil)
}

func (f *fakeSignIn) browseTo(t *testing.T, address string) {
	query, isOurs := strings.CutPrefix(address, f.URL+"/api/accounts/authorize?")
	values, err := url.ParseQuery(query)
	if !isOurs || err != nil {
		t.Error(address, err)
	}
	f.address = values
}

func (f *fakeSignIn) returnToWhale(t *testing.T) func() {
	return func() { visit(t, f.callbackAddress(f.address.Get("state")), http.StatusOK) }
}

func visit(t *testing.T, address string, want int) {
	t.Helper()
	response, err := http.Get(address)
	if err != nil {
		t.Error(err)
		return
	}
	response.Body.Close()
	if response.StatusCode != want {
		t.Error(address, response.Status)
	}
}

func TestLoginAddsAWorkingAccount(t *testing.T) {
	signIn := startSignIn(t)
	mustNot(t, signIn.login(t, "plus", signIn.returnToWhale(t)))
	if signIn.address.Get("client_id") != "dynamic_agent_client" || signIn.address.Get("agent_name_hint") != "whale" {
		t.Fatal(signIn.address)
	}
	host := signIn.address.Get("ext_agent_host_id")
	if !strings.HasPrefix(host, "urn:uuid:") {
		t.Fatal(host)
	}
	listOrReport(t, signIn.provider)
	signIn.wantTokens(t, "signed-in")
	listOrReport(t, mustOpen(t, signIn.provider.file.path))
	wantNoListener(t, signIn.address.Get("redirect_uri"))

	mustNot(t, signIn.login(t, "plus", signIn.returnToWhale(t)))
	again := signIn.address
	if again.Get("client_id") != "oaiapp_new" || again.Has("agent_name_hint") || !again.Has("id_token_hint") {
		t.Fatal(again)
	}
	if again.Get("ext_agent_host_id") != host || len(signIn.provider.accounts) != 1 {
		t.Fatal("the second sign-in made a new host or account")
	}
}

func TestRejectedCodeIsTriedAgainWithTheIssuedClient(t *testing.T) {
	signIn := startSignIn(t)
	signIn.refusals = 1
	var clients []string
	mustNot(t, signIn.login(t, "plus", func() {
		clients = append(clients, signIn.address.Get("client_id"))
		signIn.returnToWhale(t)()
	}))
	if fmt.Sprint(clients) != "[dynamic_agent_client oaiapp_new]" {
		t.Fatal(clients)
	}
	signIn.refusals = 2
	wantError(t, signIn.login(t, "second", signIn.returnToWhale(t)), "Plus or Pro")
}

func wantNoListener(t *testing.T, address string) {
	t.Helper()
	parsed, err := url.Parse(address)
	mustNot(t, err)
	if connection, err := net.Dial("tcp4", parsed.Host); err == nil {
		connection.Close()
		t.Fatal("the callback server is still open")
	}
}

func TestWrongStateDoesNotEndTheLogin(t *testing.T) {
	signIn := startSignIn(t)
	mustNot(t, signIn.login(t, "plus", func() {
		visit(t, signIn.callbackAddress("wrong"), http.StatusBadRequest)
		visit(t, signIn.callbackAddress(signIn.address.Get("state")), http.StatusOK)
	}))
}

func TestPastedAddress(t *testing.T) {
	signIn := startSignIn(t)
	pasted := make(chan string, 1)
	show := func(address string) {
		signIn.browseTo(t, address)
		pasted <- " " + signIn.callbackAddress(signIn.address.Get("state")) + "\n"
	}
	mustNot(t, signIn.provider.Login(t.Context(), "plus", show, pasted))

	pasted <- "http://127.0.0.1:1455/auth/callback?code=code&state=wrong"
	err := signIn.provider.Login(t.Context(), "second", func(string) {}, pasted)
	wantError(t, err, "another sign-in attempt")
}

func TestLoginUsesAnotherPortWhenItsOwnIsTaken(t *testing.T) {
	if holder, err := net.Listen("tcp4", preferredAddress); err == nil {
		defer holder.Close()
	}
	signIn := startSignIn(t)
	mustNot(t, signIn.login(t, "plus", signIn.returnToWhale(t)))
	if strings.Contains(signIn.address.Get("redirect_uri"), ":1455/") {
		t.Fatal(signIn.address)
	}
}

func TestRefusedLoginsChangeNothing(t *testing.T) {
	signIn := startSignIn(t)
	wantError(t, signIn.login(t, "plus", func() {
		denied := url.Values{"error": {"access_denied"}, "state": {signIn.address.Get("state")}}
		visit(t, signIn.address.Get("redirect_uri")+"?"+denied.Encode(), http.StatusOK)
	}), "access_denied")

	signIn.scope = "openid"
	wantError(t, signIn.login(t, "plus", signIn.returnToWhale(t)), "did not allow whale to use the plan")
	signIn.scope = requestedScopes
	wantError(t, signIn.login(t, "plus", func() {
		callback := signIn.callbackAddress(signIn.address.Get("state"))
		signIn.address.Set("nonce", "other")
		visit(t, callback, http.StatusOK)
	}), "another sign-in")
	if len(signIn.provider.accounts) != 0 {
		t.Fatal("a refused sign-in added an account")
	}

	mustNot(t, signIn.login(t, "plus", signIn.returnToWhale(t)))
	saved := readFile(t, signIn.provider.file.path)
	signIn.subject = "user_2"
	wantError(t, signIn.login(t, "plus", signIn.returnToWhale(t)), "another ChatGPT account")
	signIn.client = "oaiapp_other"
	wantError(t, signIn.login(t, "plus", signIn.returnToWhale(t)), "another registration")
	if readFile(t, signIn.provider.file.path) != saved {
		t.Fatal("a refused sign-in changed the settings file")
	}
}

func TestCanceledLoginClosesTheListener(t *testing.T) {
	signIn := startSignIn(t)
	ctx, cancel := context.WithCancel(t.Context())
	err := signIn.provider.Login(ctx, "plus", func(address string) {
		signIn.browseTo(t, address)
		cancel()
	}, nil)
	wantError(t, err, "canceled")
	wantNoListener(t, signIn.address.Get("redirect_uri"))
}

func TestLoginStopsWaitingForTheSettingsLockWhenCanceled(t *testing.T) {
	signIn := startSignIn(t)
	unlocked := make(chan func(), 1)
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := signIn.provider.Login(ctx, "plus", func(address string) {
		signIn.browseTo(t, address)
		go func() {
			lock, err := signIn.provider.file.lock(context.Background())
			if err != nil {
				t.Error(err)
				return
			}
			var once sync.Once
			unlock := func() { once.Do(lock.release) }
			unlocked <- unlock
			timer := time.AfterFunc(time.Second, unlock)
			defer timer.Stop()
			visit(t, signIn.callbackAddress(signIn.address.Get("state")), http.StatusOK)
		}()
	}, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("%v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Login waited %s", elapsed)
	}
	unlock := <-unlocked
	unlock()
}

func TestLoginStopsWaitingForTheSettingsLockBeforeStarting(t *testing.T) {
	signIn := startSignIn(t)
	lock, err := signIn.provider.file.lock(t.Context())
	mustNot(t, err)
	defer lock.release()
	old := fileLockWait
	fileLockWait = 50 * time.Millisecond
	t.Cleanup(func() { fileLockWait = old })
	start := time.Now()
	err = signIn.provider.Login(t.Context(), "plus", func(string) {
		t.Error("the sign-in started without the settings lock")
	}, nil)
	if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("%v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Login waited %s", elapsed)
	}
}

func TestStartLoginStopsWaitingForTheSettingsLockWhenCanceled(t *testing.T) {
	signIn := startSignIn(t)
	lock, err := signIn.provider.file.lock(t.Context())
	mustNot(t, err)
	defer lock.release()
	old := fileLockWait
	fileLockWait = time.Minute
	t.Cleanup(func() { fileLockWait = old })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	timer := time.AfterFunc(30*time.Millisecond, cancel)
	defer timer.Stop()
	start := time.Now()
	err = signIn.provider.Login(ctx, "plus", func(string) {
		t.Error("the sign-in started without the settings lock")
	}, nil)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("%v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("Login waited %s", elapsed)
	}
}
