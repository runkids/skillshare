---
sidebar_position: 8
description: Cách dùng thiết lập Docker của skillshare cho kiểm thử hồi quy, profile dev, devcontainer, triển khai production và kiểm chứng skill trong CI, và chế độ nào phù hợp với từng mục tiêu.
---

# Docker: Kiểm thử, Phát triển và Triển khai

Dùng Docker cho kiểm thử lặp lại được, phát triển frontend không cần Go, triển khai production, và kiểm chứng skill tự động trong CI.

## Sơ đồ chọn chế độ

```mermaid
flowchart TD
A["Cần Docker"] --> B{"Mục tiêu chính"}
B --> C["Kiểm tra hồi quy"]
B --> D["Kiểm chứng nguồn từ xa"]
B --> E["Khám phá lệnh"]
B --> F["Phát triển frontend"]
B --> G["Triển khai / CI"]
B --> H["VS Code / CLI / Codespaces"]

C --> C1["Sandbox kiểm thử ngoại tuyến"]
C1 --> C2["make test-docker"]

D --> D1["Sandbox kiểm thử trực tuyến"]
D1 --> D2["make test-docker-online"]

E --> E1["Playground bền vững"]
E1 --> E2["make playground"]

F --> F1["Profile dev"]
F1 --> F2["dev-docker + ui-dev"]

G --> G1{"Production hay CI?"}
G1 --> G2["docker-build"]
G1 --> G3["docker/ci/Dockerfile"]

H --> H1["Devcontainer"]
H1 --> H2["make devc / Reopen in Container"]
```

Ánh xạ lệnh:

| Lệnh | `mise` | `make` |
|---|---|---|
| Kiểm thử (ngoại tuyến) | `mise run test:docker` | `make test-docker` |
| Kiểm thử (trực tuyến) | `mise run test:docker:online` | `make test-docker-online` |
| **Playground** (khởi động + shell) | **`mise run playground`** | **`make playground`** |
| Playground (dừng) | `mise run playground:down` | `make playground-down` |
| Sandbox (nâng cao) | — | `./scripts/sandbox.sh <up\|down\|shell\|reset\|status\|logs\|bare>` |
| **Devcontainer** (khởi động + shell) | **`mise run devc`** | **`make devc`** |
| Devcontainer (chỉ khởi động) | `mise run devc:up` | `make devc-up` |
| Devcontainer (dừng) | `mise run devc:down` | `make devc-down` |
| Devcontainer (khởi động lại) | `mise run devc:restart` | `make devc-restart` |
| Devcontainer (đặt lại toàn bộ) | `mise run devc:reset` | `make devc-reset` |
| Devcontainer (trạng thái) | `mise run devc:status` | `make devc-status` |
| Devcontainer (dung lượng đĩa) | `mise run devc:disk` | `make devc-disk` |
| Máy chủ API dev | `mise run dev:docker` | `make dev-docker` |
| Dừng dev | `mise run dev:docker:down` | `make dev-docker-down` |
| Build Docker | `mise run docker:build` | `make docker-build` |
| Docker đa kiến trúc | `mise run docker:build:multiarch` | `make docker-build-multiarch` |

## Bạn có thể dùng nó vào việc gì

| Chế độ | Tốt nhất cho | Mạng | Vòng đời |
|------|----------|---------|-----------|
| Sandbox kiểm thử ngoại tuyến | Kiểm tra hồi quy ổn định (`build + unit + integration`) | Tắt | Một lần |
| Sandbox kiểm thử trực tuyến | Kiểm tra cài đặt/cập nhật từ xa tùy chọn | Bật | Một lần |
| Playground tương tác | Khám phá lệnh thủ công và demo | Bật | Bền vững |
| Profile dev | Máy chủ API Go trong Docker + Vite HMR trên host | Bật | Bền vững |
| Devcontainer | Môi trường dev một cú nhấp VS Code / Codespaces | Bật | Bền vững |
| Image production | Triển khai nhẹ (`docker/production/`) | Bật | Bền vững |
| Image CI | Kiểm chứng skill trong pipeline (`docker/ci/`) | Bật | Một lần |

---

## Tình huống thường gặp

### 1. Kiểm chứng logic cài đặt/cập nhật cục bộ một cách xác định

Dùng cách này khi bạn đang thay đổi hành vi `install` / `update` và muốn một cổng kiểm tra cục bộ kiểu CI.

```bash
mise run test:docker
make test-docker
```

Cách này kiểm chứng quy trình đường dẫn cục bộ và `file://` trong môi trường cô lập.

### 2. Chạy kiểm tra nguồn từ xa tùy chọn

Dùng cách này cho kiểm chứng GitHub/nguồn từ xa phụ thuộc vào truy cập mạng.

```bash
make test-docker-online
```

### 3. Mở playground riêng và khám phá mọi lệnh {#playground}

Một lệnh để khởi động và vào playground:

```bash
make playground
mise run playground
```

Bên trong playground, `skillshare` và `ss` đã sẵn sàng. Cả chế độ toàn cục và chế độ dự án đều được khởi tạo sẵn:

```bash
skillshare --help
ss status
skillshare list
```

### Chế độ dự án trong Playground

Playground tự động thiết lập một dự án demo tại `~/demo-project` với một skill mẫu và một target `claude`. Bạn có thể bắt đầu khám phá chế độ dự án ngay:

```bash
cd ~/demo-project
skillshare status        # tự động phát hiện chế độ dự án
skillshare list
skillshare sync --dry-run
```

Để khởi chạy dashboard web, dùng các bí danh tích hợp sẵn:

```bash
skillshare-ui            # dashboard chế độ toàn cục → http://localhost:19420
skillshare-ui-p          # dashboard chế độ dự án (~/demo-project) → http://localhost:19420
```

Sau đó mở `http://localhost:19420` trên máy host của bạn (cổng được ánh xạ qua Docker Compose).

### Token GitHub (cho Tìm kiếm)

Playground tự động lấy token GitHub của bạn từ host cho `skillshare search`. Nó kiểm tra theo thứ tự: `$GITHUB_TOKEN` → `$GH_TOKEN` → `gh auth token`. Không cần thiết lập thêm nếu bạn đã xác thực trên host.

```bash
# Nếu không phát hiện được, đặt nó trước khi khởi động playground:
export GITHUB_TOKEN=<redacted>
make playground
```

Khi xong:

```bash
make playground-down
```

---

## Trường hợp sử dụng theo vai trò

### Lập trình viên cá nhân

| Tình huống | Dùng gì | Nó thay thế điều gì |
|----------|-------------|-----------------|
| Dùng thử skillshare mà không cài Go/Node | `docker run ghcr.io/runkids/skillshare` | Cài Go + Node + pnpm, rồi build từ mã nguồn |
| Chạy toàn bộ bộ kiểm thử trước khi mở PR | `make test-docker` | Phụ thuộc toolchain cục bộ (lệch phiên bản Go = kết quả chập chờn) |
| Làm frontend không cài Go | `make dev-docker` + `cd ui && pnpm run dev` | Phải cài Go 1.26+ cục bộ để chạy máy chủ API |
| Demo skillshare cho đồng nghiệp | `make playground` → Web UI trên `:19420` | Hướng dẫn họ cài đặt cục bộ đầy đủ |
| Kiểm chứng hành vi Linux trên Apple Silicon | `make docker-build` | Push lên CI và chờ |

### Nhóm và người đóng góp mã nguồn mở

| Tình huống | Dùng gì | Nó giải quyết điều gì |
|----------|-------------|-----------------|
| Onboarding người đóng góp mới | `make playground` — một lệnh, sẵn sàng dùng | Không còn hướng dẫn thiết lập "cài Go, đặt PATH, clone, build" |
| Cổng chất lượng skill tự động trong CI | `docker run ghcr.io/.../skillshare-ci audit /skills` | Trước đây phải cài Go + build từ mã nguồn trong mọi workflow |
| "Chạy được trên máy tôi" giữa những người đóng góp | Docker ghim Go 1.26.10 + mọi phụ thuộc | Phiên bản Go cục bộ khác nhau gây kiểm thử chập chờn |
| Người review PR tái hiện một vấn đề | `./scripts/test_docker.sh --cmd "go test -run TestXxx ..."` | Phải clone + thiết lập cục bộ đầy đủ để tái hiện |

### Triển khai doanh nghiệp và tự lưu trữ

| Tình huống | Dùng gì | Giá trị |
|----------|-------------|-------|
| Dashboard quản lý skill nội bộ | Image production + gắn volume cho skill | Một container, không Go/Node trên máy chủ |
| Triển khai Kubernetes | Image production (healthcheck + tắt êm + non-root) | Sẵn sàng cho probe readiness/liveness, vượt qua PodSecurityPolicy |
| Review PR skill tự động | Image CI + `skillshare audit` trong GitHub Actions | Chặn skill không an toàn khỏi merge — một dòng trong workflow của bạn |
| Tuân thủ bảo mật container | `read_only` + `cap_drop: ALL` + `no-new-privileges` | Vượt qua CIS Docker Benchmark, quét Trivy và Aqua |
| Máy chủ ARM (AWS Graviton) để tiết kiệm chi phí | `make docker-build-multiarch` | Image arm64 gốc, không chi phí mô phỏng |

### Ví dụ nhanh

**Dashboard tự lưu trữ với skill bền vững:**

```bash
docker run -d \
  -p 19420:19420 \
  -v skillshare-data:/home/skillshare/.config/skillshare \
  ghcr.io/runkids/skillshare
```

**Audit skill trong CI trên GitHub Actions:**

```yaml
- name: Audit skills
  run: |
    docker run --rm \
      -v ${{ github.workspace }}/skills:/skills \
      ghcr.io/runkids/skillshare-ci audit /skills
```

**Triển khai Kubernetes (tối thiểu):**

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: skillshare
spec:
  replicas: 1
  selector:
    matchLabels:
      app: skillshare
  template:
    metadata:
      labels:
        app: skillshare
    spec:
      containers:
        - name: skillshare
          image: ghcr.io/runkids/skillshare:latest
          ports:
            - containerPort: 19420
          livenessProbe:
            httpGet:
              path: /api/health
              port: 19420
          readinessProbe:
            httpGet:
              path: /api/health
              port: 19420
          securityContext:
            runAsNonRoot: true
            readOnlyRootFilesystem: true
          volumeMounts:
            - name: home
              mountPath: /home/skillshare
            - name: tmp
              mountPath: /tmp
      volumes:
        - name: home
          emptyDir: {}
        - name: tmp
          emptyDir: {}
```

Volume `home` là `emptyDir`, nên cấu hình và các skill đã cài sẽ mất khi Pod bị thay thế. Để giữ lại chúng, hãy dùng một PersistentVolumeClaim mà UID 10001 có quyền ghi.

---

## Profile Dev {#dev-profile}

Hai cách phát triển frontend với Vite HMR:

**Đã cài Go cục bộ** (một lệnh):

```bash
make ui-dev              # khởi động máy chủ API Go + máy chủ dev Vite cùng nhau
# Mở http://localhost:5173
```

**Không có Go** (API Go chạy trong Docker, tự build lại khi Go thay đổi):

```bash
# Terminal 1
make dev-docker          # API Go trong Docker + Compose Watch (localhost:19420)

# Terminal 2
cd ui && pnpm run dev    # máy chủ dev Vite (localhost:5173, proxy /api → :19420)

# Khi xong
make dev-docker-down
```

Cả hai cách đều cho HMR tức thì cho thay đổi `ui/`. Biến thể Docker ghim toolchain Go để hành vi backend nhất quán giữa những người đóng góp. Khi bạn sửa file Go, Compose Watch phát hiện thay đổi, build lại container và khởi động lại máy chủ API tự động. Yêu cầu Docker Compose v2.22+.

**Lưu ý:** Thay đổi mã Go yêu cầu khởi động lại máy chủ khi dùng `make ui-dev` (`Ctrl+C` và chạy lại). `make dev-docker` xử lý việc này tự động qua Compose Watch.

---

## Devcontainer (VS Code / Codespaces / CLI)

Mở dự án trong container sẵn sàng để lập trình — không cần Go, Node hay pnpm cục bộ. Hoạt động **có hoặc không có** VS Code.

:::info Devcontainer vs Playground
Cả hai dùng cùng image nền và nội dung demo. **Playground** (`make playground`) là môi trường chỉ terminal để khám phá lệnh. **Devcontainer** thêm công cụ phát triển (Go, Node, pnpm, air) để phát triển chính codebase skillshare — dùng được từ VS Code, Codespaces hoặc terminal thông thường.
:::

### Điều kiện tiên quyết

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) đang chạy
- **Lựa chọn A (terminal):** Không cần công cụ thêm — `make devc` xử lý mọi thứ
- **Lựa chọn B (VS Code):** VS Code với tiện ích mở rộng [Dev Containers](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers) đã cài đặt

:::tip GitHub Codespaces
Trên GitHub, nhấp **Code → Codespaces → New codespace**. Cấu hình devcontainer được nhận tự động — không cần Docker cục bộ hay tiện ích mở rộng.
:::

### Bắt đầu

**Từ terminal** (không cần VS Code):

```bash
make devc            # build image → khởi động container → thiết lập → vào shell
```

Lần chạy đầu mất vài phút (build image, cài đặt phụ thuộc). Các lần chạy sau phát hiện thiết lập hiện có và bỏ qua thẳng tới shell.

Các lệnh vòng đời khác:

```bash
make devc-up         # chỉ khởi động (không shell)
make devc-down       # dừng container
make devc-restart    # khởi động lại + chạy lại start-dev.sh
make devc-reset      # đặt lại toàn bộ (gỡ volume), rồi make devc để khởi tạo lại
make devc-status     # hiển thị trạng thái container
make devc-disk       # hiển thị dung lượng đĩa đã dùng mà không xóa tệp
```

**Từ VS Code:**

1. Mở thư mục dự án trong VS Code
2. Nhấn `Ctrl+Shift+P` (hoặc `Cmd+Shift+P` trên macOS) và chọn **Dev Containers: Reopen in Container**
3. Chờ container build (lần đầu mất vài phút, các lần mở sau nhanh)
4. Khi sẵn sàng, script thiết lập build binary và tạo skill demo tự động

### Bao gồm những gì

Devcontainer tái sử dụng cùng `docker/sandbox/Dockerfile` như sandbox, nên bạn có:

- Toolchain Go 1.26
- Node.js 24 + pnpm (đóng gói trong image Docker) — cho phép `make ui-dev` và `cd website && pnpm start` bên trong container
- Tiện ích mở rộng VS Code: Go, Tailwind CSS, ESLint, Prettier
- Cổng được chuyển tiếp: `45173` (Vite HMR), `49420` (API Go), `48888` (Docusaurus) — cố tình không phổ biến, để chúng không đụng với dự án khác trên host của bạn
- Mã nguồn được gắn tại `/workspace`
- **Môi trường demo cấu hình sẵn** — giống playground tương tác:
  - Lệnh tắt trong PATH (`ss`, `ui`, `docs`)
  - Phụ thuộc frontend cài đặt sẵn (`ui/` và `website/`)
  - Skill demo toàn cục (ví dụ audit, danh sách kiểm tra triển khai)
  - Audit rules tùy chỉnh (toàn cục + dự án)
  - Dự án demo tại `~/demo-project` với skill chế độ dự án

### Bắt đầu nhanh sau khi container mở

```bash
ss status                 # chế độ toàn cục — đã khởi tạo
ss list                   # xem skill demo (phẳng + lồng nhau)
ss audit                  # chạy audit với rules tùy chỉnh

cd ~/demo-project
ss status                 # tự động phát hiện chế độ dự án
ss audit                  # audit cấp dự án
ui -p                     # chuyển API sang chế độ dự án → http://localhost:45173
```

### Phát triển frontend

| Cổng | Dịch vụ | Lệnh |
|------|---------|---------|
| `45173` | Vite (React UI + HMR) | `ui` hoặc `ui -p` |
| `49420` | Backend API Go | được khởi động bởi `ui` / `ui -p` |
| `48888` | Docusaurus | `docs` |

```bash
ui                        # chế độ toàn cục: API + Vite → http://localhost:45173
ui -p                     # chế độ dự án: API + Vite → http://localhost:45173
ui stop                   # dừng API + Vite
docs                      # trang tài liệu → http://localhost:48888
docs stop                 # dừng Docusaurus
```

`ui` khởi động cả backend API Go (cổng 49420, nền) và máy chủ dev Vite (cổng 45173, HMR). Chuyển giữa `ui` và `ui -p` tự động khởi động lại API ở chế độ mới. VS Code tự động chuyển tiếp cổng tới trình duyệt host của bạn.

### Cấu hình token

Token cho truy cập repo riêng (`GITHUB_TOKEN`, `GITLAB_TOKEN`, v.v.) có thể đến từ nhiều nguồn. Chúng được kiểm tra theo thứ tự này:

| Ưu tiên | Nguồn | Thiết lập |
|----------|--------|-------|
| 1 | `.devcontainer/.env` | Sao chép `.env.example` → `.env`, điền giá trị (đã gitignore) |
| 2 | Biến môi trường host | Đặt trong `~/.zshrc` — chuyển tiếp qua `remoteEnv` trong `devcontainer.json` |
| 3 | `gh auth login` | `GITHUB_TOKEN` tự động phát hiện khi container khởi động (chỉ GitHub) |

Mọi nguồn đều tùy chọn. Bạn cũng có thể dùng `export` thủ công bên trong container bất cứ lúc nào.

Kiểm tra trạng thái hiện tại:

```bash
credential-helper status
```

### Kiểm thử repo riêng

VS Code Dev Containers tự động chuyển tiếp thông tin xác thực git của host vào container. Điều này có nghĩa `git clone` repo riêng có thể thành công ngay cả khi không có biến môi trường token tường minh — trình trợ giúp thông tin xác thực được chuyển tiếp xử lý xác thực âm thầm.

Để tắt **mọi** xác thực (trình trợ giúp thông tin xác thực + biến môi trường token) cho kiểm thử:

```bash
eval "$(credential-helper --eval off)"    # tắt mọi thứ
eval "$(credential-helper --eval on)"     # khôi phục mọi thứ
credential-helper status                  # kiểm tra trạng thái hiện tại
```

Không có `--eval`, chỉ trình trợ giúp thông tin xác thực git bị bật/tắt (biến môi trường token vẫn hoạt động).

### Chạy kiểm thử

```bash
make test          # unit + integration
make test-unit     # chỉ unit
make lint          # go vet
```

---

## Image Production và CI

### So sánh image

Ba Dockerfile phục vụ các mục đích khác nhau:

| | Production | CI | Sandbox |
|---|---|---|---|
| **Image** | `ghcr.io/runkids/skillshare` | `ghcr.io/runkids/skillshare-ci` | Chỉ build cục bộ |
| **Dockerfile** | `docker/production/Dockerfile` | `docker/ci/Dockerfile` | `docker/sandbox/Dockerfile` |
| **Nền** | `debian:bookworm-slim` | `debian:bookworm-slim` | `golang:1.26.10-bookworm` |
| **Bao gồm** | git, curl, tini | chỉ git | Toolchain Go, gh, jq, air, delve, UI build sẵn |
| **Non-root** | Có (UID 10001) | Không | Không |
| **PID 1** | tini | mặc định | mặc định |
| **Healthcheck** | Có (`/api/health`) | Không | Không |
| **Entrypoint** | `skillshare ui` (dashboard Web) | `skillshare` (CLI trực tiếp) | `entrypoint.sh` (trình chạy kiểm thử) |
| **Trường hợp sử dụng** | Dashboard tự lưu trữ, Kubernetes | Kiểm chứng skill CI/CD | Phát triển, kiểm thử, playground |
| **Xuất bản lên GHCR** | Có | Có | Không |
| **Đa kiến trúc** | amd64 + arm64 | amd64 + arm64 | Chỉ kiến trúc host |

**Khi nào dùng cái nào:**

- **Production** — Triển khai dashboard Web UI trên máy chủ hoặc cụm Kubernetes
- **CI** — Chạy `audit`, `install --dry-run` hoặc lệnh kiểm chứng khác trong GitHub Actions / GitLab CI
- **Sandbox** — Phát triển cục bộ (`make test-docker`, `make playground`, `make dev-docker`)

### Image production

Build image production nhẹ với Web UI nhúng:

```bash
make docker-build                          # chỉ nền tảng hiện tại (nhanh, cho kiểm thử cục bộ)
make docker-build-multiarch                # linux/amd64 + linux/arm64 (chậm, cho push lên registry)
```

`docker-build` chỉ tạo image cho kiến trúc máy của bạn — image arm64 từ Apple Silicon sẽ không chạy trên máy chủ x86. Dùng `docker-build-multiarch` khi push lên registry để mọi nền tảng nhận đúng image tự động.

Image production dùng `tini` làm PID 1, chạy dưới người dùng non-root (UID 10001), bao gồm healthcheck, và tự động khởi tạo cấu hình ở lần chạy đầu. Lệnh mặc định: `skillshare ui -g --host 0.0.0.0 --no-open`. Để mở nó bằng tên miền thay vì `localhost` hoặc địa chỉ IP, đặt `SKILLSHARE_UI_TRUSTED_ORIGINS`; xem [Reverse Proxy](/docs/reference/commands/ui#reverse-proxy).

Image đã xuất bản có sẵn trên GHCR (push tự động khi gắn thẻ):

```bash
# Kéo và chạy (tự động chọn amd64 hoặc arm64)
docker run -d -p 19420:19420 ghcr.io/runkids/skillshare

# Với dữ liệu skill bền vững
docker run -d -p 19420:19420 \
  -v skillshare-data:/home/skillshare/.config/skillshare \
  ghcr.io/runkids/skillshare
```

### Image CI

Image tối thiểu để kiểm chứng skill trong pipeline CI:

```bash
docker build -f docker/ci/Dockerfile -t skillshare-ci .
docker run --rm -v ./my-skills:/skills skillshare-ci audit /skills
```

Entrypoint của image CI là chính `skillshare`, nên bạn truyền lệnh con trực tiếp:

```bash
# Audit với ngưỡng
docker run --rm -v ./skills:/skills ghcr.io/runkids/skillshare-ci audit /skills --threshold HIGH

# Cài đặt chạy thử để kiểm chứng một repo
docker run --rm --entrypoint sh ghcr.io/runkids/skillshare-ci -c '
  skillshare init --no-copy --all-targets --no-git --no-skill &&
  skillshare install org/repo --dry-run
'
```

### Image sandbox

Image sandbox chỉ dành cho phát triển và kiểm thử cục bộ (không xuất bản lên GHCR). Nó bao gồm toolchain Go đầy đủ, công cụ phát triển (air, delve), GitHub CLI và tài nguyên frontend build sẵn.

Được dùng bởi: `make test-docker`, `make test-docker-online`, `make playground`, `make dev-docker`.

Xem các phần [Playground](#playground) và [Profile Dev](#dev-profile) ở trên để biết cách dùng.

### Thẻ image và phiên bản

Khi push thẻ (`v*`), workflow GitHub Actions `docker-publish` build và push cả image production và CI lên GHCR với hỗ trợ đa kiến trúc.

Mỗi image được gắn thẻ với ba mẫu:

| Mẫu thẻ | Ví dụ | Mô tả |
|---|---|---|
| `v<major>.<minor>.<patch>` | `v0.16.1` | Phiên bản chính xác (bất biến) |
| `<major>.<minor>` | `0.16` | Bản vá mới nhất cho phiên bản minor này (cuộn) |
| `sha-<short>` | `sha-153464a` | SHA commit Git (bất biến) |

:::tip
Dùng thẻ phiên bản chính xác (`v0.16.1`) trong production để tái tạo được. Dùng thẻ minor (`0.16`) để nhận bản cập nhật vá tự động. Dùng thẻ `sha-` để ghim vào một commit cụ thể.
:::

Duyệt các phiên bản đã xuất bản tại [GitHub Packages](https://github.com/runkids/skillshare/pkgs/container/skillshare).

---

## Giới hạn và kỳ vọng

- **Playground và profile dev dùng chung cổng 19420** — chỉ chạy một cái tại một thời điểm. Dừng cái còn lại trước (`make playground-down` hoặc `make dev-docker-down`).
- Sandbox ngoại tuyến không thể kiểm chứng tính năng phụ thuộc mạng (ví dụ `install` từ xa từ GitHub).
- Playground dùng `HOME` cục bộ trong container, nên nó không trực tiếp sửa đổi cấu hình home host thật của bạn.
- Thay đổi mã Go được nhận tự động (`go build` chạy bên trong container từ mã nguồn đã gắn). **Thay đổi frontend (`ui/`)** được nhận ngay lập tức khi chạy `make ui-dev` (Vite HMR) bên trong devcontainer. Cả devcontainer và playground đều bao gồm Node.js và pnpm.
- Nếu bạn cần thử nghiệm tùy chỉnh, truyền lệnh trực tiếp:

```bash
./scripts/test_docker.sh --cmd "go test -v ./tests/integration/..."
./scripts/sandbox_playground_shell.sh "skillshare list"
```

---

## Xem thêm

- [Bắt đầu](/docs/getting-started) — Thiết lập tiêu chuẩn
- [Tài liệu tham khảo lệnh](/docs/reference/commands) — Mọi lệnh
- [Xử lý sự cố](/docs/troubleshooting) — Vấn đề thường gặp
