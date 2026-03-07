# swoosh

A terminal-based user interface (TUI) for managing and switching between your cloud workspaces and profiles. Currently tailored for AWS, with plans to support other cloud providers in the future.

## Features

- **Interactive Profile Selection**: Navigate your AWS profiles using a sleek TUI.
- **MFA Support**: Automatically prompts for and assumes MFA session tokens.
- **Profile Management**: Add new profiles or edit existing ones directly from the terminal.
- **AWS SSO Support**: Seamlessly parses and manages AWS IAM Identity Center (SSO) credentials.
- **Secure Sub-shells**: Spawns a clean sub-shell with your selected `AWS_PROFILE` securely exported.

## Installation

### From Source
Ensure you have [Go](https://go.dev/) installed.

```bash
git clone https://github.com/govind/swoosh.git
cd swoosh
make build
./bin/swoosh
```

## Usage

Simply run the compiled binary:

```bash
swoosh
```

### Controls
- `↑ / ↓` or `k / j`: Navigate profiles
- `Enter`: Select profile and spawn a shell with the environment configured
- `e`: Edit the highlighted profile
- `q` or `Ctrl+C`: Quit

### Adding a Profile
Scroll to the bottom of the list and hit `Enter` on `+ Add New Profile`. You can enter standard IAM/MFA credentials or AWS SSO configuration details.

## Roadmap
- [x] AWS IAM and MFA support
- [x] AWS SSO profile support
- [x] In-app profile editing
- [ ] Multi-cloud support (GCP, Azure)
- [ ] Cross-platform package management (Homebrew, APT)

## Contributing
1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License
MIT License
