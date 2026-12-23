<p align="center">
  <img height="125" alt="Fiber Skills" src="https://raw.githubusercontent.com/gofiber/skills/main/.github/logo-dark.svg#gh-dark-mode-only" />
  <img height="125" alt="Fiber Skills" src="https://raw.githubusercontent.com/gofiber/skills/main/.github/logo.svg#gh-light-mode-only" />
</p>

Agent skills for [Fiber](https://github.com/gofiber/fiber): guidance that coding agents load while they work on a Fiber v3 application, so that they use the current API instead of v2 or Express patterns.

## Installation

Claude Code:

```bash
claude plugin marketplace add gofiber/skills
claude plugin install fiber@fiber
```

Codex:

```bash
codex plugin marketplace add gofiber/skills
codex plugin add fiber@fiber
```

Other agents can read the files in [`plugins/fiber/skills/`](plugins/fiber/skills/) directly.

## Skills

| Skill | Covers |
| --- | --- |
| [fiber-app-routing](plugins/fiber/skills/fiber-app-routing/SKILL.md) | Creating an app, routes, parameters, constraints, groups, static files and `app.Test` |
| [fiber-middleware](plugins/fiber/skills/fiber-middleware/SKILL.md) | Writing middleware, the built-in packages, reading their data and running behind a proxy |
| [fiber-context](plugins/fiber/skills/fiber-context/SKILL.md) | Reading requests, writing responses, `context.Context`, binding and validation |
| [fiber-v2-migration](plugins/fiber/skills/fiber-v2-migration/SKILL.md) | Migrating from v2, by hand or with the Fiber CLI |

## Contributing

- Write skills against the latest Fiber release and link to [docs.gofiber.io](https://docs.gofiber.io) for details rather than copying it.
- CI type-checks every Go example against the Fiber release in `tests/go.mod`. A snippet may leave out imports and names the reader supplies.
- When you change a skill, bump `version` in both `plugin.json` files.
- When a change in Fiber, contrib or storage makes a skill wrong, please open an issue or a pull request here.

The [contributing guide](https://github.com/gofiber/.github/blob/main/CONTRIBUTING.md) of the organization applies as well.

<!-- skip-docs -->
## ☕ Supporters

Fiber is an open-source project that runs on donations to pay the bills, e.g., our domain name, hosting, and serverless infrastructure. If you want to support Fiber, please become a [GitHub Sponsor](https://github.com/sponsors/gofiber).

<p align="center">
  <a href="https://www.coderabbit.ai/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://www.coderabbit.ai/images/logo-dark.svg">
      <img width="280" height="52" alt="CodeRabbit" src="https://www.coderabbit.ai/images/logo-orange.svg">
    </picture>
  </a>
</p>
<p align="center">
  <a href="https://blacksmith.sh/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme">
    <img width="280" height="96" alt="Blacksmith" src="https://raw.githubusercontent.com/gofiber/.github/main/assets/sponsors/blacksmith.png">
  </a>
</p>
<p align="center">
  <sub><b>Tool Sponsors</b> - supporting Fiber with free IDE licenses and AI credits</sub>
</p>
<p align="center">
  <a href="https://www.jetbrains.com/?from=gofiber" title="JetBrains - IDE licenses"><img width="36" height="36" alt="JetBrains" src="https://github.com/JetBrains.png?size=72"></a>
  &nbsp;
  <a href="https://openai.com/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme" title="OpenAI - AI credits"><img width="36" height="36" alt="OpenAI" src="https://github.com/openai.png?size=72"></a>
  &nbsp;
  <a href="https://www.anthropic.com/?utm_source=gofiber&utm_medium=sponsor&utm_content=readme" title="Anthropic - AI credits"><img width="36" height="36" alt="Anthropic" src="https://github.com/anthropics.png?size=72"></a>
</p>

<!-- sponsors -->

### 📅 Monthly Sponsors

<table>
<tr><td valign="top"><strong>🔥 Fiber Guardian</strong></td><td><a href="https://www.coderabbit.ai/?utm_source=cr_org&amp;utm_medium=github" title="@coderabbitai"><img src="https://github.com/coderabbitai.png" width="50" alt="@coderabbitai" /></a></td></tr>
<tr><td valign="top"><strong>☕ Fiber Supporter</strong></td><td><a href="https://ndole.studio" title="@NdoleStudio"><img src="https://github.com/NdoleStudio.png" width="34" alt="@NdoleStudio" /></a></td></tr>
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://www.kamaslau.com/works?utm_source=github&amp;utm_medium=profile&amp;utm_campaign=always-on" title="@kamaslau"><img src="https://github.com/kamaslau.png" width="32" alt="@kamaslau" /></a></td></tr>
</table>

### 🎁 One-time Sponsors

<table>
<tr><td valign="top"><strong>🪴 Fiber Friend</strong></td><td><a href="https://github.com/Gl1tchedPixzl" title="@Gl1tchedPixzl"><img src="https://github.com/Gl1tchedPixzl.png" width="26" alt="@Gl1tchedPixzl" /></a></td></tr>
</table>
<!-- sponsors -->
<!-- skip-docs -->

## License

MIT licensed. See the LICENSE file for details.
