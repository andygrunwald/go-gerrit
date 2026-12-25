#!/usr/bin/env bash
#
# Entrypoint of the Gerrit container: creates a new Gerrit site, imports the
# real reviews, starts Gerrit and adds our own test data.

set -euo pipefail

SITE=/var/gerrit
IMPORT="$SITE/git/webhooks.git"

/entrypoint.sh init

echo "Importing the reviews of the webhooks project ..."
git clone --quiet --mirror /integration/data/webhooks.bundle "$IMPORT"

# Gerrit ignores reviews from servers with a different ID, so we take over the ID of the original server.
# It is part of the author of every review entry: "Gerrit User 1000 <1000@server-id>"
meta=$(git -C "$IMPORT" for-each-ref --count=1 --format='%(refname)' 'refs/changes/*/*/meta')
git config -f "$SITE/etc/gerrit.config" gerrit.serverId "$(git -C "$IMPORT" log -1 --format=%ae "$meta" | cut -d@ -f2)"

# The imported reviews contain "Verified" votes. Gerrit only indexes them if the label exists.
config=$(mktemp -d)
git clone --quiet "$SITE/git/All-Projects.git" "$config"
git -C "$config" fetch --quiet origin refs/meta/config
git -C "$config" checkout --quiet FETCH_HEAD
cat >> "$config/project.config" <<'EOF'
[label "Verified"]
	function = NoBlock
	defaultValue = 0
	value = -1 Fails
	value = 0 No score
	value = +1 Verified
	copyCondition = changekind:NO_CODE_CHANGE
EOF
git -C "$config" -c user.name=Administrator -c user.email=admin@example.com commit --quiet -a -m "Add the Verified label"
git -C "$config" push --quiet origin HEAD:refs/meta/config

java --add-opens java.base/java.net=ALL-UNNAMED --add-opens java.base/java.lang.invoke=ALL-UNNAMED \
  -jar "$SITE/bin/gerrit.war" reindex -d "$SITE"

"$SITE/bin/gerrit.sh" run &

# If this fails, the container stops and "make gerrit-up" reports an error.
/integration/gerrit/create-test-data.sh
touch /tmp/test-data-ready
echo "Gerrit is ready"
wait
