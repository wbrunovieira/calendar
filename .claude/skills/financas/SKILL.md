---
name: financas
description: Financial system (calendar-finances). Use ALWAYS when the user asks to POST/register/execute a transaction, confirm PENDING or OVERDUE entries, pay/confirm an invoice, reconcile an account against the bank, check a balance, or touch recurrences. Carries profile/account/category IDs, auth, and the golden rule (balance = strict sum of transactions; never patch a balance). Writes ALWAYS via the API, never SQL.
---

# Calendar Finances — API (production)

How to create/confirm/query transactions safely. **For writes, ALWAYS the API** (it recalculates the balance, processes recurrence, updates the invoice). Direct SQL is for reads or category labels only — never for posting entries.

Account and category names below are kept in Portuguese on purpose: they are the
literal labels stored in the database, and translating them would break lookups.

## ⚠️ Where you run — the finances agent lives in a git worktree
Two Claude agents work this repo in parallel, in separate terminal tabs. A git
checkout has **one HEAD per working directory**, so if both share a directory,
`git checkout` by one silently moves the other onto a foreign branch. The terminal
emulator is irrelevant — separate Warp tabs, iTerm, or tmux all hit the same
`.git/HEAD`. The fix is a **separate working directory**, via `git worktree`.

| Agent | Working directory | Owns |
|---|---|---|
| calendar | `~/projects/calendar` (main checkout) | `calendar-core`, `calendar-frontend`, the local Docker stack |
| **finances (you)** | **`~/projects/calendar-finances`** (worktree) | `calendar-finances`, `finances-frontend`, production transactions |

Both directories share one `.git` (4.8 MB — the bulk of the 3.2 GB is
`node_modules`), so branches, remotes and fetches are common; only HEAD is
independent.

**Rules while working here:**
- **Run every git command from `~/projects/calendar-finances`.** Never `git checkout`
  in the main checkout — that is the other agent's HEAD.
- A branch checked out in one worktree **cannot** be checked out in the other. That
  is the guard rail doing its job, not a bug.
- **Do not run `docker-compose up` from the worktree.** `container_name` is pinned in
  the compose file, so it collides with the shared stack; the local stack belongs to
  the main checkout. Go tests don't need it (`go test ./...` runs locally against fake
  repositories), and production work goes over SSH anyway.
- `.env`, `.env.test` and `services/calendar-finances/.env` are **symlinks** to the
  main checkout — one file, edited in either place. They are gitignored, so a fresh
  worktree has to relink them.
- The agent memory directory is keyed by the working directory path, so
  `~/.claude/projects/-Users-brunovieira-projects-calendar-finances/memory` is a
  symlink to the main project's `memory/`. Both agents therefore share memory —
  see [[agent-split-calendar-vs-finances]] for who owns which file.

**Recreating the worktree from scratch** (e.g. after a machine wipe):
```bash
git -C ~/projects/calendar worktree add ~/projects/calendar-finances <branch>
ln -sfn ~/projects/calendar/.env                            ~/projects/calendar-finances/.env
ln -sfn ~/projects/calendar/.env.test                       ~/projects/calendar-finances/.env.test
ln -sfn ~/projects/calendar/services/calendar-finances/.env ~/projects/calendar-finances/services/calendar-finances/.env
ln -sfn ~/.claude/projects/-Users-brunovieira-projects-calendar/memory \
        ~/.claude/projects/-Users-brunovieira-projects-calendar-finances/memory
cd ~/projects/calendar-finances/services/finances-frontend && npm ci
```

## ⚠️ GOLDEN RULE — the balance is a result, never a target
This is a financial system: **the balance must represent STRICTLY the sum/subtraction of the transactions.**
- **NEVER "patch" the balance** directly (not via the recalc API, not via SQL, not by editing `currentBalance`).
- If the system balance **does not match** the bank → **do not adjust the balance**. The difference is always a **missing, duplicated or wrong transaction**.
- **Hunt the fix down in the transactions, TOGETHER with the user** — work out which entry is missing/wrong, show the difference, and only post/correct the transaction after confirming with them.
- E.g.: system 931.78 vs bank 933.74 → difference +1.96 = unposted interest → post the interest (INCOME), don't touch the balance.
- The balance recalc (`/bank-accounts/{id}/recalculate-balance`) only **recomputes from the transactions** — use it to fix a derived balance, never to force a value.
- **It refuses accounts priced by quotas** (stocks, FIIs, crypto): their balance is `quotas × quote`, owned by the price sync, and recomputing it from transactions would wipe the position's market value. The response says so — `"skipped": true` with a `reason`. An unchanged balance there is **not** a confirmation that the balance is right; check `skipped` before concluding anything during a reconciliation.

## Access / auth
- **Internal API, no token**, on the VPS. Reach it over SSH:
  ```bash
  ssh -i ~/.ssh/id_rsa root@45.90.123.190 "curl -s http://127.0.0.1:3335/api/v1/<route>"
  ```
- Base URL: `http://127.0.0.1:3335/api/v1`
- Filter SSH noise out of pipes: `| grep -vE "WARNING|post-quantum|decrypt later|openssh"`
- Responses: `{"data": ...}`. POST/PUT send JSON with `-X POST -H 'Content-Type: application/json' -d '{...}'`.

## Profiles
| Profile | ID | Type |
|---|---|---|
| Bruno Pessoal | `259866ac-6f74-4f7f-98b3-9a4896fb6758` | PERSONAL |
| WB Digital Solutions | `268b1f32-fe80-4293-9d03-87f1c63317b9` | BUSINESS |

## Accounts — Bruno Pessoal
Default account (checking) = **Mercado Pago** `6882e83a-b4fb-4cd5-b364-e0cfa61a90c3`.
| Account | ID | Type |
|---|---|---|
| Mercado Pago | `6882e83a-b4fb-4cd5-b364-e0cfa61a90c3` | CHECKING |
| Nubank | `2e9875d5-49be-4b0f-b1ef-c9adb421f42a` | CHECKING |
| Wise (BRL) | `62b5726d-1efb-44df-8210-cba0a6a4d4b2` | CHECKING |
| Wise (EUR) | `cfa39f00-540b-4951-a511-76f4276b1761` | CHECKING (EUR) |
| Wise (USD) | `d8199fe6-efd5-4978-990b-f89a00f7fa8c` | CHECKING (USD) |
| Cartão Pessoal Nubank | `00e3c475-d21f-43f5-89ba-399d312c5095` | CREDIT_CARD |
| Cartão Mercado Pago | `73567965-1f0b-4d2e-868a-b1cfdc05fbbd` | CREDIT_CARD |
| Cartão Carrefour | fecha 7, vence 12, limite 1.150 | CREDIT_CARD |
| Cartão DM Visa | fecha 10, vence 16, limite 1.440 | CREDIT_CARD |
| Conta DM | ag 0001, cc 497369-6, ligada ao DM Visa | CHECKING |
| Caixinha Mercado Pago | `b7c6aba6-df07-4a70-be56-2676541ada58` | INVESTMENT |
| Caixinha Nubank Pessoal | `c1f6172e-f3d9-4756-9f02-cb212f934fcd` | INVESTMENT |
| Binance (spot) | `cada06d0-d4cb-4a0e-b600-77bc589729a1` | EXCHANGE |
| (FIIs HGLG11/KNCR11/XPML11/KNRI11/SNAG11/CPTS11, CDBs, Clear, Binance crypto) | — | INVESTMENT |

## Accounts — WB Digital Solutions
| Account | ID | Type |
|---|---|---|
| Nubank Juridica | `22296070-8ef1-44e5-90b2-d7c92a87dba3` | CHECKING |
| Mercado Pago Juridica | `1fc0cae2-3020-4f59-8e5f-ae2a69482f6b` | CHECKING |
| Conta corrente de socio | `7fb941b2-fa56-47b0-b61a-13aac7ba438a` | CHECKING |
| Nubank Juridica Cartão | `174c6a9c-1b68-4a76-88d3-7cae3f1cf069` | CREDIT_CARD |
| Caixinha Nubank Juridica | `056a334a-bc51-4749-8668-34a14ca2adfc` | INVESTMENT |

## Most-used categories — Bruno Pessoal
Streaming/IPTV `5441f3b1-7da0-4221-b260-b650efd6dba3` · Supermercado `e2f502a3-75a2-43f4-ba17-91105430783d` · Restaurante `fc5b2f6c-14b9-4a94-97b8-3b951dbd9244` · iFood `70a21cf2-1ea8-4bb9-93be-86a506adaae4` · Aluguel `2ed8988c-323c-437b-8ba3-90e0b4777866` · Contas `95b71fc6-e4c2-494d-8444-bfd020aed939` · Celular `cf992387-1dd2-474e-a69f-fe3681c7d802` · Uber `e6d7b8da-6c89-49e4-9b4c-f5b85c4fb236` · Combustível `97fb6741-1892-48dd-8a7b-934629fba215` · Saúde `614c3479-7122-44e3-b618-044cb33f971b` · Academia `6e7248c0-3558-4298-9f7c-1e7866ef217f` · Lazer `b9f169f5-cd51-4ff8-8352-18d8f37ff32d` · Rendimentos (INCOME) `ee4c3034-b0dc-4e18-872f-411c9dbbd65c` · Salário (INCOME) `5848835b-352e-4ffe-b7cc-d21b90af3f51` · Transferências (TRANSFER) `9e89e8d6-cba1-48bf-aee3-70f14473acb8`.

## Most-used categories — WB
Receitas (INCOME) `8985a57a-e567-4016-b849-7fde3afe8f82` (Projetos/Servicos `520eb116-…`, Manutencao Mensal `c59f94be-…`, Aporte Socio `f8ac5b09-…`, Rendimentos Caixinha `da34a431-…`) · Despesas com Pessoal `6f08588f-…` (Pró-labore `63d95c6d-…`) · Infraestrutura `e6b897fe-…` (Software/SaaS `2ef99342-…`, Servidores `91dce52f-…`, Telefonia `216551dc-…`) · Marketing `377c50a5-…` · Taxas/Impostos `e37eae51-…` · Cursos/Capacitacao `51420c96-…` · Recrutamento/Freelancers `a4af3432-…` · Transporte `2996e140-…` (Uber `645d3a43-…`).

> **Full IDs can change** — for the current list:
> `curl -s ".../categories?profileId=<id>"` and `.../bank-accounts?profileId=<id>`.

## Querying
```bash
# pending/overdue (PLANNED)
curl -s ".../transactions?profileId=<PID>&status=PLANNED&pageSize=100"
# transactions for a period — CAREFUL: /transactions uses occurredFrom/occurredTo (NOT from/to)
curl -s ".../transactions?profileId=<PID>&bankAccountId=<ACC>&occurredFrom=2026-06-01&occurredTo=2026-06-30&pageSize=200"
# (from/to only work on /transactions/expense-analysis and /financial-summary)
# account balances
curl -s ".../bank-accounts?profileId=<PID>"   # currentBalance field
```
Possible statuses: **PLANNED · CONFIRMED · CANCELLED**. Types: **INCOME · EXPENSE · TRANSFER**.

## Confirming a pending/overdue entry (the "Confirmar" button)
The right way to "execute" an overdue recurrence that already exists as PLANNED:
```bash
ssh -i ~/.ssh/id_rsa root@45.90.123.190 "curl -s -X PUT \
  http://127.0.0.1:3335/api/v1/transactions/<TX_ID>/status \
  -H 'Content-Type: application/json' \
  -d '{\"status\":\"CONFIRMED\",\"occurredOn\":\"2026-06-23\"}'"
```
- `occurredOn` = the real payment date (not the planned one). It recalculates the account balance.

## Creating a new transaction
```bash
ssh -i ~/.ssh/id_rsa root@45.90.123.190 "curl -s -X POST \
  http://127.0.0.1:3335/api/v1/transactions \
  -H 'Content-Type: application/json' \
  -d '{
    \"profileId\":\"259866ac-6f74-4f7f-98b3-9a4896fb6758\",
    \"bankAccountId\":\"6882e83a-b4fb-4cd5-b364-e0cfa61a90c3\",
    \"categoryId\":\"5441f3b1-7da0-4221-b260-b650efd6dba3\",
    \"type\":\"EXPENSE\",
    \"amount\":25.00,
    \"currency\":\"BRL\",
    \"description\":\"IPTV\",
    \"occurredOn\":\"2026-06-23\",
    \"status\":\"CONFIRMED\"
  }'"
```
Required fields: `profileId, bankAccountId, categoryId, type, amount, currency(BRL), description, occurredOn`; `status` (defaults to PLANNED → send CONFIRMED to settle it right away); optional `notes, dueOn, reminderOn, destinationAccountId` (transfer), `installmentNumber/Total` (installments).

## Transfers (between accounts)
**There is no dedicated route.** A transfer is `POST /transactions` with `type=TRANSFER` + `destinationAccountId`. The behaviour **changes with the profiles involved** (balances only move when `status=CONFIRMED`):

**Same profile** → creates **1 `TRANSFER` transaction**. Debits the source, credits the destination. If `categoryId` is sent it must be a TRANSFER-type category (e.g. Transferências pessoal `9e89e8d6-...`); it is optional.
```bash
# withdrawal from the savings pot to checking, same profile
-d '{"profileId":"<PID>","bankAccountId":"<SOURCE>","destinationAccountId":"<DESTINATION>",
  "type":"TRANSFER","status":"CONFIRMED","amount":1170,"currency":"BRL",
  "description":"Dinheiro retirado","occurredOn":"2026-07-05"}'
```
⚠️ If the **source is a credit card**, the balance does NOT move (credit-card guard) — only the destination is credited.

**Cross-profile** (e.g. Bruno Pessoal's MP → WB's Nubank Jurídica) → creates **2 linked transactions** (`linkedTransactionId`):
- the source becomes an **EXPENSE** on the source profile (`categoryId` optional; if sent it must be EXPENSE);
- the destination becomes an **INCOME** on the destination profile, using **`destinationCategoryId` (REQUIRED**, an INCOME category of the destination profile).
```bash
# personal -> WB contribution: EXPENSE Empréstimos (personal) + INCOME Aporte Sócio (WB)
-d '{"profileId":"259866ac-...","bankAccountId":"6882e83a-...(MP)",
  "destinationAccountId":"22296070-...(Nubank Jur)",
  "categoryId":"d359a66d-...(Empréstimos, EXPENSE personal)",
  "destinationCategoryId":"f8ac5b09-8647-4004-adf2-ba63dd5683e8 (Aporte Socio, INCOME WB)",
  "type":"TRANSFER","status":"CONFIRMED","amount":770,"currency":"BRL",
  "description":"Aporte WB Digital (via MP)","occurredOn":"2026-07-05"}'
```
The POST returns only the source transaction (with `linkedTransactionId` pointing at the destination's INCOME).

## Editing a transaction (PUT /transactions/{id})
`PUT /transactions/{id}` is a **FULL REPLACE** — omitted fields are **zeroed/wiped** (including `categoryId` and `notes`). To change only the amount: GET the current object and **resend every field that is set** (`bankAccountId, categoryId, type, status, amount, currency, description, occurredOn`), changing only `amount`. Keep `bankAccountId` and `occurredOn` unchanged so the invoice link is not recomputed. The invoice total is derived on read (recalculated from the sum of its transactions), so it reflects the change on the next GET by itself.

## Selling a quota position — FII / stocks (POST /bank-accounts/{id}/sell)
A quota-based position (FII, stock, fund — an INVESTMENT account with `numberOfQuotas`) is sold through a **dedicated route**, not a manual transaction. `{id}` is the **position account** (e.g. SNAG11), NOT the broker cash account.
```bash
# sell all 120 SNAG11 quotas at R$9.84 (2026-07-30)
ssh -i ~/.ssh/id_rsa root@45.90.123.190 "curl -s -X POST \
  http://127.0.0.1:3335/api/v1/bank-accounts/<POSITION_ID>/sell \
  -H 'Content-Type: application/json' \
  -d '{\"quantity\":120,\"unitPrice\":9.84,\"occurredOn\":\"2026-07-30\"}'"
```
What it does, in one call:
- reduces the position's `numberOfQuotas` (a **full sell zeroes it** and closes the position); the remainder is re-marked at the current quota price;
- **credits the linked cash account** (`LinkedAccountID` — the broker cash, e.g. Clear) with `proceeds = quantity × unitPrice`, as a **CONFIRMED TRANSFER** transaction (position → cash), described `Venda <TICKER> - <N> cotas @ R$<preco>`. So it stays out of income/expense reports.
- returns `{ data: { account, transaction } }`.

Errors: unknown account → **404**; oversell / no quotas / not linked / bad input → **400**.

**The money stops at the broker cash account.** Getting it to a bank is a **separate** same-profile `TRANSFER` (e.g. Clear → Mercado Pago), which you register/confirm yourself — the sell route does not touch the bank.

⚠️ **Tax is NOT computed** — the model stores no average cost, so this route can't figure realized profit/DARF. FII/FIAGRO capital gains are **20% via DARF (código 6015)**, no R$20k exemption; compute it by hand from the broker's average price and the sale price.

## "Is everything right?" — ask the system, not yourself

```bash
curl -s ".../health/invariants"     # {"ok": true/false, ...}
```
`ok: true` means every derived number agrees with the transactions behind it. When it
is false, the payload names the drift with both figures. Five categories:

| category | what it means |
|---|---|
| `accountDrifts` | stored balance ≠ sum of transactions |
| `invoiceDrifts` | a bill's stored total ≠ the lines linked to it |
| `cycleDrifts` | two cycles overlap, or a day belongs to no bill (a purchase there is orphaned) |
| `installmentDrifts` | a plan with a part missing or duplicated |
| `paymentDrifts` | a bill records more paid than it is worth |

**A drift carrying a `note` is expected and does NOT set `ok: false`.** Three notes
exist, all real: a position priced by quotas tracks market quotes rather than
transactions; a credit card's stored balance is a snapshot of the last invoice
payment; and an issuer rounds its own "total a pagar", so a cent or two cannot be
reproduced by summing the lines. **Do not chase a noted drift** — an alarm nobody can
clear is an alarm everybody learns to ignore.

Repair routes, in the order they are usually needed:
```bash
# a card's cycles do not tile its timeline (gaps/overlaps)
curl -s ".../bank-accounts/{cardId}/invoice-cycles/plan"                     # GET, dry
curl -s -X POST ".../bank-accounts/{cardId}/invoice-cycles/apply?referenceDate=2026-01-01&referenceDate=2026-02-01"
# charges on the card that belong to no bill
curl -s -X POST ".../bank-accounts/{cardId}/invoice-cycles/reattach"         # DRY RUN by default
```

## Invoice payments: one payment = ONE row

The canonical shape, and the one 24 of 31 real payments use:

> a **`TRANSFER` on the account that paid**, with `destinationAccountId` = the card
> and `paidInvoiceId` = the bill.

That single row debits the account, credits the card (the balance query credits a
TRANSFER's destination) and tells the bill how much was settled — and stays out of
income/expense, which is why `POST /invoices/{id}/pay` creates it instead of an
EXPENSE+INCOME pair (a pair "polluted the monthly cashflow everywhere").

**Two rows for one event is how a card gets credited twice.** One row cannot. A credit
ON the card (`INCOME` + `paidInvoiceId`) is the shape for a payment made from an
account the system does not know — **never alongside the funding leg**.

```bash
# record that a row SETTLES a bill (accepts the funding leg OR a card-side credit)
curl -s -X POST ".../transactions/{id}/paid-invoice" -d '{"invoiceId":"<INV>"}'   # 204
curl -s -X POST ".../transactions/{id}/paid-invoice" -d '{"invoiceId":null}'      # undo
```
It **refuses with 400 and both numbers** when the bill's stored total disagrees with
its own lines, when the bill would read more paid than it is worth, when the other
half of the same payment already settles it, when it would *reduce* what the bill
records as paid, when the cycle is still OPEN, or when the payment is not CONFIRMED.
**Treat a refusal as a diagnosis, never as something to force.** The usual cure:

```bash
curl -s -X POST ".../invoices/{id}/recalculate"        # total := sum of its LINES
curl -s -X POST ".../invoices/{id}/restate-payments"   # paid  := sum of its PAYMENTS
```
The two are deliberately separate — conflating them is how a recalculation started
erasing payment records. `restate-payments` is the only way to clear a `paidAmount`
written by `Pay()` with no transaction behind it, and lowering it has to be that
explicit act rather than a side effect of linking.

`PUT /invoices/{id}` accepts a new **`dueDate`** on a settled bill (the bank shifts
due dates to business days, so several were 1–4 days off); `openingDate`/`closingDate`
are still refused there, because they decide which charges belong to the bill.

### A third category that is neither a payment nor a purchase
Nubank's financing bookkeeping. `Credito de parcelamento` and `Encerramento de divida`
**settle** a bill without cash and come back as instalments on later bills — mark them
as the payment of the bill they settle. But `Credito de atraso` (credit) pairs with
`Saldo em atraso` (debit) of the same amount and **nets to zero**: both are lines,
leave them alone. Two of those pairs looked exactly like duplicate credits and were
nearly reversed.

## Recurrences
Model: a recurrence uses an **RRULE** + dates, not `dayOfMonth`. Actual fields: `recurrenceRule` (e.g. `FREQ=MONTHLY;BYMONTHDAY=13`), `startOn`, `nextOccurrence`, `amount`, `status` (ACTIVE/PAUSED/CANCELLED).
```bash
curl -s ".../recurring-transactions?profileId=<PID>"               # list (full object)
curl -s -X POST ".../recurring-transactions/process" -d '{...}'    # generate the period's PLANNED entries
curl -s -X PATCH ".../recurring-transactions/<id>/status" -d '{"status":"PAUSED"}'
```
**Confirming the month's recurrence** = confirming the PLANNED entry it generated (`PUT /transactions/{id}/status`), NOT touching the recurrence.
**Changing the day (e.g. 13th → 23rd)**: `PUT /recurring-transactions/{id}` is a **full replace** (`CreateRecurringTransactionInput`) — send ALL fields, changing only what you need. GET the current object and resend it:
```bash
curl -s -X PUT ".../recurring-transactions/<id>" -H 'Content-Type: application/json' -d '{
  "profileId":"...","bankAccountId":"...","categoryId":"...","type":"EXPENSE","amount":25,
  "currency":"BRL","description":"IPTV","recurrenceRule":"FREQ=MONTHLY;BYMONTHDAY=23",
  "startOn":"2026-02-13","nextOccurrence":"2026-07-23","status":"ACTIVE","notes":"..."}'
```
Input dates are `YYYY-MM-DD`. `nextOccurrence` = when the next one falls (e.g. the 23rd of next month).

## Gotchas (learned the hard way)
- The `/transactions` list is capped by `pageSize` (send it high, e.g. 200) and **ignores `from/to`** — use `occurredFrom`/`occurredTo`.
- **Bulk creation** (e.g. several entries): the `ssh 'bash -s' <<EOF` heredoc failed; use a **local loop** with one `ssh` per item. **CRITICAL: `ssh -n`** inside `while read` (otherwise ssh eats the heredoc's stdin and the loop stops at the first item). Working pattern: `while IFS='|' read -r D A C DESC; do ssh -n ... "curl ... -d '{...\"amount\":$A,\"description\":\"$DESC\"...}'"; done <<ENTRIES` with lines `date|amount|catId|description` (the `|` delimiter tolerates spaces and accents in the description). JSON: escape `\"`, keep `-d '...'` single-quoted, local vars still expand.
- **Credit card**: posting an expense = a normal POST with `bankAccountId`=the card; the system links it to the open invoice by itself. The "Pagamento fatura ..." entry that shows up on the card is the payment credit (not an expense).
- **IOF / international FX**: the amount stored can land one cent below what the bank actually charged (rounding). When reconciling a card against its invoice, compare **line by line** and fix each IOF to the invoice's exact amount (via `PUT /transactions/{id}`). Nubank's "Total a pagar" already applies its own rounding (the raw sum of the lines can come out 1-2 cents above the official total) — you cannot match it to the cent by summing; pay the amount actually charged.
- **Parsing with Python**: run it LOCALLY (after the `| python3 -c '...'`), with plain double quotes (do NOT escape); only the curl goes inside the `ssh "..."`.
- Noisy SSH: `-o LogLevel=ERROR` plus `2>/dev/null` on the curl leaves just the JSON.
- Mercado Pago interest (checking account) is posted as daily INCOME entries "rendimento da conta", category Rendimentos `ee4c3034-...`. Weekends sometimes have none.

## Cartões fora do Open Finance (o que você NÃO consegue conferir)

**Carrefour** e **DM Visa** não estão conectados. São os únicos lançamentos do
sistema que dependem do que o Bruno diz, sem contraprova no banco. Para compra
internacional neles, peça o **valor em reais do app**, nunca converta o dólar
você mesmo: no Anthropic a estimativa errou 11% (517 estimado contra 572 cobrado).

O **DM Visa recusou compra internacional** em 19/11/2026 (InterServer). O cartão
aceita internacional — o site da DM confirma — então o suspeito é o **código de
segurança dinâmico**, que a DM anuncia como recurso: o CVV impresso não vale em
compra online, tem que gerar no app. Segunda hipótese: regra antifraude em cartão
novo. Ele pagou pelo cartão virtual do Carrefour.

## Saldo de cartão: qual número usar

Decisão #1277 (16/11/2026). `GET /bank-accounts/{id}/credit-usage` devolve
`outstanding` = **tudo comprometido**, parcelas futuras incluídas, que é o que o
emissor reserva contra o limite. O **saldo** do cartão (`currentBalance` nas
leituras de conta) é o que se deve **hoje**: faturas já emitidas, negativo.
Os dois são legítimos e diferentes — não troque um pelo outro. Ver
[[finances-saldo-cartao-derivado]].

## Segregação PF/PJ — regra fechada em 16/11/2026 (issue #1356)

Origem: parecer de contador sênior, que classificou isto como **"o risco MAIS SÉRIO
aqui, maior que qualquer decisão técnica"** — confusão patrimonial expõe
desconsideração da personalidade jurídica e questionamento de distribuição de lucros.

**Dinheiro do sócio entrando na empresa é MÚTUO**, não "aporte" genérico. Categoria
`Mutuo de socio (recebido)` (`471dcf49-1cec-47de-8f18-d1c199acdb5d`, INCOME, WB). É
passivo: a empresa deve de volta, e devolver **não** é distribuição de lucro.
Decidido pelo Bruno em 16/11/2026. Os 8 lançamentos históricos (R$ 5.180,58) já
foram reclassificados.

**Despesa da empresa paga no cartão/conta PESSOAL passa SEMPRE pela conta corrente
de sócio** (`7fb941b2-fa56-47b0-b61a-13aac7ba438a`, WB). Dois lançamentos:
1. pessoal: EXPENSE na conta/cartão que pagou, categoria `Empréstimos`
   (`d359a66d-ef40-430a-b8d8-89ae9bfcfb80`);
2. WB: INCOME `Mutuo de socio (recebido)` na conta corrente de sócio + EXPENSE da
   natureza real (ex. `Servidores/Hosting`) na mesma conta — líquido zero nela, e o
   custo aparece no resultado da empresa.

**NUNCA inventar uma conta bancária** para representar isso. O erro antigo foi criar
uma "Mercado Pago WB" que não existia; a conta corrente de sócio é o lugar certo.

**Não reescrever histórico para arrumar tipificação.** Há checkpoints de fechamento
mensal (`finance.balance_checkpoints`, 227 em 16/11/2026, meses fechados de maio a
outubro). Trocar **categoria** via `PUT /transactions/{id}` não move saldo e é
seguro — conferido lançamento a lançamento. Transformar INCOME em TRANSFER, não:
isso reescreveria mês fechado.

**Limite conhecido:** a conta corrente de sócio **não carrega o saldo vivo** que o
contador pediu, porque o dinheiro entrou de verdade no Nubank Jurídica e o sistema
não tem partida dobrada. O valor devido ao Bruno é medido somando a categoria
mútuo. Saldo vivo de verdade depende da refundação do razão (#1288/#1350).

## Rules (project memory)
- **Writes only via the API** (it recalculates balance/invoice). Direct SQL: reads or category labels only.
- **Confirm the category with the user** before posting anything new.
- **Never adjust an entry just to "match" a balance** — hunt down the missing entry.
- Credit-card invoice payment: **`POST /invoices/{id}/pay`** (POST, not PUT) already creates the debit (don't post it manually). Body: `{"paidAmount":769.51,"paidAt":"2026-07-05"}` (`paidAt` = `YYYY-MM-DD`). It debits the **account linked to the card** (`linkedAccountId`), so no account needs to be passed. Check it first: `GET /bank-accounts/{cardId}` → `linkedAccountId`. Find the invoice with `GET /invoices?bankAccountId=<cardId>` (the one to pay is the CLOSED one with the month's `dueDate`). `paidAmount` = the amount the bank actually charged.
- **Fatura parcelada pelo banco ≠ fatura paga.** Quando o banco converte a dívida
  em parcelas ele posta um crédito ("Crédito por parcelamento da fatura") que zera
  o saldo e cobra o mesmo dinheiro de novo nos ciclos seguintes. **Ninguém pagou
  nada** — registrar como pagamento debita uma conta de onde nada saiu.
  ⚠️ **`/invoices/{id}/pay` NÃO te protege disso.** Ele não tem teto nenhum:
  `inv.Pay` só recusa valor ≤ 0. Numa fatura CLOSED — exatamente o estado em que
  você está ao registrar uma conversão — ele aceita, marca a fatura como paga e
  **cria um TRANSFER de verdade saindo da `linkedAccountId`**: dinheiro que nunca
  se moveu, contra uma conta que bate ao centavo com o banco.
  Quem tem teto é `/transactions/{id}/paid-invoice`, e esse recusa a conversão
  por limitar ao valor de UMA fatura — enquanto a conversão limpa vários ciclos.
  Use **`POST /invoices/refinance`** com `{"transactionId": "<id do crédito>",
  "invoiceIds": ["<fatura>", ...]}`. Ele valida que o crédito é CONFIRMED e INCOME
  no cartão, que as faturas são daquele cartão, e que a soma do que elas devem
  (incluindo o que esse mesmo crédito já converteu antes) **cabe no crédito**.
  Devolve 204. A fatura vira `REFINANCED`, `amountRemaining` zera, o pagamento
  parcial em dinheiro que houver é preservado, e o crédito deixa de ser linha do
  ciclo em que caiu. **Recusa** se o total da fatura não bater com as linhas dela,
  se a fatura for o próprio ciclo onde o crédito caiu, ou se a soma do que as
  faturas devem passar do crédito.
  Se depois disso cair compra nesse ciclo (lançamento retroativo), ela **não vira
  dívida** — aparece como deriva no `/health/invariants` com o aviso
  "charges landed on this bill after it was converted"; o caminho é dar release,
  resolver, e converter de novo se for o caso.
  Errou? **`POST /invoices/{id}/release-refinancing`** desfaz e devolve a dívida.

- Reconciliation: compare against the bank statement; when reconciling, Bruno's BRL accounts live at Mercado Pago/Nubank.
