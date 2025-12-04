# Mver: A Comprehensive Versioning System (Mirai/Multi Ver)

**Version 1.0.0 | Final Specification**

---

## Executive Summary

Mver is a maximalist versioning system that captures complete release metadata while providing contextual presentation for different stakeholders. It combines the temporal awareness of CalVer, the semantic guarantees of SemVer, the identity of named versions, and the traceability of git commits into a single unified format.

**Core Principle:** *Capture everything, present contextually.*

---

## 1. Philosophy & Design Goals

### The Multi-Stakeholder Problem

Different audiences need different information from a version string:

- **Marketing/Users** → Freshness and memorable identity
- **Developers** → API compatibility and semantic guarantees
- **Operations/Support** → Configuration variants and exact code state
- **QA/Testing** → Stability indicators and release candidates

Mver addresses this by encoding all information in a structured format while providing **presentation layers** that show only relevant data to each audience.

### Key Innovations

1. **Epoch Identity (HUMAN)** - Named versions create compatibility boundaries
2. **Temporal Context (YYYY.MM)** - Calendar dating shows release freshness
3. **Semantic Guarantees (MAJOR.MINOR.PATCH)** - Clear upgrade impact signals
4. **Stability Indicators (PRERELEASE)** - Explicit production readiness
5. **Configuration Variants (TRACK)** - Support for A/B testing and feature flags
6. **Source Truth (HASH)** - Complete traceability to exact code state

---

## 2. Format Specification

### Full String Structure

```
YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH
```

### Component Breakdown

| Component | Type | Example | Length | Purpose |
|-----------|------|---------|--------|---------|
| **YYYY.MM** | Calendar | `2025.01` | 7 chars | Release timestamp |
| **HUMAN** | Identifier | `frostbite` | 3-16 chars | Version epoch/identity |
| **MAJOR** | Integer | `1` | Variable | Breaking changes |
| **MINOR** | Integer | `4` | Variable | New features |
| **PATCH** | Integer | `2` | Variable | Bug fixes |
| **PRERELEASE** | Keyword | `stable` | Variable | Stability level |
| **TRACK** | Identifier | `main` | 3-32 chars | Configuration variant |
| **HASH** | Hex | `a1b2c3d` | 7 chars | Git commit SHA |

### Visual Example

```
2025.01-frostbite-1.4.2-stable-main+a1b2c3d
   │       │       │ │ │    │      │     │
   │       │       │ │ │    │      │     └─ Git commit (exact source)
   │       │       │ │ │    │      └─────── Configuration variant
   │       │       │ │ │    └────────────── Stability indicator
   │       │       │ │ └─────────────────── Patch version
   │       │       │ └───────────────────── Minor version
   │       │       └─────────────────────── Major version
   │       └─────────────────────────────── Named epoch
   └─────────────────────────────────────── Release date
```

---

## 3. Component Specifications

### 3.1 YYYY.MM (Calendar Date)

**Purpose:** Timestamp indicating when this version was released.

#### Format Rules
- **Year:** 4 digits (e.g., `2025`)
- **Month:** 2 digits, zero-padded (`01`-`12`)
- **Separator:** Period (`.`)

#### Behavior
- Reflects the **actual release date** of this specific version
- Updates only when software is actually released
- A hotfix released in January for a December version becomes `2025.01.X`
- Represents the "release window," not the build compilation date

#### Philosophy
The calendar component is **independent** of semantic version progression. It simply timestamps each release.

#### Examples
```
✅ 2025.01    (January 2025)
✅ 2025.12    (December 2025)
❌ 2025.1     (must be zero-padded)
❌ 25.01      (year must be 4 digits)
```

---

### 3.2 HUMAN (Version Epoch)

**Purpose:** Memorable identifier creating a compatibility namespace boundary.

#### Format Rules
- **Case:** lowercase only
- **Style:** snake_case
- **Length:** 3-16 characters
- **Pattern:** `[a-z][a-z0-9_]*[a-z0-9]`
- **MUST** start with a letter
- **MUST** end with a letter or digit
- **CANNOT** have consecutive underscores
- **MUST** be unique within your project

#### The Reset Rule
When HUMAN changes, `MAJOR.MINOR.PATCH` **MUST** reset to `0.0.1`

**Implication:** Different HUMAN values represent incompatible product lines or eras.

#### When to Change
- Major architectural rewrite (e.g., language migration)
- Significant conceptual shift in product direction
- Complete feature set overhaul
- New game season/campaign (for games)
- API redesign that breaks all previous contracts

#### Number Usage Guidelines
- ✅ **Allowed:** When semantically meaningful
  - `combat_system_2` (second combat system)
  - `protocol_http3` (HTTP/3 protocol)
  - `engine_v8` (V8 engine reference)
- ❌ **Forbidden:** When indicating version/release
  - `release_123`, `build_456`, `version_3`, `update_2024`
- **Rule of Thumb:** If the number would increment with every release, it's forbidden

#### Forbidden Patterns
- **Version-like:** `v1`, `ver2`, `version_3`, `update_4`, `patch_5`
- **Date-like:** `jan2025`, `q1_2025`, `spring_2025`, `2025_release`
- **Release-like:** `release_123`, `build_456`, `version_789`

#### Reserved Words
Cannot use these (see full list in Section 8):
- `stable`, `alpha`, `beta`, `rc`, `rc1`-`rc127`
- `main`
- `dev`, `prod`, `test`, `release`, `master`, `default`, `trunk`
- any **TRACK** word, or any **PRERELEASE** word, they should never be the same

#### Valid Examples
```
✅ frostbite
✅ winter_storm
✅ nexus_core
✅ dark_horizon_2      (if "2" is semantic)
✅ spring_awakening
```

#### Invalid Examples
```
❌ v1                  (version-like)
❌ 2024_release        (date-like)
❌ alpha               (reserved word)
❌ _frostbite          (starts with underscore)
❌ frostbite_          (ends with underscore)
❌ frost__bite         (consecutive underscores)
❌ fb                  (too short)
```

---

### 3.3 MAJOR.MINOR.PATCH (Semantic Version)

**Purpose:** Semantic versioning within a HUMAN epoch, indicating upgrade impact.

#### Format
Three non-negative integers separated by periods.

#### Initial Version
- New HUMAN version starts at: `0.0.1`
- Pre-1.0 indicates development/instability (following SemVer convention)
- First stable major release: `1.0.0`

#### Increment Rules (Based on Data Compatibility)

**PATCH (Safe Rollback)**
- **When:** Bug fixes only, no new functionality
- **Guarantee:** Can update to `1.0.1` and rollback to `1.0.0` without data corruption
- **Changes:**
  - Internal bug fixes
  - Performance improvements
  - Documentation updates
  - Non-breaking security patches
- **Resets:** Nothing

**MINOR (Forward Roll)**
- **When:** New features added (backward-compatible)
- **Guarantee:** `1.0.0` data works in `1.1.0`
- **Risk:** Reverting from `1.1.0` to `1.0.0` may lose new feature data, but won't crash
- **Changes:**
  - New features (backward-compatible)
  - Feature enhancements
  - Non-breaking API additions
  - Deprecation warnings (not removal)
- **Resets:** PATCH to 0

**MAJOR (Breaking/Migration)**
- **When:** Breaking changes to public API or data structures
- **Risk:** Requires migration scripts; one-way data conversion may be needed
- **Changes:**
  - Breaking API changes
  - Feature removal
  - Changes requiring user action
  - Backward-incompatible modifications
- **Resets:** MINOR.PATCH to 0.0

#### Security Vulnerabilities
- **Backward-compatible fix:** Increment PATCH
- **Breaking fix required:** Increment MAJOR
- Always document in release notes

#### Independence from Calendar
The semantic version progresses **continuously** regardless of calendar changes:

```
2024.11-winter_storm-1.0.0-stable-main+abc123
2024.12-winter_storm-1.1.0-stable-main+def456
2025.01-winter_storm-1.1.1-stable-main+ghi789   ← Calendar changed, semver continues
2025.02-winter_storm-1.2.0-stable-main+jkl012
2025.05-winter_storm-2.0.0-stable-main+mno345
```

---

### 3.4 PRERELEASE (Stability Indicator)

**Purpose:** Explicit indication of version stability and production readiness.

#### Requirements
- **Required:** Yes, always present
- **Case:** lowercase only

#### Valid Values
- `stable` - Production-ready, fully tested
- `alpha` - Early development, expect instability
- `beta` - Feature-complete, testing phase
- `rc1`, `rc2`, ..., `rc127` - Release candidates

#### Format Pattern
```regex
(stable|alpha|beta|rc[1-9]|rc[1-9][0-9]|rc1[0-1][0-9]|rc12[0-7])
```

#### Ordering (Least to Most Stable)
```
alpha < beta < rc1 < rc2 < ... < rc127 < stable
```

#### Rules
- **CANNOT** be used as HUMAN or TRACK name
- RC numbering **MUST** be sequential (no skipping)
- **CANNOT** use `rc0` (start at rc1)
- Range: `rc1` to `rc127`
- CANNOT BE any **TRACK** word, or any **PRERELEASE** word, they should never be the same.

#### UI Color Coding Recommendation
- `stable` → **Green** (or hidden in simplified displays)
- `rc*` → **Orange** (caution: nearly ready)
- `beta` → **Yellow** (testing phase)
- `alpha` → **Red** (unstable: development)

#### Examples
```
✅ stable
✅ alpha
✅ beta
✅ rc1
✅ rc127
❌ rc0         (must start at rc1)
❌ rc128       (exceeds limit)
❌ gamma       (not a valid prerelease type)
❌ delta       (not a valid prerelease type)
```

---

### 3.5 TRACK (Configuration Variant)

**Purpose:** Identifies feature variant, A/B test branch, or canonical release track.

#### Requirements
- **Required:** Yes, always present
- **Case:** lowercase only
- **Style:** snake_case

#### Format Rules
- **Length:** 3-32 characters
- **Pattern:** `[a-z][a-z0-9_]*[a-z0-9]`
- **MUST** start with a letter
- **MUST** end with a letter or digit
- **CANNOT** have consecutive underscores
- **NO** hyphens allowed (use underscores only)

#### Standard Value
- `main` - The canonical release track

#### Custom Values
- Feature variant names for A/B testing
- Must be descriptive (not generic like `test1`)
- Examples: `new_ui`, `experimental_combat`, `performance_optimized`

#### Rules
- **CANNOT** duplicate HUMAN name
- **CANNOT** duplicate PRERELEASE value
- **CANNOT** be a reserved word
- Same version can exist on multiple TRACKs simultaneously
- Two tracks can share the same HASH but have different compiled feature flags

#### Usage Scenarios
1. **A/B Testing:** Compare different implementations
   ```
   2025.05-frostbite-1.4.0-stable-main+abc123           (control)
   2025.05-frostbite-1.4.0-stable-new_ui+abc123         (variant A)
   2025.05-frostbite-1.4.0-stable-old_algo+abc123       (variant B)
   ```

2. **Feature Development:** Experimental branches
   ```
   2025.05-frostbite-2.0.0-alpha-multiplayer+def456
   2025.06-frostbite-2.0.0-stable-main+ghi789           (merged)
   ```

3. **Configuration Variants:** Different build flags
   ```
   2025.05-frostbite-1.0.0-stable-main+jkl012           (standard)
   2025.05-frostbite-1.0.0-stable-optimized+jkl012     (performance)
   ```

#### Library Import Constraint
Developers **cannot** depend on a specific TRACK in dependency managers. They depend on the API contract (HUMAN:MAJOR.MINOR.PATCH). The TRACK is implicit as `main` unless manually overridden in build tools.

#### Valid Examples
```
✅ main
✅ new_ui
✅ experimental_combat
✅ performance_test
✅ mobile_optimized
```

#### Invalid Examples
```
❌ new-ui              (hyphen not allowed)
❌ alpha               (reserved PRERELEASE value)
❌ stable              (reserved PRERELEASE value)
❌ test1               (too generic)
❌ _experimental       (starts with underscore)
❌ test__branch        (consecutive underscores)
```

---

### 3.6 HASH (Git Commit)

**Purpose:** Unique identifier for exact source code state, providing complete traceability.

#### Format Rules
- **Length:** 7 hexadecimal characters
- **Pattern:** `[a-f0-9]{7}`
- **Case:** lowercase only
- **Prefix:** Plus sign (`+`)

#### Generation
```bash
git rev-parse --short=7 HEAD
```

#### Behavior
- Automatically generated from git commit
- **NOT** used for version ordering/comparison
- Used for identification and traceability only
- If two versions have different HASHes, they are definitively different builds

#### The "Truth" Principle
The HASH is the ultimate source of truth. Regardless of what the rest of the version string says, different HASHes mean different code.

#### Examples
```
✅ +abc1234
✅ +7a3f2c9
✅ +0000000    (valid, though unusual)
❌ +ABC1234    (must be lowercase)
❌ +abc        (too short, must be 7)
❌ +abc12345   (too long, must be 7)
❌ +xyz1234    (invalid hex characters)
```

---

## 4. Presentation Layers (Contextual Display)

**Critical Principle:** Never show the full version string unless necessary. Present only relevant information to each audience.

### 4.1 The "Storefront" String

**Target Audience:** Marketing, potential customers, uninitiated users
**Goal:** Communicate freshness and product identity
**Philosophy:** ZenVer - minimal, memorable

#### Format Options

**Option A: Freshness-Focused**
```
HUMAN (Month 'YY)
```
Example: **"Frostbite (Jan '25)"**

**Option B: Identity-Focused**
```
HUMAN vMAJOR
```
Example: **"Frostbite v2"**

#### When to Use
- Product listings
- Marketing materials
- App store descriptions
- Social media announcements
- Download pages

---

### 4.2 The "Launcher" String

**Target Audience:** Active users about to update
**Goal:** Communicate migration effort and impact
**Philosophy:** EffVer - effort-based versioning

#### Format
```
HUMAN MAJOR.MINOR → NEW_MAJOR.NEW_MINOR
```

#### UI Requirements

Display migration warnings based on version jump:

**MAJOR Change:**
```
⚠️ Major Update - Settings May Reset
Frostbite 1.x → 2.0
```

**MINOR Change:**
```
ℹ️ New Features Available
Frostbite 1.3 → 1.4
```

**PATCH Change:**
```
✅ Bug Fixes and Improvements
Frostbite 1.4.2 → 1.4.3
```

#### When to Use
- Update notifications
- Launcher screens
- In-app update prompts
- Auto-update confirmations

---

### 4.3 The "Library Import" String

**Target Audience:** Developers, dependency managers
**Goal:** Technical resolution and API contract
**Philosophy:** Epoch SemVer

#### Format
```
HUMAN:MAJOR.MINOR.PATCH
```

#### Examples
```javascript
// package.json
"dependencies": {
  "frostbite": "1.4.2"
}
```

```gradle
// build.gradle
implementation 'com.example:frostbite:1.4.2'
```

```python
# requirements.txt
frostbite==1.4.2
```

#### Constraints
- Developers **cannot** depend on specific TRACK or YYYY.MM
- They depend on the API contract (HUMAN:SEMVER)
- TRACK is implicitly `main` unless manually overridden

#### When to Use
- Package managers
- Dependency declarations
- API documentation
- SDK downloads

---

### 4.4 The "About Screen" String

**Target Audience:** Support, bug reports, DevOps
**Goal:** Total traceability
**Philosophy:** Complete transparency

#### Format
```
Full Mver String
```

#### UI Requirements
- Display complete string: `YYYY.MM-HUMAN-M.M.P-PRE-TRACK+HASH`
- **Must** be click-to-copy enabled
- Include color coding for PRERELEASE status
- Optionally show component breakdown on hover

#### Example Display
```
┌─────────────────────────────────────────────────┐
│ Version Information                              │
├─────────────────────────────────────────────────┤
│ 2025.01-frostbite-1.4.2-stable-main+a1b2c3d     │
│ [Click to copy]                                  │
│                                                  │
│ Released: January 2025                           │
│ Epoch: Frostbite                                 │
│ Version: 1.4.2 (stable)                          │
│ Track: main                                      │
│ Commit: a1b2c3d                                  │
└─────────────────────────────────────────────────┘
```

#### When to Use
- About/Settings screens
- Bug report forms
- Support tickets
- DevOps dashboards
- Crash reports

---

## 5. Version Ordering & Comparison

Versions are compared using the following precedence order:

### Comparison Algorithm

```
1. HUMAN (Lexicographic, case-insensitive)
   → Different HUMANs = Different product lines (incomparable)
2. YYYY (Numeric, ascending)
3. MM (Numeric, ascending)
4. MAJOR (Numeric, ascending)
5. MINOR (Numeric, ascending)
6. PATCH (Numeric, ascending)
7. PRERELEASE (Special ordering - see below)
8. TRACK (Lexicographic with precedence - see below)
9. HASH (NOT used for ordering - identification only)
```

### PRERELEASE Ordering

```
alpha < beta < rc1 < rc2 < rc3 < ... < rc127 < stable
```

**Important:** `stable` versions are considered "greater than" any pre-release of the same semver.

### TRACK Ordering

- `main` has **highest precedence** (considered canonical)
- Other tracks ordered lexicographically
- Precedence: `main` > `experimental` > `new_ui` > ...

### Complete Example (Oldest to Newest)

```
2024.12-winter_storm-1.0.0-alpha-main+aaa1111
2024.12-winter_storm-1.0.0-beta-main+bbb2222
2024.12-winter_storm-1.0.0-rc1-main+ccc3333
2024.12-winter_storm-1.0.0-rc2-main+ddd4444
2024.12-winter_storm-1.0.0-stable-main+eee5555        ← Stable release
2024.12-winter_storm-1.0.1-stable-main+fff6666        ← Patch update
2025.01-winter_storm-1.0.2-stable-main+ggg7777        ← Calendar updated
2025.01-winter_storm-1.1.0-stable-main+hhh8888        ← Minor update
2025.02-winter_storm-2.0.0-stable-main+iii9999        ← Major update
2025.03-spring_awakening-0.0.1-alpha-main+jjj0000     ← New HUMAN (reset)
```

### Cross-HUMAN Comparison

Versions with different HUMAN values are **not comparable** in terms of "newer" or "older." They represent separate product lines or compatibility epochs, similar to Apple's MacOS namings.

```
frostbite-2.0.0 vs spring_awakening-0.0.1
      ↓                      ↓
Not comparable - different products/eras
```

---

## 6. Validation

### 6.1 Regular Expression

```regex
^(\d{4})\.(\d{2})-([a-z][a-z0-9_]{2,15})-(\d+)\.(\d+)\.(\d+)-(stable|alpha|beta|rc(?:[1-9]|[1-9][0-9]|1[0-1][0-9]|12[0-7]))-([a-z][a-z0-9_]{2,31})\+([a-f0-9]{7})$
```

### 6.2 Capture Groups

1. **Year** - 4 digits
2. **Month** - 2 digits, zero-padded (01-12)
3. **HUMAN** - 3-16 characters, snake_case
4. **MAJOR** - Non-negative integer
5. **MINOR** - Non-negative integer
6. **PATCH** - Non-negative integer
7. **PRERELEASE** - `stable|alpha|beta|rc[1-127]`
8. **TRACK** - 3-32 characters, snake_case
9. **HASH** - 7 hexadecimal characters

### 6.3 Additional Validation Rules

Beyond regex, implementations must check:

1. **No consecutive underscores** in HUMAN or TRACK
2. **Month range:** 01-12 (regex allows this, but verify)
3. **RC range:** 1-127 (regex captures any digits, verify numerically)
4. **Reserved word check:** HUMAN, TRACK, and PRERELEASE must not overlap
5. **Uniqueness check:** HUMAN must be unique within project history
6. **Reset verification:** When HUMAN changes, verify MAJOR.MINOR.PATCH = 0.0.1

---

## 7. Complete Usage Examples

### 7.1 Standard Release Lifecycle

```
2025.05-frostbite-1.0.0-alpha-main+aaa1111      (Initial development)
2025.05-frostbite-1.0.0-beta-main+bbb2222       (Feature complete, testing)
2025.05-frostbite-1.0.0-rc1-main+ccc3333        (Release candidate 1)
2025.05-frostbite-1.0.0-rc2-main+ddd4444        (Release candidate 2)
2025.05-frostbite-1.0.0-stable-main+eee5555     (Stable release)
```

### 7.2 Continuous Updates

```
2025.06-frostbite-1.4.0-stable-main+fff6666     (June stable release)
2025.07-frostbite-1.4.1-stable-main+ggg7777     (July hotfix)
2025.08-frostbite-1.5.0-stable-main+hhh8888     (August feature release)
2025.09-frostbite-2.0.0-stable-main+iii9999     (September major release)
```

### 7.3 A/B Testing Scenario

```
2025.05-frostbite-1.4.0-stable-main+jjj0000            (Control - canonical)
2025.05-frostbite-1.4.0-stable-new_ui+jjj0000          (Variant A - UI redesign)
2025.05-frostbite-1.4.0-stable-old_algorithm+jjj0000   (Variant B - legacy algo)
```

**Note:** Same HASH indicates same base code with different compile-time feature flags.

### 7.4 Feature Branch Development

```
2025.05-frostbite-2.0.0-alpha-multiplayer+kkk1111      (Dev on feature branch)
2025.05-frostbite-2.0.0-beta-multiplayer+lll2222       (Feature testing)
2025.06-frostbite-2.0.0-stable-main+mmm3333            (Merged to main)
```

### 7.5 New HUMAN Version (Product Era Transition)

```
2025.07-winter_storm-3.5.0-stable-main+nnn4444         (Old HUMAN, maintained)
2025.08-spring_awakening-0.0.1-alpha-main+ooo5555      (New HUMAN, early dev)
2025.08-spring_awakening-0.1.0-beta-main+ppp6666       (New HUMAN, testing)
2025.09-spring_awakening-1.0.0-stable-main+qqq7777     (New HUMAN, stable)
```

**Note:** MAJOR.MINOR.PATCH reset to 0.0.1 when HUMAN changed.

### 7.6 Hotfix Example

Original release in December:
```
2024.12-frostbite-1.0.0-stable-main+rrr8888
```

Critical bug found in January:
```
2025.01-frostbite-1.0.1-stable-main+sss9999
```

**Calendar changed, semver continues.**

---

## 8. Reserved Words

These words **CANNOT** be used as HUMAN or TRACK names:

### From PRERELEASE
```
stable
alpha
beta
rc
rc1, rc2, rc3, ..., rc127
ANY PRE-RELEASE STRING
```

### From TRACK
```
main
ANY TRACK STRING
```

### Common Conflicts
```
dev, develop, development
prod, production
test, testing
release
master (deprecated git terminology)
default
trunk
staging
canary
```

**PRERELEASE**, **TRACK** AND **HUMAN** SHOULD NEVER BE THE SAME WORD.

### Pattern-Based Restrictions
```
rc*         (rc followed by any digits)
v*          (version-like: v1, v2, version, ver, etc.)
ver*        (version-like: ver1, ver2, version, etc.)
update*     (update1, update2, etc.)
patch*      (patch1, patch2, etc.)
build*      (build1, build2, etc.)
```


---

# Mver CLI Tool Documentation

The sections above define the **Mver specification**. This section documents the **Mver CLI tool** - a command-line utility for managing Mver versions in your projects.

---

## Installation

### Build from source

```bash
go build -o mver
```

### Install

```bash
go install
```

---

## Quick Start

### 1. Initialize a project

```bash
mver init MyOS catalina
```

Where:
- `MyOS` is your project name
- `catalina` is the initial version epoch (like macOS codenames)

This creates a `.mver/` directory with:
- `config.yaml` - Project configuration (including all epochs)
- `history.json` - Version history across all epochs

### 2. Create your first version

```bash
mver create --major 0 --minor 0 --patch 1 --prerelease alpha
```

Or let it auto-detect from history:

```bash
mver create
```

### 3. View current version

```bash
mver current
```

### 4. Increment version

```bash
# Bug fixes
mver increment patch

# New features
mver increment minor

# Breaking changes
mver increment major
```

### 5. Launch interactive TUI

```bash
mver tui
```

---

## Commands

### `mver init <project-name> <human-epoch>`

Initialize a new Mver project.

The HUMAN epoch is like macOS codenames (Catalina, Big Sur, Monterey) - different named eras of the SAME project. Each epoch represents a compatibility boundary.

```bash
mver init MyOS catalina
mver init GameEngine frostbite
mver init MyApp spring_awakening --track main --prerelease alpha
```

**Parameters:**
- `project-name` - The name of your project (e.g., "MyOS", "GameEngine")
- `human-epoch` - Initial version epoch codename (e.g., "catalina", "frostbite")

**Options:**
- `--track, -t` - Default track name (default: "main")
- `--prerelease, -p` - Default prerelease type (default: "alpha")

### `mver epoch`

Manage version epochs for your project.

**Subcommands:**

#### `mver epoch new <epoch-name>`

Start a new version epoch (resets to 0.0.1).

```bash
# After working on "catalina" for a while, start "big_sur"
mver epoch new big_sur

# With notes
mver epoch new winter_storm -n "Complete engine rewrite"
```

Use this when:
- Major architectural rewrite
- Significant product direction shift
- Complete feature set overhaul
- API redesign breaking all previous contracts

#### `mver epoch list`

List all epochs in your project.

```bash
mver epoch list
```

Shows:
- Project name
- Current epoch
- All historical epochs

#### `mver epoch current`

Show current epoch details.

```bash
mver epoch current
```

### `mver create`

Create a new version.

```bash
# Interactive (uses defaults from config)
mver create

# Explicit
mver create --major 1 --minor 0 --patch 0 --prerelease stable

# With custom track
mver create --major 1 --minor 4 --patch 2 --track experimental

# With notes
mver create --major 2 --minor 0 --patch 0 -n "Major rewrite with new architecture"

# Dry run
mver create --major 1 --minor 0 --patch 0 --dry-run
```

**Options:**
- `--major` - Major version number
- `--minor` - Minor version number
- `--patch` - Patch version number
- `--prerelease, -p` - Prerelease type (alpha, beta, stable, rc1-rc127)
- `--track, -t` - Track name
- `--hash` - Git commit hash (auto-detected if not provided)
- `--notes, -n` - Version notes
- `--dry-run` - Preview without saving

### `mver current`

Show the current version.

```bash
# Full version string
mver current

# Different presentation formats
mver current --format storefront    # Frostbite (Jan '25)
mver current --format launcher      # Frostbite 1.4
mver current --format library       # frostbite:1.4.2
mver current --format about         # Full version with details
```

**Options:**
- `--format, -f` - Presentation format (full, storefront, launcher, library, about)

### `mver increment <type>`

Increment the current version.

```bash
# Patch: 1.4.2 → 1.4.3 (bug fixes)
mver increment patch

# Minor: 1.4.3 → 1.5.0 (new features)
mver increment minor

# Major: 1.5.0 → 2.0.0 (breaking changes)
mver increment major

# With notes
mver increment patch -n "Fixed authentication bug"

# Dry run
mver increment major --dry-run
```

**Options:**
- `--hash` - Git commit hash (auto-detected if not provided)
- `--notes, -n` - Version notes
- `--dry-run` - Preview without saving

### `mver list`

List all versions from history.

```bash
# All versions (newest first)
mver list

# Filter by HUMAN
mver list --human frostbite

# Filter by track
mver list --track main

# Only stable versions
mver list --stable-only

# Only pre-release versions
mver list --prerelease-only

# Reverse order (oldest first)
mver list --reverse

# Limit results
mver list --limit 10
```

**Options:**
- `--human` - Filter by HUMAN value
- `--track, -t` - Filter by TRACK
- `--stable-only, -s` - Show only stable versions
- `--prerelease-only, -p` - Show only pre-release versions
- `--reverse, -r` - Reverse order (oldest first)
- `--limit, -l` - Limit number of results

### `mver validate <version>`

Validate an Mver version string.

```bash
mver validate "2025.01-frostbite-1.0.0-stable-main+abc1234"
```

### `mver parse <version>`

Parse and display version breakdown.

```bash
# Standard breakdown
mver parse "2025.01-frostbite-1.0.0-stable-main+abc1234"

# Table format
mver parse "2025.01-frostbite-1.0.0-stable-main+abc1234" --table
```

**Options:**
- `--table, -t` - Show table format

### `mver tui`

Launch interactive Terminal User Interface.

```bash
mver tui
```

**Navigation:**
- `↑/↓` - Navigate through versions
- `Enter` - View version details
- `ESC` - Go back
- `q` - Quit

---

## Complete Workflow Examples

### Standard Development Workflow

```bash
# Initialize project
mver init MyGameEngine frostbite

# Create initial version
mver create --major 0 --minor 0 --patch 1 --prerelease alpha
# → 2025.01-frostbite-0.0.1-alpha-main+a1b2c3d

# Increment to beta
mver increment minor
mver create --major 0 --minor 1 --patch 0 --prerelease beta
# → 2025.01-frostbite-0.1.0-beta-main+b2c3d4e

# First stable release
mver create --major 1 --minor 0 --patch 0 --prerelease stable
# → 2025.01-frostbite-1.0.0-stable-main+c3d4e5f

# Bug fix
mver increment patch
# → 2025.02-frostbite-1.0.1-stable-main+d4e5f6g

# New feature
mver increment minor
# → 2025.02-frostbite-1.1.0-stable-main+e5f6g7h

# Breaking change
mver increment major
# → 2025.03-frostbite-2.0.0-stable-main+f6g7h8i

# List all versions
mver list

# View in different formats
mver current --format storefront  # Frostbite (Mar '25)
mver current --format launcher    # Frostbite 2.0
mver current --format library     # frostbite:2.0.0
```

### A/B Testing Scenario

```bash
# Main track (control)
mver create --major 1 --minor 4 --patch 0 --track main
# → 2025.05-frostbite-1.4.0-stable-main+abc123

# Variant A (new UI)
mver create --major 1 --minor 4 --patch 0 --track new_ui
# → 2025.05-frostbite-1.4.0-stable-new_ui+abc123

# Variant B (experimental algorithm)
mver create --major 1 --minor 4 --patch 0 --track experimental
# → 2025.05-frostbite-1.4.0-stable-experimental+abc123

# List versions for specific track
mver list --track new_ui
```

### New Epoch (Major Rewrite)

```bash
# Initialize project
mver init GameEngine frostbite

# Work on frostbite epoch
mver create --major 1 --minor 0 --patch 0 --prerelease stable
# → 2025.01-frostbite-1.0.0-stable-main+abc123

# ... continue developing frostbite
mver increment minor
# → 2025.03-frostbite-1.1.0-stable-main+def456

mver increment major
# → 2025.07-frostbite-2.0.0-stable-main+ghi789

# Start new epoch (major rewrite)
mver epoch new winter_storm -n "Complete engine rewrite"
# → 2025.08-winter_storm-0.0.1-alpha-main+jkl012

# Continue on new epoch
mver increment minor
# → 2025.09-winter_storm-0.1.0-alpha-main+mno345

# List all epochs
mver epoch list
# Project: GameEngine
# Current Epoch: winter_storm
#
# All Epochs (2):
#   → 1. frostbite
#     2. winter_storm (current)
```

---

## Configuration

### `.mver/config.yaml`

```yaml
project_name: GameEngine
human: winter_storm              # Current epoch
all_humans:                      # Historical record of all epochs
  - frostbite
  - winter_storm
default_track: main
default_prerelease: alpha
reserved_words: []
```

### `.mver/history.json`

```json
{
  "versions": [
    {
      "year": 2025,
      "month": 1,
      "human": "frostbite",
      "major": 1,
      "minor": 0,
      "patch": 0,
      "prerelease": {
        "type": 3
      },
      "track": "main",
      "hash": "a1b2c3d",
      "created_at": "2025-01-15T10:30:00Z",
      "notes": "Initial stable release"
    }
  ]
}
```

---

## Git Integration

Mver automatically detects git commit hashes:

```bash
# In git repo - auto-detects hash
mver create --major 1 --minor 0 --patch 0

# Not in git repo - generates random hash
mver create --major 1 --minor 0 --patch 0

# Manual hash
mver create --major 1 --minor 0 --patch 0 --hash abc1234
```

---

## Color Coding

In the TUI, versions are color-coded by stability:

- 🟥 **Alpha** - Red (unstable development)
- 🟨 **Beta** - Yellow (testing phase)
- 🟧 **RC** - Orange (release candidate)
- ✅ **Stable** - Green (production ready)

---

## Best Practices

### When to Increment PATCH
- Bug fixes only
- No new functionality
- Safe to rollback

### When to Increment MINOR
- New features (backward-compatible)
- Feature enhancements
- Cannot safely rollback (may lose new feature data)

### When to Increment MAJOR
- Breaking changes to public API
- Changes requiring user action
- Data migration required

### When to Start a New HUMAN Epoch
Think of HUMAN like macOS versions (Catalina → Big Sur → Monterey).
Start a new epoch when:
- Major architectural rewrite (complete codebase refactor)
- Significant product direction shift (pivot in features/purpose)
- Complete feature set overhaul (new generation of the product)
- API redesign breaking all previous contracts (no backward compatibility)

**Example:** macOS went from Tiger → Leopard → Snow Leopard → Lion → Mountain Lion → Mavericks → Yosemite → El Capitan → Sierra → High Sierra → Mojave → Catalina → Big Sur → Monterey → Ventura → Sonoma → Sequoia

Each represents a new epoch of the SAME project (macOS), not different projects.

---

## License

MIT License - See LICENSE file for details

---

## Contributing

Contributions welcome! Please follow the Mver specification when proposing changes.

---

## Support

For issues and questions, please open an issue on GitHub.
