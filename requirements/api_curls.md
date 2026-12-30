# BGV API — curl reference

Every route except login, forgot-password and reset-password needs `Authorization: Bearer <token>`.

All responses use one envelope:

```json
{ "success": true, "message": "…", "data": {…}, "meta": {…}, "errors": {…} }
```

- `meta` (`page`, `per_page`, `total`, `last_page`) is only on list endpoints.
- `errors` (field → message) is only on 422/409 responses.
- Status codes: `200` ok, `201` created, `400` bad JSON or id, `401` no/invalid token,
  `403` inactive account, `404` not found, `409` duplicate or record still in use, `422` validation.

Conventions for every resource:

| Action | Method & path | Notes |
|---|---|---|
| List | `GET /api/<resource>` | `page` (default 1), `per_page` (1–100, default 20), `trashed`, plus filters below |
| Create | `POST /api/<resource>` | full body |
| Show | `GET /api/<resource>/{id}` | |
| Update | `PUT` or `PATCH /api/<resource>/{id}` | partial: omitted fields keep their value |
| Delete | `DELETE /api/<resource>/{id}` | soft delete (row kept with `deleted_at`, hidden from every API); `409` if live records use it |
| Restore | `POST /api/<resource>/{id}/restore` | undo a soft delete; returns the record |
| Permanent delete | `DELETE /api/<resource>/{id}/force` | only for a soft-deleted record; cannot be undone |

## Setup

```bash
BASE=http://localhost:8080
```

## Auth

### Login

```bash
curl -s -X POST $BASE/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@user.com","password":"test@123"}'
```

Save the token for the other calls (needs `jq`):

```bash
TOKEN=$(curl -s -X POST $BASE/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@user.com","password":"test@123"}' | jq -r '.data.access_token')
```

### Current user

```bash
curl -s $BASE/api/auth/me -H "Authorization: Bearer $TOKEN"
```

### Forgot password

```bash
curl -s -X POST $BASE/api/auth/forgot-password \
  -H 'Content-Type: application/json' \
  -d '{"email":"test@user.com"}'
```

### Reset password

```bash
curl -s -X POST $BASE/api/auth/reset-password \
  -H 'Content-Type: application/json' \
  -d '{"token":"<token from the reset email>","password":"test@1234","confirm_password":"test@1234"}'
```

## Deleted records

Works the same on every resource; teams are used here.

Every record has `deleted_at`: `null` while live, the deletion time once soft-deleted.
Lists show live records only, unless `trashed` is set: `only` (deleted records) or `with` (both).

```bash
curl -s "$BASE/api/teams?trashed=only" -H "Authorization: Bearer $TOKEN"
```

Restore a deleted record. `404` if no such record, `409` if it is not deleted, or if it points to a
record that is still deleted (restore that one first, e.g. the team before its level), or if its
email was taken by a new user or employee in the meantime.

```bash
curl -s -X POST $BASE/api/teams/1/restore -H "Authorization: Bearer $TOKEN"
```

Permanently delete a record that is already soft-deleted. `409` if it is not deleted, or if other
records, deleted ones included, still point to it (permanently delete those first).

```bash
curl -s -X DELETE $BASE/api/teams/1/force -H "Authorization: Bearer $TOKEN"
```

## Teams

Filters: `search`, `is_active`.

```bash
curl -s "$BASE/api/teams?search=test&is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/teams \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test team","is_active":true}'
```

```bash
curl -s $BASE/api/teams/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/teams/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test team updated","is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/teams/1 -H "Authorization: Bearer $TOKEN"
```

## Levels

Filters: `search`, `team_id`, `is_active`.

```bash
curl -s "$BASE/api/levels?team_id=1&is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/levels \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test level","team_id":1,"is_active":true}'
```

```bash
curl -s $BASE/api/levels/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/levels/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test level updated","team_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/levels/1 -H "Authorization: Bearer $TOKEN"
```

## Users

Filters: `search` (name, email, mobile), `team_id`, `level_id`, `is_active`.

```bash
curl -s "$BASE/api/users?search=test&team_id=1&level_id=1&is_active=true&page=1&per_page=20" \
  -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/users \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"first_name":"test","last_name":"test","gender":"male","date_of_birth":"30-08-1999","email":"new.user@user.com","mobile":1234567890,"password":"test@1234","is_active":true,"team_id":1,"level_id":1}'
```

```bash
curl -s $BASE/api/users/2 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/users/2 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"first_name":"test","last_name":"user","mobile":"9876543210","team_id":1,"level_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/users/2 -H "Authorization: Bearer $TOKEN"
```

`password` is optional on update and only changes when sent. You can't delete or deactivate your own account.

## Address types

Filters: `search`, `is_active`.

```bash
curl -s "$BASE/api/address-types?is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/address-types \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test address_type","is_active":true}'
```

```bash
curl -s $BASE/api/address-types/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/address-types/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"registered","is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/address-types/1 -H "Authorization: Bearer $TOKEN"
```

## Countries

Filters: `search`, `is_active`.

```bash
curl -s "$BASE/api/countries?search=ind" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/countries \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test country","is_active":true}'
```

```bash
curl -s $BASE/api/countries/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/countries/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"India","is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/countries/1 -H "Authorization: Bearer $TOKEN"
```

## Contact types

Filters: `search`, `is_active`.

```bash
curl -s "$BASE/api/contact-types?is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/contact-types \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test contact type","is_active":true}'
```

```bash
curl -s $BASE/api/contact-types/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/contact-types/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"HR","is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/contact-types/1 -H "Authorization: Bearer $TOKEN"
```

## States

Filters: `search`, `country_id`, `is_active`.

```bash
curl -s "$BASE/api/states?country_id=1" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/states \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test state","country_id":1,"is_active":true}'
```

```bash
curl -s $BASE/api/states/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/states/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"Maharashtra","country_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/states/1 -H "Authorization: Bearer $TOKEN"
```

## Districts

Filters: `search`, `state_id`, `is_active`.

```bash
curl -s "$BASE/api/districts?state_id=1" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/districts \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test district","state_id":1,"is_active":true}'
```

```bash
curl -s $BASE/api/districts/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/districts/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"Pune","state_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/districts/1 -H "Authorization: Bearer $TOKEN"
```

## Talukas

Filters: `search`, `district_id`, `is_active`.

```bash
curl -s "$BASE/api/talukas?district_id=1" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/talukas \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test taluka","district_id":1,"is_active":true}'
```

```bash
curl -s $BASE/api/talukas/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/talukas/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"Haveli","district_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/talukas/1 -H "Authorization: Bearer $TOKEN"
```

## Verification statuses

Filters: `search` (title), `type`, `status_type`, `is_active`.

`status_type` says what a status applies to: `verification` (a single check; the default) or `employee` (an employee's overall status). A check only takes a `verification` status and an employee only an `employee` status; the wrong kind is a 422 on `verification_status_id`. Seeded employee statuses: Created, Insufficient, Pending, Verified.

```bash
curl -s "$BASE/api/verification-statuses?status_type=employee&is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/verification-statuses \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"title":"test title","description":"test description","type":"test type","show_on_report":"test verification title","status_type":"verification","is_active":true}'
```

```bash
curl -s $BASE/api/verification-statuses/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/verification-statuses/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"title":"Clear","description":"All checks passed","type":"final","show_on_report":"Clear","is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/verification-statuses/1 -H "Authorization: Bearer $TOKEN"
```

## Addresses

Filters: `search` (line one/two, pin code), `address_type_id`, `country_id`, `state_id`, `district_id`, `taluka_id`, `is_active`.

```bash
curl -s "$BASE/api/addresses?country_id=1&state_id=1&district_id=1&taluka_id=1" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/addresses \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"address_type_id":"1","line_one":"bcjd cekn","line_two":"bcjd cekn","pin_code":"411001","is_active":true,"country_id":1,"state_id":1,"district_id":1,"taluka_id":1}'
```

```bash
curl -s $BASE/api/addresses/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/addresses/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"address_type_id":1,"line_one":"new line one","pin_code":"411002","country_id":1,"state_id":1,"district_id":1,"taluka_id":1}'
```

```bash
curl -s -X DELETE $BASE/api/addresses/1 -H "Authorization: Bearer $TOKEN"
```

The state must belong to the country, the district to the state, and the taluka to the district.

## Companies

Filters: `search` (name, official name, website), `is_active`. The list returns companies without addresses; show, create and update return both addresses.

```bash
curl -s "$BASE/api/companies?search=test&is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/companies \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"tst","official_name":"offical company name","website":"www.test.com","is_active":true,"registered_address":{"address_type_id":"1","line_one":"bcjd cekn","line_two":"bcjd cekn","pin_code":"411001","is_active":true,"country_id":1,"state_id":1,"district_id":1,"taluka_id":1},"corporate_address":{"address_type_id":"1","line_one":"bcjd cekn","line_two":"bcjd cekn","pin_code":"411001","is_active":true,"country_id":1,"state_id":1,"district_id":1,"taluka_id":1}}'
```

```bash
curl -s $BASE/api/companies/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/companies/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"tst updated","website":"www.test.in","registered_address":{"line_one":"new registered line"}}'
```

```bash
curl -s -X DELETE $BASE/api/companies/1 -H "Authorization: Bearer $TOKEN"
```

`offical_name` (the contract's spelling) is also accepted. On update, a nested address edits the existing one, or is created if the company has none. Delete, restore and permanent delete also apply to the company's addresses.

## Lots

Filters: `search`, `company_id`, `is_active`.

```bash
curl -s "$BASE/api/lots?company_id=1" -H "Authorization: Bearer $TOKEN"
```

`settings` is an optional JSON object stored as-is (JSONB). Any keys are allowed; under `settings.verifications` each entry may have `count` (whole number, 0 or more) and `price` (number, 0 or more), and the check names are up to you.

For the candidate form, each entry may also have `min` and `max` (whole numbers 0–50, `min` ≤ `max`: how many entries the candidate must give) and `options` (per-check form settings: `document_types`, `required_document_types`, `back_photo_required_for` for identity; `proof_required` for address; `course_levels` for education; `allow_fresher`, `payslips_required` for employment). `min` defaults to `count` (or 1), `max` to the larger of `min` and `count`. Sending `settings` replaces the whole object; leaving it out keeps the current one. A new lot without `settings` gets `{}`.

```bash
curl -s -X POST $BASE/api/lots \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"lots","is_active":true,"company_id":1,"settings":{"verifications":{"education_verification":{"count":2,"price":20},"identity_verification":{"count":1,"price":590}}}}'
```

```bash
curl -s $BASE/api/lots/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/lots/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"lot A","company_id":1,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/lots/1 -H "Authorization: Bearer $TOKEN"
```

## Contacts

Filters: `search` (name, email), `company_id`, `contact_type_id`, `is_helpfull`, `is_active`.

```bash
curl -s "$BASE/api/contacts?company_id=1&contact_type_id=1&is_helpfull=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/contacts \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test name","email":"test@user.com","company_id":1,"contact_type_id":1,"is_helpfull":true,"is_active":true}'
```

```bash
curl -s $BASE/api/contacts/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/contacts/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"test name","email":"hr@company.com","company_id":1,"contact_type_id":1,"is_helpfull":false,"is_active":true}'
```

```bash
curl -s -X DELETE $BASE/api/contacts/1 -H "Authorization: Bearer $TOKEN"
```

## Employees

Filters: `search` (name, email, mobile), `company_id`, `lot_id`, `verification_status_id`, `is_active`, `check_status`.

Every employee has an overall status, `verification_status_id`: a verification status with `status_type` `employee` (Created, Insufficient, Pending, Verified). It defaults on create to the first active employee status of type `pending` (seeded as "Created") and is changed with PUT/PATCH. Responses include it as `"verification_status": {"id": 15, "name": "Created"}`.

```bash
curl -s "$BASE/api/employees?company_id=1&lot_id=1&verification_status_id=15&is_active=true" -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/employees \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"first_name":"test","last_name":"test","gender":"male","date_of_birth":"30-08-1999","email":"employee@user.com","mobile":1234567890,"is_active":true,"company_id":1,"lot_id":1}'
```

```bash
curl -s $BASE/api/employees/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/employees/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"first_name":"test","last_name":"employee","mobile":"9876543210","company_id":1,"lot_id":1,"is_active":true}'
```

```bash
curl -s -X PATCH $BASE/api/employees/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"verification_status_id":18}'
```

```bash
curl -s -X DELETE $BASE/api/employees/1 -H "Authorization: Bearer $TOKEN"
```

When the employee is created in a lot, the verification records listed in the lot's `settings.verifications` are created with them: `count` records of each check type, in the active status of type `pending` (seeded as "New"), not yet initiated. Names like `education_verification`, `education_verifications` or `education` all mean education; names that aren't one of the eight check types are skipped. The response then includes `verifications_created`, e.g. `{"education": 2, "identity": 1}`. If the lot asks for checks and no active `pending` status exists, the request fails with 422 on `lot_id` and nothing is saved. This happens only on create, not when an employee's lot changes later.

The lot must belong to the employee's company. Employees never sign in and have no password; a `password` sent in the body is ignored.

## Verifications

Eight resources share the same body, filters and responses:

| Verification | Path |
|---|---|
| Identity | `/api/identity-verifications` |
| Education | `/api/education-verifications` |
| Address | `/api/address-verifications` |
| PCC | `/api/pcc-verifications` |
| Employment | `/api/employment-verifications` |
| Reference | `/api/reference-verifications` |
| ICR | `/api/icr-verifications` |
| Document | `/api/document-verifications` |

Filters: `employee_id`, `verification_status_id`, `is_initiated`. `initiated_at` uses `YYYY-MM-DDTHH:MM:SS`. `clinet_review` (the contract's spelling) is also accepted.

The examples use identity; replace `identity` with `education`, `address`, `pcc`, `employment`, `reference`, `icr` or `document` for the others.

```bash
curl -s "$BASE/api/identity-verifications?employee_id=1&verification_status_id=1&is_initiated=true" \
  -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X POST $BASE/api/identity-verifications \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"verification_status_id":1,"employee_id":1,"client_review":"vnsjbnkjcvkbwk","initiated_at":"2026-11-02T09:17:24"}'
```

```bash
curl -s $BASE/api/identity-verifications/1 -H "Authorization: Bearer $TOKEN"
```

```bash
curl -s -X PUT $BASE/api/identity-verifications/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"verification_status_id":1,"client_review":"verified"}'
```

```bash
curl -s -X DELETE $BASE/api/identity-verifications/1 -H "Authorization: Bearer $TOKEN"
```

## Dashboard

`GET /api/dashboard` (also at `/api/dashboard/summary`) returns `employees`, `companies`, `initiated`, `in_progress`, `insufficient`, `cleared`, `discrepancies` and `by_type` (`[{"type": "identity", "cleared": 58, "total": 64}, ...]`). Counts use the check ranks from the `verification_check_ranks` view: `cleared` is rank 1, `initiated` rank 3, `in_progress` ranks 4 and 5 (in progress, on hold), `insufficient` rank 6, `discrepancies` rank 7. `by_type` always lists all eight check types. Optional filters: `company_id`, `lot_id`.

```bash
curl -s "$BASE/api/dashboard?company_id=1" -H "Authorization: Bearer $TOKEN"
```

Recent verification records across all eight types (`id`, `type`, `verification_status`, `initiated_at`, `client_review`, and `employee` with `first_name`, `last_name`, `email`, `mobile`, `company`, `lot`), newest first by `initiated_at` (falling back to `created_at`). `limit` defaults to 6, at most 50. Optional filters: `company_id`, `lot_id`.

```bash
curl -s "$BASE/api/verifications/recent?limit=6" -H "Authorization: Bearer $TOKEN"
```

One employee's cleared (rank 1) and total records per check type, with all eight types present.

```bash
curl -s $BASE/api/employees/1/verification-progress -H "Authorization: Bearer $TOKEN"
```

## Search

Matches employees (name, email, mobile), companies (name, official name) and lots (name). `q` is required, 2 to 100 characters; `limit` (per group) defaults to 5, at most 20.

```bash
curl -s "$BASE/api/search?q=asha&limit=5" -H "Authorization: Bearer $TOKEN"
```

## Stats

Counts a page shows, one call each. `overall` uses the same keys as `GET /api/verification-summary` (`not_started`, `cleared`, `closed`, `initiated`, `in_progress`, `on_hold`, `insufficient`, `discrepancy`): each live employee is counted once, at their worst check status from the `verification_check_ranks` view, `not_started` when they have no records, so the values add up to `employees`.

A company's lot, contact and employee counts (live rows, active and inactive) and its employees' overall status. 404 when the company doesn't exist.

```bash
curl -s $BASE/api/companies/1/stats -H "Authorization: Bearer $TOKEN"
```

The same page of lots as `GET /api/lots` (filters `company_id`, `search`, `is_active`, `page`, `per_page`; same order), each with `employees` and `overall` instead of the lot's other fields.

```bash
curl -s "$BASE/api/lots/stats?company_id=1&page=1&per_page=10" -H "Authorization: Bearer $TOKEN"
```

Records of one check type (`identity`, `education`, `address`, `icr`, `pcc`, `employment`, `reference`, `document`; anything else is 404) per active verification status, ordered by title, with 0 for unused ones. `total` counts every live record for the filters, whatever its status. Optional filters: `employee_id`, `company_id`, `lot_id`. Records of deleted employees are left out.

```bash
curl -s "$BASE/api/verifications/education/status-counts?employee_id=1" -H "Authorization: Bearer $TOKEN"
```


## Candidate invites

Employees in the **Created** status, with their latest invite. Filters: `status` (`all`, `not_sent`, `sent`), `company_id`, `lot_id`, `search`. `meta.counts` has rows per status.

```bash
curl -s "$BASE/api/candidate-invites?status=not_sent" -H "Authorization: Bearer $TOKEN"
```

Creates a new link (token + expiry, `INVITE_TTL_DAYS`, default 14) for each employee; their older open links stop working. No email is sent yet: each row has the link in `form_url` (only returned here; the token is stored hashed).

```bash
curl -s -X POST $BASE/api/candidate-invites/send \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"employee_ids":[1,2]}'
```

The latest invite and the candidate's saved steps (drafts too), read-only:

```bash
curl -s $BASE/api/employees/1/invite -H "Authorization: Bearer $TOKEN"
```

The candidate's own endpoints (`/api/public/invites/{token}/...`, no login) follow `invite_form/docs/candidate-api-contract.md`. On submit the answers fill the employee's verification rows and the employee moves to the **Submitted** status.

## Clients (client portal logins)

Staff manage who can sign in to the client portal. A client belongs to one company and sees only the lots in `lot_ids`, which must all belong to that company. Sending `lot_ids` replaces the client's lots; moving a client to another company without `lot_ids` removes them. Filters: `search`, `company_id`, `lot_id`, `is_active`, `trashed`.

```bash
curl -s -X POST $BASE/api/clients \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"first_name":"Asha","last_name":"Rao","email":"hr@acme.com","password":"Client@123","company_id":5,"lot_ids":[6,7]}'
```

```bash
curl -s -X PUT $BASE/api/clients/1 \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"lot_ids":[6],"is_active":true}'
```

On update, a `null` or empty `last_name` or `mobile` is emptied, and an empty `password` keeps the current one. Every wrong field is reported at once with `422`; unlike other resources, that includes an email already in use (`"email": "email has already been taken"`). A lot that isn't the company's gives `"lot_ids": "lot 9 does not belong to this company"`.

Show, list, delete, restore and permanent delete work as for users. A restored client has the lots they had; `409` if a live client now uses their email.

Clients per status (`all`, `active`, `inactive`, `deleted`, `never_signed_in`), with the list's `search`, `company_id` and `lot_id` filters. `all` and `never_signed_in` leave deleted clients out.

```bash
curl -s "$BASE/api/clients/stats?company_id=5" -H "Authorization: Bearer $TOKEN"
```

How many clients can see each lot of a company: `[{"lot_id": 6, "clients": 3, "active_clients": 3}, ...]`, in the order of `GET /api/lots`, lots with none included. `company_id` is required. `lot_ids` is optional and narrows it to some lots; ids that aren't the company's are skipped.

```bash
curl -s "$BASE/api/clients/stats/lots?company_id=5&lot_ids=6,7,8" -H "Authorization: Bearer $TOKEN"
```

Who can see one lot: `{"lot_id": 6, "clients": [{"id": 12, "name": "Priya Menon", "is_active": true}]}`. `PUT` replaces the list, all or nothing, and returns the same data; the clients' other lots don't change, and `[]` takes the lot away from everyone. Wrong ids are `422`, keyed by position from 0 (`client_ids.1`). Deleted clients aren't listed or changed, so restoring one brings this lot back with them.

```bash
curl -s $BASE/api/lots/6/clients -H "Authorization: Bearer $TOKEN"
curl -s -X PUT $BASE/api/lots/6/clients \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"client_ids":[12,15,18]}'
```

## Client portal (`/api/client/...`)

The client signs in here, and the token only works on `/api/client` routes (a staff token gets `401` here, a client token `401` on staff routes). The client and their lots are reloaded on every request, so deactivating a client or changing their lots applies at once.

```bash
CTOKEN=$(curl -s -X POST $BASE/api/client/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"hr@acme.com","password":"Client@123"}' | jq -r '.data.access_token')
```

`user` (login and `GET /api/client/auth/me`) carries `company {id, name}` and `lots [{id, name}]`. Forgot and reset password: `POST /api/client/auth/forgot-password`, `POST /api/client/auth/reset-password`, same bodies as for staff (the reset email is not sent yet; in local env the token is logged).

| Endpoint | Same as |
|---|---|
| `GET /api/client/lots` | `/api/lots`, settings with only `count` per check |
| `GET /api/client/lots/stats` | `/api/lots/stats` |
| `GET /api/client/dashboard` | `/api/dashboard` |
| `GET /api/client/verifications/recent` | `/api/verifications/recent` |
| `GET /api/client/employees`, `GET /api/client/employees/{id}`, `POST /api/client/employees` | `/api/employees` (`lot_id` required, one of the client's lots; `company_id` may be left out) |
| `GET /api/client/verification-summary` | `/api/verification-summary` |
| `GET /api/client/{type}-verifications?employee_id=` | `/api/{type}-verifications`, `employee_id` required, client-safe fields only, `doc_number` as its last 4 characters |
| `GET /api/client/verification-statuses` | `/api/verification-statuses` |
| `GET /api/client/candidate-invites`, `POST /api/client/candidate-invites/send` | `/api/candidate-invites` |

Scope: only employees of the client's company in their lots. Another `company_id` is `403` (a missing one means their own); a lot, employee or `employee_ids` entry outside the scope does not exist (`404` for one record, `422` in a body, no rows in a list).

```bash
curl -s "$BASE/api/client/employees?lot_id=6" -H "Authorization: Bearer $CTOKEN"
```
