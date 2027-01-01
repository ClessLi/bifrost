package loader

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoader_LoadFromFilePath_LuaBlock(t *testing.T) {
	conf := `server {
    server_name test.xxxx.com;
    listen 80;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto $http_x_forwarded_protocol;
    proxy_set_header X-Rewrite-URL $request_uri;

    location /test/ {

        set_by_lua_block $foo {
            local ok, err = pcall(require("phases_modules").set_process)
            if not ok then
            local emsg = "[LUA Framework], set_process failed."
            ngx.log(ngx.ERR, emsg, err)
            end
        }

        content_by_lua_block {
            local tbl = { a = "}", b = '{' } -- } comment brace
            --[[ } long comment ]]
            ngx.say(tbl.a)
        }

        if ($request_uri !~* ^/test-resource/goofy/(.*)$ ) {
            rewrite ^/test-resource/(.*)$ /test-resource/goofy/$1 break;
        }

        proxy_pass http://test2.xxx.com;
    }
}
`

	tmpDir := t.TempDir()
	confPath := filepath.Join(tmpDir, "test.nginx")
	if err := os.WriteFile(confPath, []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}

	l := NewLoader()
	cfg, _, err := l.LoadFromFilePath(confPath)
	if err != nil {
		t.Fatalf("LoadFromFilePath failed: %v", err)
	}

	rendered := string(cfg.Bytes())
	if !strings.Contains(rendered, "set_by_lua_block $foo {") {
		t.Fatalf("rendered config missing set_by_lua_block:\n%s", rendered)
	}
	if !strings.Contains(rendered, "content_by_lua_block {") {
		t.Fatalf("rendered config missing content_by_lua_block:\n%s", rendered)
	}
	if !strings.Contains(rendered, "proxy_pass http://test2.xxx.com;") {
		t.Fatalf("rendered config missing proxy_pass:\n%s", rendered)
	}
	if strings.Contains(rendered, "};") {
		t.Fatalf("lua block should not have trailing semicolon:\n%s", rendered)
	}

	jsonData, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	reloaded, _, err := l.LoadFromJsonBytes(jsonData)
	if err != nil {
		t.Fatalf("LoadFromJsonBytes failed: %v", err)
	}
	if !strings.Contains(string(reloaded.Bytes()), "set_by_lua_block $foo {") {
		t.Fatalf("reloaded config missing set_by_lua_block:\n%s", string(reloaded.Bytes()))
	}
}

func TestLoader_LoadFromFilePath_UnmatchedClosingBraceNoPanic(t *testing.T) {
	tmpDir := t.TempDir()
	confPath := filepath.Join(tmpDir, "bad.nginx")
	if err := os.WriteFile(confPath, []byte("server {\n    listen 80;\n}\n}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	l := NewLoader()
	_, _, err := l.LoadFromFilePath(confPath)
	if err == nil {
		t.Fatal("expected error for unmatched closing brace, got nil")
	}
}
