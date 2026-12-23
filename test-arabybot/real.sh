#!/usr/bin/env bash
# Installs the built bundle in a running Casdoor, the way its Marketplace page does, and sends a code through it.
# The key does not exist, so ArabyBot refuses the message: nothing is sent, and the refusal has to reach Casdoor.
set -euo pipefail
D=$1; C=http://127.0.0.1:8000; J=$(mktemp)
api() { curl -sS -m 90 -b "$J" -c "$J" -H 'Content-Type: application/json' "$@"; }
for _ in $(seq 60); do curl -sf -o /dev/null "$C/api/get-global-providers" && break; sleep 3; done
jq -n --arg p "$ADMIN_PASSWORD" '{application: "app-built-in", organization: "built-in", username: "admin", password: $p, signinMethod: "Password", type: "login"}' > /tmp/login.json
api "$C/api/login" -d @/tmp/login.json | jq -c '{status, msg}' | tee /tmp/l; grep -q '"status":"ok"' /tmp/l
base64 -w0 "$D/arabybot.wasm" > /tmp/module.txt
jq -n --rawfile b "$D/bundle.json" --rawfile m /tmp/module.txt \
  '{owner: "built-in", name: "whatsapp", integrationId: "arabybot", version: "", variables: {}, application: "", clientId: "", clientSecret: "abk_this_key_does_not_exist", bundle: $b, module: $m}' > /tmp/install.json
api "$C/api/install-integration" -d @/tmp/install.json | jq -c '{status, msg, name: .data.name, kind: .data.kind}' | tee /tmp/installed; grep -q '"status":"ok"' /tmp/installed
api "$C/api/get-provider?id=built-in/whatsapp" | jq -c '{status, msg, provider: (.data | {owner, name, category, type, subType}?)}'
echo "--- without a template code"
api "$C/api/send-sms?provider=whatsapp" -d '{"content":"482913","receivers":["+201001234567"]}' | tee /tmp/a; echo; grep -q 'fill in the template code' /tmp/a
api "$C/api/get-provider?id=built-in/whatsapp" | jq '.data | .templateCode = "login_code:ar" | .clientSecret = "abk_this_key_does_not_exist"' > /tmp/p.json
api "$C/api/update-provider?id=built-in/whatsapp" -d @/tmp/p.json | jq -c '{status, msg, data}'
echo "--- with one"
api "$C/api/send-sms?provider=whatsapp" -d '{"content":"482913","receivers":["+201001234567"]}' | tee /tmp/b; echo; grep -q 'INVALID_KEY' /tmp/b
