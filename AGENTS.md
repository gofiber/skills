# Agent guide

- Write skills against the latest Fiber release, not `main`, and check every claim in the source or in the [docs](https://docs.gofiber.io).
- When skills or manifests change, bump `version` in `plugins/fiber/.claude-plugin/plugin.json` and `plugins/fiber/.codex-plugin/plugin.json` to the same value.
- Before you finish, run:

```bash
python3 .github/scripts/validate-skills.py # requires PyYAML
(cd tests && go test ./...)
```
