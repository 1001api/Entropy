<p align="center">
  <img src=".github/images/entropy.svg" width="72" alt="">
</p>
<h1 align="center">Entropy</h1>
<p align="center">
  <a href="README.md">English (US)</a> ·
  <a href="README.id.md">Bahasa Indonesia</a> ·
  <a href="README.zh-CN.md">简体中文</a>
</p>
<p align="center">
  <strong>基于访客行为模拟的 HTTP 测试</strong><br>
  为访客设定作息、偏好和记忆，观察他们的决策如何影响 API 流量。
</p>
<p align="center">
  <a href="https://github.com/1001api/Entropy/actions/workflows/test.yml"><img alt="Entropy CI" src="https://github.com/1001api/Entropy/actions/workflows/test.yml/badge.svg?branch=main"></a>
  <a href="go.mod"><img alt="Go 1.27.1" src="https://img.shields.io/badge/Go-1.27.1-007D9C"></a>
  <a href="examples"><img alt="Scenarios in YAML" src="https://img.shields.io/badge/Scenarios-YAML-0D9488"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/badge/License-MIT-0D9488"></a>
</p>

[AI 编程助手](#ai-编程助手) · [快速开始](#快速开始) · [功能](#功能) · [数学模型](#数学模型) · [行为配置](#配置访客行为) · [离线校准](#离线校准) · [示例](#示例) · [文档](#文档) · [技术栈](#技术栈)

![乘客从浏览线路到查看车辆的五步访问路径](.github/images/journeys.png)

## 为什么选择 Entropy？

如果已经知道要测试的负载，可以用 [k6](https://grafana.com/docs/k6/latest/using-k6/scenarios/executors/) 等工具精确控制并发量。例如，逐步增加到 500 个并发虚拟用户，或每秒启动 100 次迭代，再检查 API 延迟是否达标。

有时你知道有多少人在使用服务，也知道他们通常何时登录，却很难估计高峰期每秒会收到多少请求。

**使用 Entropy 时，你先定义访客群体，再测量他们产生的负载。** [公交场景](examples/transjakarta/entropy.yaml)模拟了 1,000 名乘客。其中 45% 是上班族，早晚高峰时会更频繁地查看服务。学生则有自己的作息。当不同群体的活动时间重叠时，你可以测出流量何时达到峰值、峰值有多高，以及哪些接口承受的负载最大。

## 功能

| 功能 | 用途 |
| --- | --- |
| 群体与作息 | 设置人数、各类访客的占比，以及起床、访问和返回的时间。 |
| 操作选择 | 为操作设置相对权重、前置条件和冷却时间。访客的性格、目标和历史选择都会影响下一步。 |
| HTTP 工作流 | 登录、复用响应中的值、串联请求或并行获取独立资源。 |
| 持久化 | 在会话内保存数据，或让访客跨次访问保留记忆。恢复已保存的访客群体及其历史。 |
| [访客行为](#配置访客行为) | 调整停顿、学习、恢复、习惯和热门程度，也可以根据响应字段推迟下一次决策。 |
| [离线校准](#离线校准) | 用匿名汇总数据拟合停顿时间和可选的离开几率，再用另一个时段的数据验证。 |
| 离线预览 | 用 `entropy validate` 检查 YAML 和数据文件，用 `entropy dry-run` 预览新访客的操作权重和输入。 |
| 模拟控制 | 加速观察一整天的流量。在控制台启动或停止模拟，也可在命令行指定时长。 |
| 访客旅程 | 查看个人选择和会话历史，用转化漏斗找出访客在哪一步离开。 |
| 性能与结果 | 跟踪车辆查询成功次数等自定义指标，比较各次运行的吞吐量和延迟百分位数。 |

## AI 编程助手

建议先让编程助手查看项目的路由和测试，梳理请求之间的关系并起草场景。发送请求前，请根据真实使用情况核对访客画像、作息和操作。在编程助手中打开 API 项目，输入以下提示。

> 请按照 https://github.com/1001api/Entropy/blob/main/skills/entropy/SKILL.md 中的 Entropy 技能说明，检查我的路由和测试，配置 Entropy，并创建包含真实可信的访客画像的 `entropy.yaml`。离线验证场景，预览初始选择，解释所做的假设。在发送流量前停下。

如果需要反复使用，可以通过 [Skills CLI](https://github.com/vercel-labs/skills) 在 API 项目中安装这项[技能](skills/entropy/SKILL.md)。

```sh
npx skills add 1001api/Entropy --skill entropy
```

技能包含安装说明和示例场景。Entropy 可执行文件需要单独构建。

## 快速开始

用自带的 TransJakarta 示例和本地 API 模拟 1,000 名乘客。准备好 [Go 1.27.1](go.mod)，在仓库根目录打开两个终端。控制台已嵌入 Go 可执行文件。

**1. 启动示例 API。** 在第一个终端运行以下命令，让服务持续监听 18080 端口。

```sh
go run ./examples/transjakarta
```

**2. 构建 Entropy 并启动控制台。** 在第二个终端运行以下命令。

```sh
go build -o entropy ./cmd/entropy
./entropy run --config examples/transjakarta/entropy.yaml --ephemeral
```

> [!WARNING]
> 请使用可随时丢弃的测试环境和测试账号。Entropy 会发送真实的 HTTP 请求，包括写入操作，且没有请求速率上限。本地模拟世界文件及备份中可能含有明文凭据。删除模拟世界不会撤销对目标系统的更改。

**3. 跟踪乘客的访问路径。** 打开 [127.0.0.1:8080](http://127.0.0.1:8080)，确认目标为 `127.0.0.1:18080`，然后选择 **Start**。选择 **60×**，现实中的一秒就对应模拟中的一分钟。在第一个终端观察请求，再打开**行为 → 访客旅程**，查看乘客经常一起执行哪些操作。

选择 **Stop**，然后在两个终端中分别按 Ctrl+C。关闭浏览器后服务仍会运行。使用 `--ephemeral` 时，控制台退出后会丢弃本次演示的本地模拟世界。省略此参数即可在多次运行之间保留访客。

新项目使用 `entropy.yaml`，世界数据保存在 `.entropy/`。恢复已有世界时，通过 `--config` 指定原配置文件，并保持 `database.path` 不变。

## 探索 TransJakarta 示例

[场景](examples/transjakarta/entropy.yaml)采用了 [TransJakarta 的 14 条编号 BRT 走廊](https://www.transjakarta.co.id/rute)的起终点和部分换乘站。[示例服务器](internal/transit/)在本地生成所有行程。站序、班次、事故、乘客偏好和票价仅供演示。示例不接入实时数据、真实支付或运营商账号。

**跟踪一名乘客。** 打开“行为 → 访客旅程”。新乘客可以查看运营状况或浏览线路，老乘客可以打开收藏或最近查看的走廊。所选走廊决定起点和可选终点。雅加达时间 15:00 后，系统会推荐反方向。部分目的地需要换乘。乘客在任何决策点都可能离开，包括登录或付款前。

| 观察项 | 示例行为 |
| --- | --- |
| 线路偏好 | 四种访客画像各有作息。线路 ID 排名、长期兴趣、习得的奖励和收藏会影响后续访问。 |
| 车站比较 | 站点页面并行获取站点详情和到站信息。等待至少八分钟可能触发两次额外查询，分别查看不同车站的到站时间。 |
| 路线规划 | 规划器在班次表中寻找最早到达的方案，预留五分钟换乘。第二个请求依赖第一个请求的结果来读取目的站。查看 `planned_trips` 和 `transfers`。 |
| 钱包和车票 | 受保护的操作会触发注册、登录或令牌刷新。模拟钱包初始余额为 Rp5,000。6 月 22 日全天票价 Rp1，其他日期 05:00 至 07:00 为 Rp2,000，其余时间为 Rp3,500。乘客可充值 Rp20,000，刷卡失败后也能继续操作。比较 `tickets`、`fares_idr`、`declined_taps` 和 `topups`。 |
| 上车之后 | 车票时长带来最多两小时的停顿，受剩余访问时间限制。下次访问时可以查看历史、评价行程，或从上次的目的地规划返程。跟踪 `return_plans` 并比较 `stars` 和 `reviews`。 |
| 延误和故障 | 某条走廊每小时头 15 分钟发出的班次延误 12 分钟。第一分钟内车辆接口返回带 `Retry-After` 的 HTTP 503。查看 `alerts_opened`、`arrival_checks` 和 `wait_minutes`。余额不足则是独立的 HTTP 422 业务拒绝。 |

API 使用雅加达实际时间。工作日高峰每 5 分钟发车，平峰每 10 分钟，周末每 12 分钟，夜间每 20 分钟。加速 Entropy 只会加快乘客决策。保持 1× 可让两个时钟同步。

**触发世界事件。** 模拟运行期间，打开**监控 → 世界事件**，触发 **Service alert**。默认持续一个模拟小时。受影响乘客查看运营状况的权重在五分钟内升至 4 倍，并在最后十分钟恢复正常。**Pause** 只暂停该事件，模拟世界继续运行。**Resume** 保留受众和剩余时间。**Stop** 取消尚未发生的提前访问。控制操作会等待在途请求完成，再为同一群体重新排程，可能短暂中断流量。

**观察定时事件。** GBK 演唱会会吸引乘客前往 Senayan，散场后又形成一波返程客流。JIS 比赛、Ancol 出游和跨年夜也会触发出行计划。夜间换乘、降雨、无车日、洪水和虚构的全市示威会改变查询运营状况和比较站点的频率。可以观察每月 25 日的充值情况。开斋前通勤示例采用 2027 年 2 月 8 日至 3 月 9 日的时间段，需要每年更新。

事件影响乘客行为。示例 API 独立维护时刻表，即使在其他日期触发周年活动，也只会在雅加达实际时间 6 月 22 日收取 Rp1。

**尝试随机事件。** 配合同一个本地服务器使用 [rain.yaml](examples/transjakarta/rain.yaml)，即可运行更小的只读场景。每个工作日的雅加达模拟时间 16:30 有 30% 的概率下大雨，持续至 18:00。预计 60% 的上班族和学生会响应。每人在前 20 分钟内有一次提前访问的机会。下雨期间，这些乘客查看运营状况的权重为平时的 3 倍。另有独立的线路公告，每天有 40% 的概率在 06:00 至 09:00 随机开始，持续 25–55 分钟，并在该时段内结束。

在**概览**的性能区上方查看当前事件、受众和预期效果，再与实际请求比较。要复现降雨时段，可在场景副本中设置 `chance: 1`。详见[世界事件](skills/entropy/references/behavior.md#world-events)。

**查看本地 API。** 运行示例时可访问[走廊列表](http://127.0.0.1:18080/routes)、[车辆地图](http://127.0.0.1:18080/routes/1/vehicles)、[Monas 到站时间](http://127.0.0.1:18080/stops/monas/arrivals)、[换乘方案](http://127.0.0.1:18080/plan?from=blok-m&to=jis)和[服务提醒](http://127.0.0.1:18080/service)。请让 API 仅监听本地回环地址。

服务器在工作目录下的 `.entropy/transit` 保存模拟账号。每个账号保留收藏、余额、最近十张车票和最近十六张支付凭证，以支持幂等重试。使用 `--ephemeral` 也会保留这些文件。

## 工作原理

每位访客都有自己的日程、性格和记忆。事件队列记录每位访客下一次行动的时间。1,000 名乘客中，深夜可能只有几人活跃，早高峰则可能有几百人同时活跃。

```mermaid
flowchart LR
    A{继续访问？} -->|是| E[选择符合条件的操作]
    E --> B[调用 API]
    B --> C[更新访客状态]
    C -->|等待一段时间| A
    A -->|否| D{永久流失？}
    D -->|否| F[安排下次访问]
    D -->|是| G[停止为该访客排程]
```

### 一名乘客的 API 调用过程

[公交场景](examples/transjakarta/entropy.yaml)中的以下两个操作通过线路 ID 关联。它们在 YAML 中的排列顺序不决定执行顺序。

```yaml
network:
  method: GET
  path: /routes
  category: discovery
  weight: 2
  capture:
    session.routes: "$.routes[*].id"
choose_route:
  method: GET
  path: /routes/${session.routes.preferred}
  category: discovery
  weight: 8
  requires: {session.routes: {exists: true}, session.destination: {exists: false}}
```

1. **检查条件。** 新会话还没有线路 ID。尽管 `choose_route` 的权重为 8，`requires` 仍会将它排除。乘客可以选择权重为 2 的 `network`。
2. **保存响应。** 如果选中 `network`，Entropy 就会发送 `GET /routes`，通过 `capture` 将返回的 ID 存入 `session.routes`。
3. **再次选择。** 如果乘客留下，`choose_route` 现在可以参与选择。选中后，`.preferred` 根据排名和兴趣选取已保存的 ID，随后发出类似 `GET /routes/6` 的请求。

乘客离开时，Entropy 清除会话数据。`memory` 中的值会保留到下次访问，例如[阅读场景](examples/reading/entropy.yaml)中的最近阅读记录。所有访客的个人决策共同决定接口调用频率和请求重叠的时间。Entropy 直接发送 HTTP 请求，不模拟浏览器渲染或前端 JavaScript 执行。

## 数学模型

Entropy 采用**基于智能体的模拟**。事件队列决定访客何时行动。访客可以自由选择时，先决定是否留下，再抽取可用操作。以下公式使用[默认行为配置](#配置访客行为)。

### 1. 确定可选操作

作息和访问时限可能要求访客等待或离开。正在执行的序列或待完成的身份验证可能直接决定下一个请求。加权抽取时，$A$ 表示符合条件的操作集合。集合外的操作得分为零。缺少线路 ID、冷却期未结束、达到重复次数上限、操作被阻止或前置条件未满足，都可能使操作不可用。

### 2. 计算操作得分和离开几率

对于每个操作 $i \in A$，Entropy 综合 YAML 权重 $w_i$、性格因素 $p_i$ 和调整倍数 $m_i$。疲劳度 $f$ 会降低所有操作的得分。

```math
s_i = \frac{w_i p_i m_i}{1 + f} e^{Q_{c(i)}}
```

新访客每项未指定的性格特征均独立采样自 Beta(2, 2)，均值为 0.5，方差为 0.05。画像中明确指定的值直接生效。已保存的访客保留原有特征。

默认情况下 $p_i=0.5+t$，其中 $t$ 是操作类别对应的性格特征，例如探索类操作对应好奇心。自定义偏好系数 $c_{ik}$ 会改用各项特征 $t_k$ 的加权和。

```math
p_i = \max\left(0,\ 1 + \sum_k c_{ik}(t_k - 0.5)\right)
```

$m_i$ 综合新鲜感、重复情况、注册状态和匹配的场景规则。符合当前目标的操作得分乘以 3。

访客为每个操作类别学习预期奖励 $Q$，初始值为零。基础得分 $W$ 为正时，效用为 $\ln W+Q$。温度为 1 时，调整后得分为 $W e^Q$。目标带来的三倍加成只通过 $W$ 计入一次。同一类别内比较操作时，共同的类别倍数会抵消。

离开几率与可用操作的数量和权重无关。挫败感 $r$ 和疲劳度 $f$ 会提高离开几率，参与度 $e$ 和注意力 $a$ 会降低它。注意力默认为 1。降至零时，作息会在抽取前中断访问。

```math
s_{\text{leave}} = \frac{(0.05 + r + f)(1.5 - e)}{a}
```

### 3. 将得分转换为概率

如果所有操作得分均为零，访客就会离开。否则，第一次抽取决定是否留下，第二次按得分比例选择操作。

```math
P(\text{stay}) = \frac{1}{1+s_{\text{leave}}},
\qquad P(i) = P(\text{stay})\frac{s_i}{\sum_{j \in A}s_j}
```

例如，`network` 和 `choose_route` 调整后的得分分别为 2 和 8。留下的乘客有 80% 的概率选择线路。如果留下的概率为 90%，选择线路的总概率就是 72%。同时将两项权重翻倍不会改变这些概率。

### 4. 根据响应更新状态

保存的响应值可以解锁操作或改变匹配的规则。距离上次决策经过 $m$ 分钟模拟时间后，疲劳度乘以 $2^{-m/15}$，挫败感乘以 $2^{-m/5}$。恢复过程跨次访问持续进行，暂停模拟时也会暂停。

每个完成的逻辑操作只更新一次所属类别，包括序列和并行页面。成功时奖励 $r=+1$，失败或场景定义的拒绝则为 $r=-1$，即使 HTTP 状态码为 200 也一样。身份验证请求和待处理的验证重试不改变奖励。

```math
Q' = Q + 0.3(r - Q)
```

$Q$ 保持在 −1 到 1 之间，学习结果跨访问和重新加载保留。旧世界以中性奖励开始。在后端重置后运行 `entropy reconcile` 会清除这些奖励。

完成一次逻辑操作会增加 0.03 的疲劳度。耐心为 $p$ 时，慢响应阈值为 $\tau=1+5p$ 秒。最后一个请求的实际耗时 $d$ 以秒计，即使低于阈值也会增加挫败感。失败另有惩罚。

```math
\Delta r = 0.2\ln(1+d/\tau) + \begin{cases}
0.6 - 0.4p & \text{on failure}, \\
0 & \text{on success}.
\end{cases}
```

完成逻辑操作后的思考时间服从对数正态分布，调整前的中位数为 3 秒，对数标准差为 0.7。Entropy 将其乘以（1.5 − 冲动程度）和（2 − 注意力），再把基础停顿限制在 0.25–60 秒模拟时间内。操作缓慢或失败时，额外增加 10 秒乘以更新后的挫败感。还可以根据响应中的数值字段增加有上限的停顿。

**这是马尔可夫链吗？** 刚完成同一操作的两名访客，下一步的选择概率可能不同。马尔可夫模型需要将相关历史、保存的值、性格、疲劳、挫败感和时间纳入状态。Entropy 每次抽取都会重新计算得分。

参见[选择与评分](internal/simulation/choose.go)、[响应处理](internal/simulation/http.go)和[事件调度](internal/jobs/job.go)的实现。

### 5. 根据兴趣和热度选择资源

当列表顺序代表热度时，在请求中使用 `/products/${session.ids.preferred}` 或 `$dataset.products.preferred.id`。排名从 1 开始，权重按 $(\mathrm{rank}+1)^{-1.15}$ 递减。访客保存的随机种子决定一组固定的偏好类别，这些类别获得四倍权重。选择时依次使用可用的 `category`、`id`、标量值或位置。用 `.random` 可以均匀抽取。每次出现都会独立抽取。

### 6. 安排回访

默认回访候选时间服从威布尔分布，形状参数为 0.8，尺度参数为 `(5 - 4 × engagement) / (1 + habit)` 小时。每次完成访问，习惯强度向满值靠近剩余差距的 20%。每经过七个模拟日，习惯强度减半。清醒时段中点的候选时间被接受的概率是两端的两倍。睡眠会将回访推迟到下一个清醒时段的前四分之一，并加入最多十分钟的随机偏移。显式指定 `return_interval` 时，先在 50%–150% 之间均匀取值，再根据睡眠和作息调整。作息中指定的间隔优先。

画像中的 `churn: 0.02` 将访问后永久流失的基础概率设为 2%，默认为零。挫败感提高流失几率，习惯和正满意度降低它。每次获得类别奖励后，满意度向 +1 或 −1 靠近剩余距离的 10%。流失的访客在重启后仍保留在访客列表中，没有下次访问时间，直到执行协调或重置操作。

## 配置访客行为

建议先使用默认值。将需要的键合并到已有的 `simulation` 中。下例将停顿中位数加倍，并将学习率减半。

```yaml
simulation:
  behavior:
    think_median: 6s
    learning_rate: 0.15
```

| `simulation.behavior` 下的键 | 默认值 | 作用 |
| --- | --- | --- |
| `think_median` | `3s` | 性格和作息调整前的基础停顿中位数，范围为 250ms 至 1m。 |
| `think_spread` | `0.7` | 对数标准差，范围为 0–5。零表示基础停顿无随机变化。 |
| `leave_odds` | `0.05` | 非负的初始离开几率。中性访客的离开概率为 0.05 / 1.05 ≈ 4.8%。 |
| `fatigue_half_life` | `15m` | 疲劳度减半所需的模拟时间。 |
| `frustration_half_life` | `5m` | 挫败感减半所需的模拟时间。 |
| `learning_rate` | `0.3` | 每完成一次操作，预期奖励向最新类别奖励靠近的差距比例。 |
| `habit_rate` | `0.2` | 每次访问结束时，习惯强度向满值靠近的差距比例。 |
| `habit_half_life` | `168h` | 习惯强度减半所需的模拟时间。 |
| `zipf_exponent` | `1.15` | 值越高，`.preferred` 越倾向于靠前的行。范围为 1.01–5。 |

半衰期必须为正。学习率和习惯增长率在 0 到 1 之间。设为零会停止新增更新并保留已有值。习惯仍会衰减。

### 单独设置一个操作

将 `think_time` 放在与 `method` 和 `path` 相同的层级。基础中位数和离散程度可以分别覆盖。要根据响应增加时间，需同时提供 `from`、`multiplier` 和 `cap`。

```yaml
inspect:
  method: GET
  path: /preview
  think_time:
    median: 2s
    spread: 0
    from: $.data.duration_seconds
    multiplier: 0.8
    cap: 10m
```

假设 API 返回 `{"data":{"duration_seconds":100}}`。冲动程度为 0.5、注意力为 1 时，基础停顿为 2 秒。响应额外增加 100 × 0.8 = 80 秒。在 10× 速度下，若响应迅速且成功、剩余访问时间充足且没有 `Retry-After` 响应头，访客实际等待 **8.2 秒**。其他访客在此期间可以继续行动。

- 乘数必须为正，单位为每单位数值对应的模拟秒数。上限仅适用于额外停顿，必须大于零且不超过 24h。
- 只有成功的最终响应可以增加时间。字段缺失、非数值或非正数都不会增加时间。另见[慢响应和失败的影响](#4-根据响应更新状态)。
- 序列或重复操作的时间配置放在父级。并行组可以覆盖基础停顿，但没有可供 `from` 使用的单一最终响应。

**正在迁移阅读场景？** 指标现在只记录观测值。如果之前依靠 `words` 隐式增加时间，请在操作中添加 `think_time: {from: $.words, multiplier: 0.192, cap: 30m}`。[阅读示例](examples/reading/entropy.yaml)展示了如何分别记录指标和配置停顿。

### 离线校准

用两个独立时段的匿名观测数据分别训练和验证模型。没有可比数据时，保留默认值或明确设置假设。可将以下示例保存为 `../stats.yaml`。

```yaml
training:   {p50: 5s, p95: 12s, leave_rate: 0.10}
validation: {p50: 5.1s, p95: 13s, leave_rate: 0.11}
```

- **停顿时长**从响应完成算到下一次决策。使用中性条件，即冲动程度 0.5、注意力 1。排除单独配置的操作、额外延迟以及因访问时限而缩短的停顿。两个时段都必须满足 `250ms < p50 <= p95 < 1m`。
- **离开率**为可选项。用主动离开次数除以符合条件的决策次数，排除强制离开。参与度为 0.5，注意力为 1，疲劳度和挫败感均为零。两个时段都要提供 `[0, 1)` 内的小数，或同时省略。

在仓库根目录用商店场景试运行。

```sh
./entropy calibrate --config examples/shop/entropy.yaml --stats ../stats.yaml
```

Entropy 根据训练数据的分位数拟合 `think_median` 和 `think_spread`，并将可选的离开率转换为 `leave_odds`。用验证时段与当前默认值比较，误差越小越好。

| 验证指标 | 商店默认值 | 示例拟合结果 |
| --- | ---: | ---: |
| p50 和 p95 的平均绝对对数误差 | 0.4228 | 0.0499 |
| 离开概率的绝对误差 | 6.24 个百分点 | 1.00 个百分点 |

时间拟合改善时，命令会同时输出两项时间设置。离开几率单独推荐。将建议合并到现有的 `simulation.behavior` 中，然后运行 `./entropy validate --config entropy.yaml`。单个操作的设置仍然优先。

校准只读取本地文件，不发送流量、打开模拟世界或改写 YAML。它只评估中性条件下的时间和离开模型。学习、留存、热度和转化需要单独检查。

## 控制台

**概览**显示活跃访客数量、下一次决策时间和 API 响应速度。

![公交模拟的决策计划、请求量和延迟百分位数](.github/images/overview.png)

**比较运行**可用于查看吞吐量变化时 P95 延迟是否也发生变化。截图使用了加速时间，示例 API 运行在另一个本地端口上。

![按请求速率和 P95 延迟比较两次公交模拟](.github/images/compare.png)

## 示例

| 场景 | 观察内容 |
| --- | --- |
| [TransJakarta](examples/transjakarta/entropy.yaml) | 上班族、学生和夜间乘客 |
| [商店](examples/shop/entropy.yaml) | 商品排名偏好、身份验证和结账 |
| [阅读](examples/reading/entropy.yaml) | 根据响应停顿和跨次访问记忆 |
| [报告](examples/report/entropy.yaml) | 并行加载独立面板 |
| [序列](examples/sequence/entropy.yaml) | 串联和重复请求 |
| [日常作息](examples/time/entropy.yaml) | 日程对活动的影响 |

## 文档

在控制台打开**帮助 → 文档**，查看操作指南、决策公式以及 YAML、API 和 CLI 参考。运行 `./entropy dry-run --config examples/shop/entropy.yaml` 可离线预览场景。

## 技术栈

Entropy 以单个 Go 可执行文件发布，内嵌控制台，将模拟数据保存在本地磁盘。运行模拟无需 Node.js 进程或独立数据库服务器。

| 模块 | 技术 | 用途 |
| --- | --- | --- |
| CLI 和 HTTP | Go 1.27.1、`flag`、`net/http`、`encoding/json` | 解析命令、发送访客请求并提供控制台 API。 |
| 模拟 | Go 协程、通道、`container/heap`、`x/sync/errgroup` | 并发创建访客，按时间调度决策。 |
| 场景 | YAML、`go.yaml.in/yaml/v3` | 加载和编辑画像、作息、操作和响应规则。 |
| 存储 | Pebble v2 | 跨次运行保留访客状态、待写入数据和事件历史。 |
| 控制台 | JavaScript、JSX、React 19、React DOM | 显示模拟控件、配置编辑器、报告和内置指南。 |
| 可视化 | Recharts、D3 Time、SVG | 绘制指标、按时间分组事件并展示交互式访客旅程。 |
| 设计 | Tailwind CSS 4、Lucide React、Bricolage Grotesque | 使用工具类、图标和 Google Fonts 提供的字体设计界面。 |
| 构建 | Node.js 24、npm、esbuild、Tailwind CLI、Go embed | 打包 JavaScript、编译 CSS 并嵌入控制台。 |
| 测试与持续集成 | GitHub Actions、Node.js 测试运行器、Go testing、竞态检测器、`go vet` | 检查前端资源、验证场景并测试并发与崩溃恢复。 |

依赖见 [go.mod](go.mod) 和 [package.json](internal/dashboard/web/package.json)，自动检查见 [Entropy CI](.github/workflows/test.yml)。

## 开发

修改控制台后，请先重新构建前端资源，再编译 Go。

```sh
cd internal/dashboard/web
npm ci
npm test
npm run build
cd ../../..
```

运行集成测试前，请停止占用 8080 端口的控制台。

```sh
go test ./...
go build -o entropy ./cmd/entropy
```

## 许可证

Entropy 使用 [MIT 许可证](LICENSE) 发布。
