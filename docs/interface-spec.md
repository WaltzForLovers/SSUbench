# SSUbench interface specification

Status: implemented local browser workflow, 2026-12-19. The application includes authentication, task browsing and creation, bids, assignment, work submission, payment history, profile names, balance reservations, draft editing, work filters and counts, and responsive navigation. The sections below document the visual design and future refinements.

## Product idea

SSUbench is a small marketplace for tasks paid in demonstration points. The interface should answer three questions without making the user search: **What is this task? What state is it in? What do I need to do next?** The visual tone is a calm workbench: clear, trustworthy, and useful for reading descriptions and comparing bids.

The first interface is in Russian. Text must support longer translated labels later. Points are always labeled `баллов`, never shown with a currency symbol. No real-money visual metaphors such as bank cards, cash illustrations, or withdrawal buttons.

## Visual system

### Palette

| Token | Hex | Use |
| --- | --- | --- |
| `canvas` | `#F5F7FA` | Page background |
| `surface` | `#FFFFFF` | Cards, forms, navigation |
| `surface-muted` | `#EDF1F6` | Inset areas and inactive controls |
| `ink` | `#172238` | Main text and headings |
| `ink-muted` | `#5D6A7E` | Metadata and secondary text |
| `line` | `#DDE3EB` | Borders and dividers |
| `brand` | `#3155D9` | Primary actions, links, focus accents |
| `brand-hover` | `#2444B8` | Primary action hover |
| `brand-soft` | `#E9EEFF` | Selected navigation and highlights |
| `success` | `#087F64` | Paid/accepted state |
| `success-soft` | `#E5F5EF` | Success badges |
| `warning` | `#986000` | Action needed and review state |
| `warning-soft` | `#FFF2D6` | Warning badges |
| `danger` | `#B9363E` | Destructive actions and errors |
| `danger-soft` | `#FCEBED` | Error notices |

White is the primary reading surface. Blue is reserved for links and the main action. Status chips include text and an icon, so color is never the only signal. Avoid gradients, glass effects, photographs, and decorative dashboards. A simple logo can combine the wordmark `SSUbench` with a small four-square mark resembling a task board; no mascot is required.

### Type, spacing, and shapes

- UI font: `Inter` with system sans-serif fallback; use 14 px for body, 16 px for primary reading text, 20–28 px for headings. Task descriptions use a comfortable 1.55 line height.
- Scale: 4, 8, 12, 16, 24, 32, 48 px. Cards use 20–24 px padding on desktop and 16 px on mobile.
- Controls: 40–44 px high; mobile primary targets at least 44 px. Card radius 12 px, input/button radius 8 px, pill badges fully rounded.
- Borders define cards; shadows are used only for floating menus and dialogs. No permanent heavy card shadows.
- Focus: visible 2 px blue outline with 2 px offset. Keyboard order follows visual order.
- Icons: one consistent outline set, paired with labels for navigation and important actions. Use restrained motion (150–200 ms) and respect reduced-motion settings.

## Layout

### Desktop, width 1100 px and above

The app has a 232 px sidebar, a 64 px top bar, and a content area up to 1120 px. The sidebar contains the logo, role-specific navigation, and a bottom profile entry. The top bar contains page title, the current balance, and the account menu. Main content starts 32 px from the shell edges.

Task feeds use a main column of roughly 720–780 px and a 260–300 px filter/help rail. Task detail uses a reading column and a 280 px action panel. The action panel can remain sticky while the description scrolls; it must not cover the footer or form errors. On a 900–1099 px screen, hide the right rail and use a 72 px icon sidebar with visible tooltips.

```text
┌────────────────────┬─────────────────────────────────────────────────────────┐
│ SSUbench           │ Page title                          1 000 баллов   ○   │
│                    ├─────────────────────────────────────────────────────────┤
│ Обзор              │                                                         │
│ Задания            │ Main content (list / detail / form)    Context / action │
│ Моя работа         │                                                         │
│ Баллы              │                                                         │
│                    │                                                         │
│ Профиль            │                                                         │
└────────────────────┴─────────────────────────────────────────────────────────┘
```

### Mobile, below 768 px

Use a 56 px top bar with page title and balance access, a single content column with 16 px side margins, and a fixed bottom navigation with three items: `Задания`, `Моя работа`, `Профиль`. Balance and payment history live inside Profile on mobile. Show a sticky bottom action only on task detail when an action is available; leave room for the bottom navigation and the safe area. Filters open in a sheet. Dialogs that require reading or input become full-screen panels. Do not use horizontal scrolling for cards or tables.

Between 768 and 1099 px, use a compact sidebar and single-column content. At all widths, text and form fields must reflow without truncating the task title or hiding the reward.

## Information architecture

### Public

| Screen | Purpose | Primary action |
| --- | --- | --- |
| Landing | Explain how tasks and points work in three steps; show an example task card | `Начать` |
| Registration | Email, password, role selection with a plain-language role explanation | `Создать аккаунт` |
| Sign-in | Email and password | `Войти` |

The landing page may show a static example. The current API requires authentication for live task listings, so it must not imply public access to real tasks.

### Customer

| Screen | Content | Primary action |
| --- | --- | --- |
| Overview | Attention queue: bids to review, work awaiting confirmation; short summary of active tasks | Contextual next action |
| My tasks | Tabs: `Требуют внимания`, `Опубликованы`, `В работе`, `Завершены`; task cards with reward, status, bid count | `Создать задание` |
| New task | Title, description with guidance, fixed point reward; save draft and review before publishing | `Сохранить черновик` |
| Task detail | Header, reward, status timeline, description, bids or assigned executor, state-specific action panel | Publish / choose / confirm |
| Points | Balance and payment history with task links | None |

### Executor

| Screen | Content | Primary action |
| --- | --- | --- |
| Browse tasks | Published tasks as readable rows; reward, title, preview, publication time | Open task |
| Task detail | Full description, reward, current state, own bid status, bid form if eligible | `Откликнуться` |
| My work | Tabs: `Отклики`, `В работе`, `Ждут подтверждения`, `Оплачено` | Open task / mark ready |
| Points | Balance and incoming payments | None |

### Admin

Keep the first admin surface utilitarian: user list with email, role, blocked status, and block/unblock actions. Display a confirmation dialog with the user email. No task moderation or payment controls are implied by the present API.

## Key components

### Task card

1. Status chip and relative publication time at the top.
2. Title, max two lines in list view; full title in detail.
3. Two-line description preview, never used instead of the full text.
4. Bottom row: reward in points; bid count when supported; one context action.

No stock photos or random illustrations on cards. They would take space from the information users need to compare tasks.

### Task detail

- Top: breadcrumbs, title, status chip, reward.
- Main column: full description, timeline (`Создано → Опубликовано → Исполнитель выбран → Работа готова → Оплачено`) with only applicable steps active, then bids or work result.
- Action panel: one main action, a short explanation of its consequence, and secondary action if valid. For payment confirmation, show the reward, current balance, resulting balance, and an explicit confirmation button.
- If no action is allowed, explain the current wait (`Ожидаем решения заказчика`) instead of showing a disabled button without context.

### Bid card

Show display name, short profile summary when available, application time, and full bid comment. The customer gets one `Выбрать исполнителя` button per pending bid. The selected bid is highlighted; rejected bids are clearly labeled. Avoid ranking people by fabricated scores or showing placeholder stars.

### Balance

Use a simple number and transaction list. Each transaction has task title, date, direction, and signed amount (`−300` / `+300 баллов`). Add a short note that points are for use inside SSUbench and have no cash value. No deposit or withdrawal controls.

## State-specific actions

| Task state | Customer sees | Executor sees |
| --- | --- | --- |
| `draft` | Edit/review and publish; cancel | Hidden |
| `published` | Bids and select action; cancel | Description and bid form, or own pending bid |
| `in_progress` | Assigned executor and waiting state | `Отметить работу готовой` for assigned executor |
| `awaiting_confirmation` | Work result and `Подтвердить и перевести N баллов` | Waiting for customer confirmation |
| `paid` | Payment record and read-only timeline | Earned points and read-only timeline |
| `cancelled` | Cancellation state | Read-only state if previously visible |

After every mutation, update both the task and balance from the server. If another request changed the state, show the new state and a short explanation, rather than retrying the previous action automatically.

## Feedback and edge cases

- Loading: skeletons only for page-level loads; buttons show a spinner and remain disabled while a mutation is pending.
- Empty states: explain why the list is empty and give one useful action (`Создать задание`, `Смотреть задания`).
- Errors: keep the user's form values, show field-level validation near inputs, and show a short global message for network failures.
- Destructive actions: cancellation and account blocking require confirmation. Payment confirmation states the exact point transfer.
- Authentication: an expired or blocked session clears local credentials and redirects to sign-in with a concise message.
- Accessibility: form labels, semantic headings, visible focus, keyboard-operable dialogs, sufficient text contrast, and no information conveyed by color alone.

## Implementation status

| Area | Implemented behavior | Next improvement |
| --- | --- | --- |
| My work | Server-side filters, exact counts, and 20 records per page | Saved filters in the URL |
| Browse | Server-side `published` filter and 20 records per page | Search and sort |
| Bid comparison | Executor display name and comment | Richer profile summary |
| Work review | Required result note and optional result URL; visible to task participants | Attachments and revision requests |
| Reward certainty | Atomic reservation on bid acceptance; available and reserved balances | Reservation expiry or cancellation policy |
| Draft editing | Create, update, publish, and cancel | Autosave if user testing shows a need |

## Validation and next checks

The customer and executor screens were checked with the local demo on desktop and mobile. HTTP integration tests cover the complete task flow, invalid draft fields, ownership, filtering beyond the first page, and concurrent point reservations. The README contains screenshots from the seeded demo. Future interface changes should recheck keyboard access, empty states, and form errors on both screen sizes.
