We love your input! We want to make contributing to this project as easy and transparent as possible, whether it's:

- Reporting a bug
- Discussing the current state of the code
- Submitting a fix
- Proposing new features
- Becoming a maintainer

Feel free to open [issue](https://github.com/sunny0826/kubecm/issues/new) and [pull requests](https://github.com/sunny0826/kubecm/pulls). Any feedback is highly appreciated!

## Contribution process

Pull requests are the best way to propose changes to the codebase. We actively welcome your pull requests:

1. Fork the repo and create your branch from `master`.
2. Set up the pinned toolchain with [mise](https://mise.jdx.dev/getting-started.html) (`mise trust && mise install`). See [CONTRIBUTING.md](https://github.com/sunny0826/kubecm/blob/master/CONTRIBUTING.md) for full instructions.
3. Add or update unit and E2E tests for your changes, and run local verification:
   - `mise exec -- make test`
   - `mise exec -- go test -race ./pkg/...`
   - `mise exec -- go mod tidy -diff`
   - `mise exec -- golangci-lint run ./...`
   - `mise exec -- make e2e-test`
4. If you changed commands, flags, or help text, run `mise exec -- make doc-gen` to update `docs/en-us/cli/`.
5. Ensure CI passes, complete the pull request template (including **AI disclosure**), and open your pull request.

## AI-assisted contributions

AI tools and coding agents are welcome when a human contributor takes full responsibility for the submission:

- **Follow `AGENTS.md`**: Coding agents should read [AGENTS.md](https://github.com/sunny0826/kubecm/blob/master/AGENTS.md) before changing code.
- **Disclose AI usage**: Fill in the **AI disclosure** section of the PR template on every pull request (name the exact tool and model, what it was used for, and whether a human reviewed every line). Write `None` if no AI was used.
- **Verify locally**: Report the exact commands you ran and the platform you tested on. Unverified or unreviewed AI-generated pull requests may be closed without review.

## Any contributions you make will be under the Software License

In short, when you submit code changes, your submissions are understood to be under the same [LICENSE](https://github.com/sunny0826/kubecm/blob/master/LICENSE) that covers the project. We use the Apache 2.0 license. Feel free to contact the maintainers if that's a concern.

## Report bugs
We use GitHub issues to track public bugs. Report a bug by [opening a new issue](https://github.com/sunny0826/kubecm/issues/new); it's that easy!

### Write bug reports with detail, background, and sample code

**Great Bug Reports** tend to have:

- A quick summary and/or background
- Steps to reproduce
    - Be specific!
    - Give sample code if you can.
- What you expected would happen
- What actually happens
- Notes (possibly including why you think this might be happening, or stuff you tried that didn't work)

People *love* thorough bug reports.

## License
By contributing, you agree that your contributions will be licensed under its [LICENSE](https://github.com/sunny0826/kubecm/blob/master/LICENSE).


## Star History 📈

[![Star History Chart](https://star-history.dera.page/svg?repos=sunny0826/kubecm&type=Date)](https://star-history.dera.page/#sunny0826/kubecm)

## Contributors ✨

Thanks goes to these wonderful people ([emoji key](https://allcontributors.org/docs/en/emoji-key)):

<!-- ALL-CONTRIBUTORS-LIST:START - Do not remove or modify this section -->
<!-- prettier-ignore-start -->
<!-- markdownlint-disable -->
<table>
  <tbody>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://guoxudong.io/"><img src="https://avatars.githubusercontent.com/u/24563928?v=4&size=100" width="100px" height="100px" alt="Xudong Guo"/><br /><sub><b>Xudong Guo</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=sunny0826" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=sunny0826" title="Documentation">📖</a> <a href="#maintenance-sunny0826" title="Maintenance">🚧</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/astraw99"><img src="https://avatars.githubusercontent.com/u/25424734?v=4&size=100" width="100px" height="100px" alt="Cheng Wang"/><br /><sub><b>Cheng Wang</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=astraw99" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://nolebase.ayaka.io/"><img src="https://avatars.githubusercontent.com/u/11081491?v=4&size=100" width="100px" height="100px" alt="Neko Ayaka"/><br /><sub><b>Neko Ayaka</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=nekomeowww" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/l1b0k"><img src="https://avatars.githubusercontent.com/u/4043362?v=4&size=100" width="100px" height="100px" alt="l1b0k"/><br /><sub><b>l1b0k</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=l1b0k" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://t.me/littlepoint"><img src="https://avatars.githubusercontent.com/u/7611700?v=4&size=100" width="100px" height="100px" alt="Zhizhen He"/><br /><sub><b>Zhizhen He</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=hezhizhen" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/futuretea"><img src="https://avatars.githubusercontent.com/u/15064560?v=4&size=100" width="100px" height="100px" alt="Hang Yu"/><br /><sub><b>Hang Yu</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=futuretea" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/dennislapchenko"><img src="https://avatars.githubusercontent.com/u/17194644?v=4&size=100" width="100px" height="100px" alt="dennislapchenko"/><br /><sub><b>dennislapchenko</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=dennislapchenko" title="Code">💻</a></td>
    </tr>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/cnfatal"><img src="https://avatars.githubusercontent.com/u/15731850?v=4&size=100" width="100px" height="100px" alt="cnfatal"/><br /><sub><b>cnfatal</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=cnfatal" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://se7enshare.netlify.app/"><img src="https://avatars.githubusercontent.com/u/40051120?v=4&size=100" width="100px" height="100px" alt="Se7en"/><br /><sub><b>Se7en</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=cr7258" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=cr7258" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/yardenshoham"><img src="https://avatars.githubusercontent.com/u/20454870?v=4&size=100" width="100px" height="100px" alt="Yarden Shoham"/><br /><sub><b>Yarden Shoham</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=yardenshoham" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=yardenshoham" title="Tests">⚠️</a> <a href="https://github.com/sunny0826/kubecm/commits?author=yardenshoham" title="Documentation">📖</a></td>
      <td align="center" valign="top" width="14.28%"><a href="http://vimsucks.com/"><img src="https://avatars.githubusercontent.com/u/21141423?v=4&size=100" width="100px" height="100px" alt="Vimsucks"/><br /><sub><b>Vimsucks</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=vimsucks" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://suzuki-shunsuke.github.io/profile/"><img src="https://avatars.githubusercontent.com/u/13323303?v=4&size=100" width="100px" height="100px" alt="Shunsuke Suzuki"/><br /><sub><b>Shunsuke Suzuki</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=suzuki-shunsuke" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://seanly.opsbox.cloud/"><img src="https://avatars.githubusercontent.com/u/232069?v=4&size=100" width="100px" height="100px" alt="YS Liu"/><br /><sub><b>YS Liu</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=seanly" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://guyzsarun.github.io/"><img src="https://avatars.githubusercontent.com/u/48861591?v=4&size=100" width="100px" height="100px" alt="Sarun Nuntaviriyakul"/><br /><sub><b>Sarun Nuntaviriyakul</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=guyzsarun" title="Code">💻</a></td>
    </tr>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/MaxAnderson95"><img src="https://avatars.githubusercontent.com/u/11574185?v=4&size=100" width="100px" height="100px" alt="Max Anderson"/><br /><sub><b>Max Anderson</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=MaxAnderson95" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://blog.fritschen.net/"><img src="https://avatars.githubusercontent.com/u/16899663?v=4&size=100" width="100px" height="100px" alt="Mario Fritschen"/><br /><sub><b>Mario Fritschen</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=Mario-F" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/jsfaint"><img src="https://avatars.githubusercontent.com/u/571829?v=4&size=100" width="100px" height="100px" alt="Jia Sui"/><br /><sub><b>Jia Sui</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=jsfaint" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/AdamRussak"><img src="https://avatars.githubusercontent.com/u/31593022?v=4&size=100" width="100px" height="100px" alt="AdamRussak"/><br /><sub><b>AdamRussak</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=AdamRussak" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="http://chenrui.dev"><img src="https://avatars.githubusercontent.com/u/1580956?v=4&size=100" width="100px" height="100px" alt="Rui Chen"/><br /><sub><b>Rui Chen</b></sub></a><br /><a href="#infra-chenrui333" title="Infrastructure (Hosting, Build-Tools, etc)">🚇</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/burmanm"><img src="https://avatars.githubusercontent.com/u/562574?v=4&size=100" width="100px" height="100px" alt="Michael Burman"/><br /><sub><b>Michael Burman</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/issues?q=author%3Aburmanm" title="Bug reports">🐛</a> <a href="https://github.com/sunny0826/kubecm/commits?author=burmanm" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/jkroepke"><img src="https://avatars.githubusercontent.com/u/1560587?v=4&size=100" width="100px" height="100px" alt="Jan-Otto Kröpke"/><br /><sub><b>Jan-Otto Kröpke</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=jkroepke" title="Code">💻</a></td>
    </tr>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="http://www.aiopsclub.com"><img src="https://avatars.githubusercontent.com/u/11087727?v=4&size=100" width="100px" height="100px" alt="yxxhero"/><br /><sub><b>yxxhero</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=yxxhero" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/mayooot"><img src="https://avatars.githubusercontent.com/u/85121496?v=4&size=100" width="100px" height="100px" alt="Harry Li"/><br /><sub><b>Harry Li</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=mayooot" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=mayooot" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://poneding.com"><img src="https://avatars.githubusercontent.com/u/33922888?v=4&size=100" width="100px" height="100px" alt="Pone Ding"/><br /><sub><b>Pone Ding</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=poneding" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/xiaoshanyangcode"><img src="https://avatars.githubusercontent.com/u/133758630?v=4&size=100" width="100px" height="100px" alt="小山羊创作"/><br /><sub><b>小山羊创作</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=xiaoshanyangcode" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/sk31337"><img src="https://avatars.githubusercontent.com/u/5519671?v=4&size=100" width="100px" height="100px" alt="Steffen"/><br /><sub><b>Steffen</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=sk31337" title="Code">💻</a></td>
      <td align="center" valign="top" width="14.28%"><a href="http://kamorion.com"><img src="https://avatars.githubusercontent.com/u/1411277?v=4&size=100" width="100px" height="100px" alt="Jean EYMERIT"/><br /><sub><b>Jean EYMERIT</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=clark42" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=clark42" title="Documentation">📖</a> <a href="https://github.com/sunny0826/kubecm/commits?author=clark42" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://portfolio.neajmorshad.workers.dev/"><img src="https://avatars.githubusercontent.com/u/45729617?v=4&size=100" width="100px" height="100px" alt="Neaj Morshad"/><br /><sub><b>Neaj Morshad</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=Neaj-Morshad-101" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=Neaj-Morshad-101" title="Tests">⚠️</a></td>
    </tr>
    <tr>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/baimocn"><img src="https://avatars.githubusercontent.com/u/268815273?v=4&size=100" width="100px" height="100px" alt="baimo"/><br /><sub><b>baimo</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=baimocn" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=baimocn" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/firefly293"><img src="https://avatars.githubusercontent.com/u/63930363?v=4&size=100" width="100px" height="100px" alt="firefly293"/><br /><sub><b>firefly293</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=firefly293" title="Documentation">📖</a> <a href="https://github.com/sunny0826/kubecm/commits?author=firefly293" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://claniel.me/"><img src="https://avatars.githubusercontent.com/u/63687337?v=4&size=100" width="100px" height="100px" alt="Claniel"/><br /><sub><b>Claniel</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=Claniel" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=Claniel" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://chinmayshringi.web.app/"><img src="https://avatars.githubusercontent.com/u/31031919?v=4&size=100" width="100px" height="100px" alt="Chinmay Shringi"/><br /><sub><b>Chinmay Shringi</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=ChinmayShringi" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=ChinmayShringi" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://github.com/lukmannurh"><img src="https://avatars.githubusercontent.com/u/93761538?v=4&size=100" width="100px" height="100px" alt="Lukman Nur Hakim"/><br /><sub><b>Lukman Nur Hakim</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=lukmannurh" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=lukmannurh" title="Tests">⚠️</a></td>
      <td align="center" valign="top" width="14.28%"><a href="https://www.getava.xyz"><img src="https://avatars.githubusercontent.com/u/95926324?v=4&size=100" width="100px" height="100px" alt="Kamal"/><br /><sub><b>Kamal</b></sub></a><br /><a href="https://github.com/sunny0826/kubecm/commits?author=kamalbuilds" title="Code">💻</a> <a href="https://github.com/sunny0826/kubecm/commits?author=kamalbuilds" title="Tests">⚠️</a></td>
    </tr>
  </tbody>
  <tfoot>
    <tr>
      <td align="center" size="13px" colspan="7">
        <img src="https://raw.githubusercontent.com/all-contributors/all-contributors-cli/1b8533af435da9854653492b1327a23a4dbd0a10/assets/logo-small.svg">
          <a href="https://all-contributors.js.org/docs/en/bot/usage">Add your contributions</a>
        </img>
      </td>
    </tr>
  </tfoot>
</table>

<!-- markdownlint-restore -->
<!-- prettier-ignore-end -->

<!-- ALL-CONTRIBUTORS-LIST:END -->