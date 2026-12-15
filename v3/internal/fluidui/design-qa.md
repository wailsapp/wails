# FluidUI application demo — issue #412

Final result: passed

## Target and scope

The user's revised brief asks for a new clean demo with a shadcn-style application layout or macOS sidebar. It explicitly supersedes the original navy dashboard image. This implementation follows that revised brief; it does not claim pixel fidelity to the superseded image.

## Evidence

Native GPU shader captures are in `fluidui/artifacts/studio-412/` (ignored local artifacts). The capture test renders Projects, My tasks, Files and Settings in light and dark themes at 1280×820, 900×680 and 680×520 logical pixels, all at 1× density. Source screenshots and implementation captures have no browser chrome or CSS dimensions: this is a native Go application.

Inspected full views:
- `studio-projects-1280x820-dark-false.png`
- `studio-projects-1280x820-dark-true.png`
- `studio-projects-680x520-dark-false.png`
- `studio-settings-680x520-dark-false.png`

Focused review covered navigation labels, project card typography, form controls, task rows and settings at their native capture size. These details were readable in the full captures, so separate crops were unnecessary.

## Findings

No actionable P0/P1/P2 findings against the revised application brief.

- Typography: bundled Inter, 24px page titles, 12–14px controls and titles, 10–11px secondary metadata. Long project and text labels are fitted with ellipsis.
- Layout: persistent 208px sidebar, 64px top bar, 32px content padding, 16px card gaps, 154px project cards and 56px task rows. Cards and search wrap at narrow widths; content scrolls independently of navigation.
- Color: neutral surfaces and restrained purple actions in both themes. These palette choices belong to the application demo; library and gallery palettes are preserved.
- Images and icons: the new application needs no decorative raster imagery. Existing FluidUI outline icons and native initials avatars provide the navigation and account affordances.
- Content: a coherent Projects application with task, file and settings views, rather than a component inventory. File details clearly identify the sample assets; session-only state is described in Settings.

## Validation

- `CGO_ENABLED=0 go test ./internal/fluiduidemo ./fluidui` passed.
- Application workflow test covers search, creation validation, creation with filter reset, archive/restore, page navigation, shared task completion and host theme callback.
- `CGO_ENABLED=0 go test -tags gpu_pixels ./gpudraw -run TestFluidUIApplicationGPU -count=1` passed on verified llvmpipe, producing 24 native shader captures. These are software-rendered shader checks, not hardware evidence.
- macOS native launch verified Metal on Apple M4 Max. A bounded run verifies draw submissions; the interactive application is also open.

## Follow-up polish

- The last task row at 1280×820 extends below the first viewport and is reachable through the visible scroll area. This is intentional scrolling content; persistent navigation and primary actions remain visible.
- Demo data is in memory and resets on restart. It does not implement a project backend or load actual file contents.
