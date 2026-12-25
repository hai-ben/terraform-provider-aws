// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package mq_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/mq"
	"github.com/google/go-cmp/cmp"
	tfmq "github.com/hashicorp/terraform-provider-aws/internal/service/mq"
	"github.com/hashicorp/terraform-provider-aws/names"
)

// fakeBrokerUsers serves CreateUser, DescribeUser and UpdateUser for one broker.
// CreateUser fails like the API does when the broker already has a replication user.
type fakeBrokerUsers struct {
	replicationUser string
	calls           []string
	updateBody      map[string]any
}

func (f *fakeBrokerUsers) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
	f.calls = append(f.calls, r.Method+" "+username)

	writeError := func(status int, errorType, message string) {
		w.Header().Set("X-Amzn-Errortype", errorType)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"message": message}) //nolint:errcheck // just testing
	}

	switch r.Method {
	case http.MethodPost:
		writeError(http.StatusBadRequest, "BadRequestException", "Broker [test] already has replication user")
	case http.MethodGet:
		if username != f.replicationUser {
			writeError(http.StatusNotFound, "NotFoundException", "Cannot find user")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"brokerId": "test", "username": username, "replicationUser": true}) //nolint:errcheck // just testing
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &f.updateBody) //nolint:errcheck // just testing
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{}")) //nolint:errcheck // just testing
	}
}

func TestUpdateBrokerUsers_replicationUserAlreadyOnBroker(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		NewUser   map[string]any
		WantCalls []string
		WantErr   bool
	}{
		"declared replication user is adopted": {
			NewUser: map[string]any{
				"console_access":   false,
				names.AttrUsername: "repl",
				names.AttrPassword: "TestTest2222",
				"replication_user": true,
			},
			WantCalls: []string{"POST repl", "GET repl", "PUT repl"},
		},
		"broker has a different replication user": {
			NewUser: map[string]any{
				"console_access":   false,
				names.AttrUsername: "repl2",
				names.AttrPassword: "TestTest2222",
				"replication_user": true,
			},
			WantCalls: []string{"POST repl2", "GET repl2"},
			WantErr:   true,
		},
		"ordinary user error is returned": {
			NewUser: map[string]any{
				"console_access":   false,
				names.AttrUsername: "repl",
				names.AttrPassword: "TestTest2222",
				"replication_user": false,
			},
			WantCalls: []string{"POST repl"},
			WantErr:   true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeBrokerUsers{replicationUser: "repl"}
			ts := httptest.NewServer(fake)
			t.Cleanup(ts.Close)

			conn := mq.New(mq.Options{
				Region:       "us-west-2", //lintignore:AWSAT003
				BaseEndpoint: aws.String(ts.URL),
				Credentials:  credentials.NewStaticCredentialsProvider("AKID", "SECRET", "SESSION"),
			})

			_, err := tfmq.UpdateBrokerUsers(t.Context(), conn, "test", []any{}, []any{tc.NewUser})

			if gotErr := err != nil; gotErr != tc.WantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if diff := cmp.Diff(fake.calls, tc.WantCalls); diff != "" {
				t.Fatalf("unexpected API calls (+wanted, -got): %s", diff)
			}
			if fake.updateBody != nil && fake.updateBody[names.AttrPassword] != "TestTest2222" {
				t.Fatalf("UpdateUser did not set the configured password: %v", fake.updateBody)
			}
		})
	}
}
