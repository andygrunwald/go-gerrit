#!/usr/bin/env bash
#
# Creates our own test data on the running Gerrit server: users, groups and a
# project with changes in different states. The Go tests rely on it.
# If you change something here, check the tests in the integration folder.

set -euo pipefail

URL=http://localhost:8080
PROJECT=playground

# api <user> <method> <path> [json]
# Prints the response only if the request fails.
api() {
  local body=() response
  [ $# -lt 4 ] || body=(--data "$4")
  response=$(curl --silent --show-error --fail-with-body --user "$1:secret" --request "$2" \
    --header 'Content-Type: application/json' "${body[@]}" "$URL/a$3") \
    || { echo "$2 $3 failed: $response"; return 1; }
}

group_id() {
  curl --silent --fail --user admin:secret "$URL/a/groups/$1" | grep -oE '[0-9a-f]{40}' | head -1
}

until curl --silent --fail --output /dev/null "$URL/config/server/version"; do sleep 1; done

echo "Creating users and groups ..."
for user in maintainer:Mary:Maintainer contributor:Carl:Contributor ci-bot:CI:Bot; do
  IFS=: read -r name first last <<< "$user"
  api admin PUT "/accounts/$name" \
    "{\"name\": \"$first $last\", \"email\": \"$name@example.com\", \"http_password\": \"secret\"}"
done
api admin PUT /groups/maintainers '{"description": "Owners of the playground project", "members": ["maintainer"]}'
api admin PUT /groups/ci-bots '{"description": "May vote on Verified", "members": ["ci-bot"]}'

api admin POST /projects/All-Projects/access "{\"add\": {\"refs/heads/*\": {\"permissions\": {\"label-Verified\":
  {\"label\": \"Verified\", \"rules\": {\"$(group_id ci-bots)\": {\"action\": \"ALLOW\", \"min\": -1, \"max\": 1}}}}}}}"

echo "Creating users for the imported reviews ..."
# Every imported review entry refers to its user by ID. We create invented users with the same IDs.
# Gerrit takes the ID of the next user from refs/sequences/accounts.
server_id=$(git config -f /var/gerrit/etc/gerrit.config gerrit.serverId)
git -C /var/gerrit/git/webhooks.git for-each-ref --format='%(refname)' 'refs/changes/*/*/meta' \
  | git -C /var/gerrit/git/webhooks.git log --stdin --format='%ae%n%B' \
  | grep -oE "[0-9]+@$server_id" | cut -d@ -f1 | sort -un \
  | while read -r id; do
      blob=$(printf %s "$id" | git -C /var/gerrit/git/All-Users.git hash-object -w --stdin)
      git -C /var/gerrit/git/All-Users.git update-ref refs/sequences/accounts "$blob"
      api admin PUT "/accounts/user-$id" \
        "{\"name\": \"Test User $id\", \"email\": \"user-$id@example.com\"}"
    done

echo "Creating the project $PROJECT ..."
api admin PUT "/projects/$PROJECT" '{"description": "Project for integration tests", "owners": ["maintainers"]}'
api admin POST "/projects/$PROJECT/access" "{\"add\": {\"refs/heads/*\": {\"permissions\": {\"push\":
  {\"rules\": {\"$(group_id maintainers)\": {\"action\": \"ALLOW\"}}}}}}}"

export GIT_AUTHOR_DATE='2026-01-01T12:00:00Z' GIT_COMMITTER_DATE='2026-01-01T12:00:00Z'
repo=$(mktemp -d)
cd "$repo"
git init --quiet --initial-branch=master
git config user.name 'Mary Maintainer'
git config user.email maintainer@example.com

printf '# Playground\n\nA project for integration tests.\n' > README.md
git add . && git commit --quiet -m 'Add a README'
printf 'package main\n\nfunc main() {\n\tprintln("Hello")\n}\n' > main.go
git add . && git commit --quiet -m 'Add the main program'
git tag -a v1.0.0 -m 'Version 1.0.0'
base=$(git rev-parse HEAD)
git push --quiet "http://maintainer:secret@localhost:8080/a/$PROJECT" HEAD:refs/heads/master HEAD:refs/heads/stable-1.0
git push --quiet "http://maintainer:secret@localhost:8080/a/$PROJECT" v1.0.0

git config user.name 'Carl Contributor'
git config user.email contributor@example.com

# push_change <number> <subject> <file> <content> [push options]
# The Change-Id ends with the number, so tests can refer to it.
push_change() {
  git checkout --quiet "$base"
  printf '%b' "$4" > "$3"
  git add . && git commit --quiet -m "$2" -m "Change-Id: $(change_id "$1")"
  git push --quiet "http://contributor:secret@localhost:8080/a/$PROJECT" "HEAD:refs/for/master${5:-}" 2> push.log \
    || { cat push.log; return 1; }
  rm push.log
}
change_id() { printf 'I%040d' "$1"; }
change() { printf '/changes/%s~master~%s' "$PROJECT" "$(change_id "$1")"; }

echo "Creating changes ..."
# 1: open, with two patch sets, votes and an inline comment
push_change 1 'Greet the user by name' main.go 'package main\n\nfunc main() {\n\tprintln("Hello Bob")\n}\n' '%topic=greeting,hashtag=feature'
push_change 1 'Greet the user by name' main.go 'package main\n\nfunc main() {\n\tprintln("Hello Alice")\n}\n' '%topic=greeting,hashtag=feature'
api ci-bot POST "$(change 1)/revisions/current/review" '{"message": "Build successful", "labels": {"Verified": 1}}'
api maintainer POST "$(change 1)/revisions/current/review" '{"message": "Almost there", "labels": {"Code-Review": 1},
  "comments": {"main.go": [{"line": 4, "message": "Can we read the name from the arguments?", "unresolved": true}]}}'
# 2: open, work in progress
push_change 2 'Add a license' LICENSE 'TODO\n' '%wip'
# 3: merged
push_change 3 'Describe how to start the program' README.md '# Playground\n\nStart it with "go run .".\n'
api maintainer POST "$(change 3)/revisions/current/review" '{"labels": {"Code-Review": 2}}'
api maintainer POST "$(change 3)/submit" '{}'
# 4: abandoned
push_change 4 'Rewrite it in Rust' main.rs 'fn main() {}\n'
api contributor POST "$(change 4)/abandon" '{"message": "Maybe later"}'
# 5: open, in conflict with change 3
push_change 5 'Describe the project in detail' README.md '# Playground\n\nThis text conflicts with change 3.\n'
