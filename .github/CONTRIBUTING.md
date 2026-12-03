# Contributing to QuickPay QR

Thank you for your interest in contributing! This document provides guidelines and instructions for contributing to QuickPay QR.

## 🎯 Ways to Contribute

- 🐛 **Report Bugs** - File detailed bug reports with reproduction steps
- ✨ **Suggest Features** - Propose new features via GitHub Issues
- 📝 **Improve Documentation** - Fix typos, add examples, clarify instructions
- 🔧 **Submit Code** - Fix bugs or implement features
- 🧪 **Write Tests** - Add test coverage for core logic and UI
- 🌍 **Translate** - Help translate the app to other languages
- 🎨 **Design** - Improve icons, UI/UX, or create promotional materials

## 🚀 Getting Started

### 1. Fork and Clone

```bash
# Fork the repo on GitHub, then:
git clone https://github.com/YOUR_USERNAME/quick-pay.git
cd quick-pay
```

### 2. Set Up Development Environment

**Install Dependencies:**
```bash
# Node.js dependencies
cd app
npm install

# Go dependencies (from project root)
cd ..
go mod download
```

**Build the Go Core:**
```bash
# Web (WASM)
powershell -File scripts/build-wasm.ps1   # Windows
# OR
bash scripts/build-wasm.sh                # macOS/Linux

# Android/iOS (optional, only if testing native)
powershell -File scripts/build-mobile-core.ps1  # Windows
bash scripts/build-mobile-core.sh                # macOS/Linux
```

### 3. Run Development Server

```bash
cd app
npx expo start

# Press 'w' for web
# Press 'a' for Android (needs emulator or device)
```

### 4. Make Your Changes

- Create a feature branch: `git checkout -b feature/your-feature-name`
- Write code following our [style guide](#code-style)
- Add tests for new functionality
- Update documentation if needed

### 5. Test Your Changes

```bash
# Run Go tests
go test ./core/...

# Run TypeScript type checks
cd app
npx tsc --noEmit

# Test manually on target platforms
npx expo start --web          # Web
npx expo run:android           # Android
```

### 6. Submit a Pull Request

```bash
git add .
git commit -m "feat: add awesome feature"
git push origin feature/your-feature-name
```

Then open a Pull Request on GitHub with:
- Clear title describing the change
- Detailed description of what and why
- Screenshots/recordings for UI changes
- Link to related issues

## 📋 Pull Request Guidelines

### PR Checklist

- [ ] Code follows project style guidelines
- [ ] Tests added for new functionality
- [ ] All tests pass (`go test ./...` and `npx tsc --noEmit`)
- [ ] Documentation updated (if applicable)
- [ ] Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/)
- [ ] No breaking changes (or clearly documented)
- [ ] Screenshots included for UI changes

### Commit Message Format

We use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

**Types:**
- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation only
- `style:` - Code style/formatting
- `refactor:` - Code restructuring
- `test:` - Adding tests
- `chore:` - Maintenance tasks

**Examples:**
```
feat(upload): add image upload from gallery
fix(scan): handle QR decode errors gracefully
docs(readme): update installation instructions
```

## 🎨 Code Style

### TypeScript/JavaScript

- Use TypeScript for all new files
- Follow existing formatting (2-space indentation)
- Use functional components and hooks
- Prefer `const` over `let`, avoid `var`
- Add JSDoc comments for exported functions

```typescript
// Good
interface Props {
  core: Core;
  onSave: (doc: Doc) => void;
}

export function SetupScreen({ core, onSave }: Props) {
  const [mode, setMode] = useState<'scan' | 'upload'>('scan');
  // ...
}

// Avoid
export function SetupScreen(props) {
  var mode = 'scan';
  // ...
}
```

### Go

- Run `go fmt` before committing
- Follow [Effective Go](https://golang.org/doc/effective_go)
- Write table-driven tests
- Document exported functions and types

```go
// Good
// ParseQR validates a payload and returns structured data.
func ParseQR(payload string) (Parsed, error) {
	// ...
}

// Test
func TestParseQR(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    Parsed
		wantErr bool
	}{
		{"valid UPI", "upi://pay?pa=test@bank", Parsed{Kind: "upi"}, false},
		// ...
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseQR(tt.payload)
			// ...
		})
	}
}
```

## 🏗️ Project Structure

```
quick-pay/
├── core/                   # Go business logic
│   ├── bridge/            # String API for cross-platform
│   ├── upi/               # UPI parser and validator
│   ├── qrimg/             # QR decoder from images
│   ├── presets/           # Profile management
│   └── vault/             # Encryption (AES-256-GCM)
├── cmd/
│   ├── wasm/              # Web WASM build
│   └── api/               # Optional sync server
├── app/                   # Expo/React Native UI
│   ├── src/
│   │   ├── screens/       # Main UI screens
│   │   ├── components/    # Reusable components
│   │   ├── core/          # Core bridge (TS interface)
│   │   └── hooks/         # Custom React hooks
│   ├── modules/           # Local native modules
│   └── plugins/           # Config plugins
├── docs/                  # Technical documentation
└── scripts/               # Build scripts

```

## 🧪 Testing Guidelines

### Go Tests

- Place tests next to the code: `upi.go` → `upi_test.go`
- Use table-driven tests for multiple cases
- Aim for >80% coverage on core logic
- Test error cases explicitly

### TypeScript Tests

- Coming soon: Jest + React Native Testing Library
- For now, manually test on web and Android
- Typecheck with `npx tsc --noEmit`

### Manual Testing Checklist

For UI changes:
- [ ] Test on web (Chrome, Firefox, Safari)
- [ ] Test on Android emulator
- [ ] Test on Android device (if available)
- [ ] Test light and dark modes
- [ ] Test with different screen sizes
- [ ] Test with large font sizes (accessibility)

## 🐛 Reporting Bugs

**Before submitting:**
1. Check existing issues to avoid duplicates
2. Try reproducing on the latest version
3. Test on web and Android if possible

**Bug Report Template:**

```markdown
**Describe the bug**
A clear description of what's wrong.

**To Reproduce**
Steps to reproduce:
1. Go to '...'
2. Click on '...'
3. See error

**Expected behavior**
What should happen instead.

**Screenshots**
If applicable, add screenshots.

**Environment:**
- Platform: [Web/Android/iOS]
- OS: [e.g., Windows 11, Android 13]
- App Version: [e.g., 1.0.0]
- Browser (if web): [e.g., Chrome 120]

**Additional context**
Any other relevant information.
```

## 💡 Feature Requests

**Feature Request Template:**

```markdown
**Problem Statement**
Describe the problem or use case.

**Proposed Solution**
How would you solve it?

**Alternatives Considered**
Other approaches you've thought about.

**Additional Context**
Mockups, examples, or references.
```

## 📦 Release Process

(For maintainers)

1. Update `CHANGELOG.md` with new features and fixes
2. Bump version in `app/app.json` and `app/package.json`
3. Build release APK: `cd app/android && ./gradlew assembleRelease`
4. Create GitHub release with:
   - Tag: `v1.x.x`
   - Title: Version number
   - Description: Changelog excerpt
   - Attach: Release APK
5. Update web deployment: `cd app && npx expo export --platform web`

## 🤝 Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them learn
- Focus on constructive feedback
- Respect differing opinions
- Report unacceptable behavior to [maintainers@quickpay.example.com]

## ❓ Questions?

- **General Questions:** [GitHub Discussions](https://github.com/YOUR_USERNAME/quick-pay/discussions)
- **Bug Reports:** [GitHub Issues](https://github.com/YOUR_USERNAME/quick-pay/issues)
- **Security Issues:** security@quickpay.example.com (private)

## 📜 License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

**Thank you for contributing to QuickPay QR! 🎉**
