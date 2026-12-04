// Copyright (c) The Conn3x Authors
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opentofu/opentofu/internal/command"
	"github.com/zclconf/go-cty/cty"
)

// ansible_connection picks how conn3x run reaches a host.
func TestRunAnsibleConnection(t *testing.T) {
	o := runOptions{}
	for name, c := range map[string]struct {
		vars map[string]string
		want map[string]cty.Value
	}{
		"local": {map[string]string{"ansible_connection": "local"}, map[string]cty.Value{"controller": cty.True}},
		"docker, inventory name": {map[string]string{"ansible_connection": "community.docker.docker"},
			map[string]cty.Value{"container": cty.StringVal("web1"), "container_engine": cty.StringVal("docker")}},
		"docker host and user win": {map[string]string{"ansible_connection": "docker", "ansible_host": "a", "ansible_docker_host": "b", "ansible_user": "u", "ansible_docker_user": "app"},
			map[string]cty.Value{"container": cty.StringVal("b"), "user": cty.StringVal("app")}},
		"podman": {map[string]string{"ansible_connection": "containers.podman.podman", "ansible_host": "c1", "ansible_become": "yes"},
			map[string]cty.Value{"container": cty.StringVal("c1"), "container_engine": cty.StringVal("podman"), "become": cty.True}},
	} {
		got := o.sshFor("web1", c.vars)
		for k, v := range c.want {
			if !got[k].RawEquals(v) {
				t.Errorf("%s: %s = %#v, want %#v", name, k, got[k], v)
			}
		}
	}
	if _, err := connectionOf(map[string]string{"ansible_connection": "winrm"}); err == nil {
		t.Error("winrm accepted")
	}
	if c, err := connectionOf(map[string]string{"ansible_connection": "ssh"}); err != nil || c != "" {
		t.Errorf("ssh: %q %v", c, err)
	}
}

func TestRunConnectionFlag(t *testing.T) {
	for name, tc := range map[string]struct {
		inventory, connection, wantErr string
	}{
		"flag fills missing inventory value": {
			inventory:  "web1\n",
			connection: "local",
		},
		"inventory wins over flag": {
			inventory:  "web1 ansible_connection=local\n",
			connection: "ssh",
		},
		"unknown flag value is rejected": {
			inventory:  "web1\n",
			connection: "winrm",
			wantErr:    "host web1: ansible_connection=winrm isn't one conn3x run can use",
		},
	} {
		t.Run(name, func(t *testing.T) {
			inv := filepath.Join(t.TempDir(), "inventory.ini")
			if err := os.WriteFile(inv, []byte(tc.inventory), 0o600); err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			o := runOptions{
				inventory:  inv,
				args:       "printf hi",
				connection: tc.connection,
				pattern:    "all",
				forks:      1,
			}
			code := runRun(context.Background(), o, &out, &errOut)
			if tc.wantErr != "" {
				if code != 1 || !strings.Contains(errOut.String(), tc.wantErr) {
					t.Fatalf("exit %d, stderr %q, want %q", code, errOut.String(), tc.wantErr)
				}
				return
			}
			if code != 0 || !strings.Contains(out.String(), "web1 | changed\n  hi\n") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestRunConnectionFlagCLI(t *testing.T) {
	old := stdout
	var out strings.Builder
	stdout = &out
	t.Cleanup(func() { stdout = old })

	args := []string{"-i", "localhost,", "-connection", "local", "-a", "printf hi", "all"}
	if code := command.RunCommand(runCommand(), testMeta(t), args); code != 0 || !strings.Contains(out.String(), "localhost | changed\n  hi\n") {
		t.Fatalf("exit %d, stdout %q", code, out.String())
	}
}
