# Lease Service API Documentation

## Base URL
```
http://localhost:8003/api
```

## Authentication
Most endpoints require authentication via Bearer token in the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

---

## Health Check

### GET `/health`
Check service health status.

**Authentication:** Not required

**Response:**
```json
{
  "status": "ok",
  "service": "lease-service",
  "version": "1.0.0"
}
```

---

## Lease Templates

### 1. GET `/api/templates`
Get all lease templates with optional filtering.

**Authentication:** Not required

**Query Parameters:**
- `active` (optional): Filter by active status (`true` or `false`)

**Example Request:**
```bash
curl -X GET "http://localhost:8003/api/templates?active=true"
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "created_by": "123e4567-e89b-12d3-a456-426614174001",
      "name": "Standard Residential Lease",
      "type": "residential",
      "description": "Standard residential lease template for apartments and houses",
      "default_duration_months": 12,
      "default_payment_frequency": "monthly",
      "default_payment_due_day": 1,
      "default_grace_period_days": 5,
      "default_late_fee_percentage": 5.0,
      "terms_template": "This lease agreement is entered into between the Landlord and Tenant...",
      "clauses": {
        "pets_allowed": true,
        "smoking_allowed": false,
        "subletting_allowed": false
      },
      "is_default": true,
      "is_active": true,
      "created_at": "2025-01-15T10:30:00Z",
      "updated_at": "2025-01-15T10:30:00Z"
    }
  ]
}
```

---

### 2. GET `/api/templates/:id`
Get a specific lease template by ID.

**Authentication:** Not required

**Path Parameters:**
- `id` (UUID): Template ID

**Example Request:**
```bash
curl -X GET "http://localhost:8003/api/templates/123e4567-e89b-12d3-a456-426614174000"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "created_by": "123e4567-e89b-12d3-a456-426614174001",
    "name": "Standard Residential Lease",
    "type": "residential",
    "description": "Standard residential lease template for apartments and houses",
    "default_duration_months": 12,
    "default_payment_frequency": "monthly",
    "default_payment_due_day": 1,
    "default_grace_period_days": 5,
    "default_late_fee_percentage": 5.0,
    "terms_template": "This lease agreement is entered into between the Landlord and Tenant...",
    "clauses": {
      "pets_allowed": true,
      "smoking_allowed": false,
      "subletting_allowed": false
    },
    "is_default": true,
    "is_active": true,
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  }
}
```

---

### 3. POST `/api/templates`
Create a new lease template.

**Authentication:** Required

**Request Body:**
```json
{
  "name": "Premium Commercial Lease",
  "type": "commercial",
  "description": "Premium lease template for commercial properties",
  "default_duration_months": 36,
  "default_payment_frequency": "monthly",
  "default_payment_due_day": 1,
  "default_grace_period_days": 3,
  "default_late_fee_percentage": 10.0,
  "terms_template": "This commercial lease agreement is entered into...",
  "clauses": {
    "business_type_restriction": false,
    "signage_allowed": true,
    "renovation_allowed": true
  },
  "is_default": false
}
```

**Field Validations:**
- `name` (required): 3-255 characters
- `type` (required): One of `residential`, `commercial`, `industrial`
- `default_duration_months` (required): Minimum 1
- `default_payment_frequency` (required): One of `monthly`, `quarterly`, `yearly`, `bi-monthly`
- `default_payment_due_day` (required): 1-31
- `default_grace_period_days`: >= 0
- `default_late_fee_percentage`: >= 0
- `terms_template` (required)

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/templates" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Premium Commercial Lease",
    "type": "commercial",
    "description": "Premium lease template for commercial properties",
    "default_duration_months": 36,
    "default_payment_frequency": "monthly",
    "default_payment_due_day": 1,
    "default_grace_period_days": 3,
    "default_late_fee_percentage": 10.0,
    "terms_template": "This commercial lease agreement is entered into...",
    "clauses": {},
    "is_default": false
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "223e4567-e89b-12d3-a456-426614174000",
    "created_by": "123e4567-e89b-12d3-a456-426614174001",
    "name": "Premium Commercial Lease",
    "type": "commercial",
    "description": "Premium lease template for commercial properties",
    "default_duration_months": 36,
    "default_payment_frequency": "monthly",
    "default_payment_due_day": 1,
    "default_grace_period_days": 3,
    "default_late_fee_percentage": 10.0,
    "terms_template": "This commercial lease agreement is entered into...",
    "clauses": {
      "business_type_restriction": false,
      "signage_allowed": true,
      "renovation_allowed": true
    },
    "is_default": false,
    "is_active": true,
    "created_at": "2025-12-03T10:30:00Z",
    "updated_at": "2025-12-03T10:30:00Z"
  },
  "message": "Template created successfully"
}
```

---

### 4. PUT `/api/templates/:id`
Update an existing lease template.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Template ID

**Request Body:**
```json
{
  "name": "Updated Commercial Lease",
  "description": "Updated description",
  "default_grace_period_days": 5,
  "is_active": true
}
```

**Example Request:**
```bash
curl -X PUT "http://localhost:8003/api/templates/223e4567-e89b-12d3-a456-426614174000" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Commercial Lease",
    "default_grace_period_days": 5
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "223e4567-e89b-12d3-a456-426614174000",
    "name": "Updated Commercial Lease",
    "type": "commercial",
    "default_grace_period_days": 5,
    "updated_at": "2025-12-03T11:45:00Z"
  },
  "message": "Template updated successfully"
}
```

---

### 5. DELETE `/api/templates/:id`
Delete a lease template.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Template ID

**Example Request:**
```bash
curl -X DELETE "http://localhost:8003/api/templates/223e4567-e89b-12d3-a456-426614174000" \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "success": true,
  "message": "Template deleted successfully"
}
```

---

## Leases

### 6. POST `/api/leases`
Create a new lease.

**Authentication:** Required

**Request Body:**
```json
{
  "template_id": "123e4567-e89b-12d3-a456-426614174000",
  "tenant_id": "456e4567-e89b-12d3-a456-426614174002",
  "property_id": "789e4567-e89b-12d3-a456-426614174003",
  "unit_id": "012e4567-e89b-12d3-a456-426614174004",
  "start_date": "2025-01-01T00:00:00Z",
  "end_date": "2026-01-01T00:00:00Z",
  "rent_amount": 1500.00,
  "currency": "USD",
  "payment_frequency": "monthly",
  "payment_due_day": 1,
  "grace_period_days": 5,
  "late_fee_percentage": 5.0,
  "late_fee_amount": 75.00,
  "security_deposit": 3000.00,
  "pet_deposit": 500.00,
  "maintenance_fee": 100.00,
  "utilities_included": false,
  "has_escalation": true,
  "escalation_rate": 3.0,
  "escalation_frequency": "yearly",
  "terms": "Standard lease terms apply. Tenant must maintain property in good condition.",
  "special_conditions": "No smoking on premises. Maximum 2 pets allowed.",
  "auto_renew": false,
  "renewal_notice_days": 60
}
```

**Field Validations:**
- `tenant_id` (required): UUID
- `property_id` (required): UUID
- `start_date` (required): ISO 8601 date
- `end_date` (required): Must be after start_date
- `rent_amount` (required): > 0
- `currency`: 3-character code (default: USD)
- `payment_frequency` (required): `monthly`, `quarterly`, `yearly`, `bi-monthly`
- `payment_due_day` (required): 1-31
- `grace_period_days`: >= 0
- `late_fee_percentage`: 0-100
- `late_fee_amount`: >= 0
- All deposit/fee amounts: >= 0
- `renewal_notice_days`: >= 0

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "456e4567-e89b-12d3-a456-426614174002",
    "property_id": "789e4567-e89b-12d3-a456-426614174003",
    "start_date": "2025-01-01T00:00:00Z",
    "end_date": "2026-01-01T00:00:00Z",
    "rent_amount": 1500.00,
    "payment_frequency": "monthly",
    "payment_due_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 5.0,
    "late_fee_amount": 75.00,
    "security_deposit": 3000.00
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "345e4567-e89b-12d3-a456-426614174005",
    "lease_number": "LS-2025-00001",
    "template_id": "123e4567-e89b-12d3-a456-426614174000",
    "landlord_id": "123e4567-e89b-12d3-a456-426614174001",
    "tenant_id": "456e4567-e89b-12d3-a456-426614174002",
    "property_id": "789e4567-e89b-12d3-a456-426614174003",
    "unit_id": "012e4567-e89b-12d3-a456-426614174004",
    "start_date": "2025-01-01T00:00:00Z",
    "end_date": "2026-01-01T00:00:00Z",
    "status": "draft",
    "rent_amount": 1500.00,
    "currency": "USD",
    "payment_frequency": "monthly",
    "payment_due_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 5.0,
    "late_fee_amount": 75.00,
    "security_deposit": 3000.00,
    "pet_deposit": 500.00,
    "maintenance_fee": 100.00,
    "utilities_included": false,
    "has_escalation": true,
    "escalation_rate": 3.0,
    "escalation_frequency": "yearly",
    "terms": "Standard lease terms apply...",
    "special_conditions": "No smoking on premises...",
    "auto_renew": false,
    "renewal_notice_days": 60,
    "signed_by_landlord": false,
    "signed_by_tenant": false,
    "created_at": "2025-12-03T10:00:00Z",
    "updated_at": "2025-12-03T10:00:00Z"
  },
  "message": "Lease created successfully"
}
```

---

### 7. GET `/api/leases/my`
Get leases for the authenticated user (as landlord or tenant).

**Authentication:** Required

**Query Parameters:**
- `role` (optional): `landlord` or `tenant` (default: `landlord`)
- `page` (optional): Page number (default: 1)
- `limit` (optional): Items per page (default: 20, max: 100)

**Example Request:**
```bash
curl -X GET "http://localhost:8003/api/leases/my?role=landlord&page=1&limit=20" \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "data": [
      {
        "id": "345e4567-e89b-12d3-a456-426614174005",
        "lease_number": "LS-2025-00001",
        "tenant_id": "456e4567-e89b-12d3-a456-426614174002",
        "property_id": "789e4567-e89b-12d3-a456-426614174003",
        "start_date": "2025-01-01T00:00:00Z",
        "end_date": "2026-01-01T00:00:00Z",
        "status": "active",
        "rent_amount": 1500.00,
        "currency": "USD",
        "signed_by_landlord": true,
        "signed_by_tenant": true,
        "created_at": "2025-12-03T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "limit": 20,
    "total_pages": 1
  }
}
```

---

### 8. GET `/api/leases/:id`
Get a specific lease by ID.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Example Request:**
```bash
curl -X GET "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005" \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "345e4567-e89b-12d3-a456-426614174005",
    "lease_number": "LS-2025-00001",
    "template_id": "123e4567-e89b-12d3-a456-426614174000",
    "landlord_id": "123e4567-e89b-12d3-a456-426614174001",
    "tenant_id": "456e4567-e89b-12d3-a456-426614174002",
    "property_id": "789e4567-e89b-12d3-a456-426614174003",
    "unit_id": "012e4567-e89b-12d3-a456-426614174004",
    "start_date": "2025-01-01T00:00:00Z",
    "end_date": "2026-01-01T00:00:00Z",
    "status": "active",
    "rent_amount": 1500.00,
    "currency": "USD",
    "payment_frequency": "monthly",
    "payment_due_day": 1,
    "grace_period_days": 5,
    "late_fee_percentage": 5.0,
    "late_fee_amount": 75.00,
    "security_deposit": 3000.00,
    "pet_deposit": 500.00,
    "maintenance_fee": 100.00,
    "utilities_included": false,
    "has_escalation": true,
    "escalation_rate": 3.0,
    "escalation_frequency": "yearly",
    "terms": "Standard lease terms apply...",
    "special_conditions": "No smoking on premises...",
    "auto_renew": false,
    "renewal_notice_days": 60,
    "signed_date": "2025-01-01T09:30:00Z",
    "signed_by_landlord": true,
    "signed_by_tenant": true,
    "created_at": "2025-12-03T10:00:00Z",
    "updated_at": "2025-12-03T10:00:00Z"
  }
}
```

---

### 9. PUT `/api/leases/:id`
Update an existing lease.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Request Body:**
```json
{
  "rent_amount": 1600.00,
  "payment_due_day": 5,
  "grace_period_days": 7,
  "late_fee_percentage": 6.0,
  "maintenance_fee": 120.00,
  "special_conditions": "Updated special conditions text",
  "auto_renew": true
}
```

**Field Validations:**
- `rent_amount`: > 0
- `payment_due_day`: 1-31
- `grace_period_days`: >= 0
- `late_fee_percentage`: 0-100
- `maintenance_fee`: >= 0

**Example Request:**
```bash
curl -X PUT "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "rent_amount": 1600.00,
    "grace_period_days": 7
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "345e4567-e89b-12d3-a456-426614174005",
    "rent_amount": 1600.00,
    "grace_period_days": 7,
    "updated_at": "2025-12-03T11:00:00Z"
  },
  "message": "Lease updated successfully"
}
```

---

### 10. POST `/api/leases/:id/sign`
Sign a lease (landlord or tenant).

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Request Body:**
```json
{
  "role": "landlord"
}
```

**Field Validations:**
- `role` (required): `landlord` or `tenant`

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005/sign" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "landlord"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "345e4567-e89b-12d3-a456-426614174005",
    "signed_by_landlord": true,
    "signed_by_tenant": false,
    "signed_date": null,
    "status": "draft",
    "updated_at": "2025-12-03T11:15:00Z"
  },
  "message": "Lease signed successfully"
}
```

**Note:** When both landlord and tenant have signed, the lease status automatically changes to "active" and `signed_date` is set.

---

## Lease Renewals

### 11. POST `/api/leases/:id/renewals`
Create a renewal request for a lease.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Request Body:**
```json
{
  "new_start_date": "2026-01-01T00:00:00Z",
  "new_end_date": "2027-01-01T00:00:00Z",
  "new_rent_amount": 1650.00,
  "notes": "Proposing 3% rent increase for renewal term"
}
```

**Field Validations:**
- `new_start_date` (required): ISO 8601 date
- `new_end_date` (required): Must be after new_start_date
- `new_rent_amount` (required): > 0

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005/renewals" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "new_start_date": "2026-01-01T00:00:00Z",
    "new_end_date": "2027-01-01T00:00:00Z",
    "new_rent_amount": 1650.00,
    "notes": "Proposing 3% rent increase"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "567e4567-e89b-12d3-a456-426614174006",
    "lease_id": "345e4567-e89b-12d3-a456-426614174005",
    "requested_by": "123e4567-e89b-12d3-a456-426614174001",
    "new_start_date": "2026-01-01T00:00:00Z",
    "new_end_date": "2027-01-01T00:00:00Z",
    "new_rent_amount": 1650.00,
    "status": "pending",
    "landlord_response": null,
    "tenant_response": null,
    "notes": "Proposing 3% rent increase",
    "created_at": "2025-12-03T12:00:00Z",
    "updated_at": "2025-12-03T12:00:00Z"
  },
  "message": "Renewal request created successfully"
}
```

---

### 12. POST `/api/leases/renewals/:renewalId/respond`
Respond to a renewal request (approve or reject).

**Authentication:** Required

**Path Parameters:**
- `renewalId` (UUID): Renewal ID

**Query Parameters:**
- `role` (optional): `landlord` or `tenant` (default: `landlord`)

**Request Body:**
```json
{
  "response": "approve",
  "notes": "Approved with conditions"
}
```

**Field Validations:**
- `response` (required): `approve` or `reject`

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases/renewals/567e4567-e89b-12d3-a456-426614174006/respond?role=tenant" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "response": "approve",
    "notes": "Agreed to the new terms"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "567e4567-e89b-12d3-a456-426614174006",
    "lease_id": "345e4567-e89b-12d3-a456-426614174005",
    "status": "approved",
    "landlord_response": "approved",
    "tenant_response": "approved",
    "landlord_response_at": "2025-12-03T12:00:00Z",
    "tenant_response_at": "2025-12-03T12:30:00Z",
    "updated_at": "2025-12-03T12:30:00Z"
  },
  "message": "Response recorded successfully"
}
```

---

## Lease Termination

### 13. POST `/api/leases/:id/terminate`
Terminate a lease agreement.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Request Body:**
```json
{
  "termination_type": "early",
  "reason": "Tenant relocating for work",
  "termination_date": "2025-06-01T00:00:00Z",
  "notice_date": "2025-05-01T00:00:00Z",
  "penalty_amount": 750.00,
  "notes": "Tenant will pay early termination penalty as per lease terms"
}
```

**Field Validations:**
- `termination_type` (required): `normal`, `early`, or `eviction`
- `reason` (required): Text description
- `termination_date` (required): ISO 8601 date
- `notice_date` (required): ISO 8601 date
- `penalty_amount`: >= 0

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005/terminate" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "termination_type": "early",
    "reason": "Tenant relocating for work",
    "termination_date": "2025-06-01T00:00:00Z",
    "notice_date": "2025-05-01T00:00:00Z",
    "penalty_amount": 750.00,
    "notes": "Early termination with penalty"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "678e4567-e89b-12d3-a456-426614174007",
    "lease_id": "345e4567-e89b-12d3-a456-426614174005",
    "initiated_by": "456e4567-e89b-12d3-a456-426614174002",
    "termination_type": "early",
    "reason": "Tenant relocating for work",
    "termination_date": "2025-06-01T00:00:00Z",
    "notice_date": "2025-05-01T00:00:00Z",
    "penalty_amount": 750.00,
    "penalty_paid": false,
    "deposit_returned": false,
    "notes": "Early termination with penalty",
    "status": "pending",
    "created_at": "2025-12-03T13:00:00Z",
    "updated_at": "2025-12-03T13:00:00Z"
  },
  "message": "Lease termination initiated successfully"
}
```

---

## Payment Management

### 14. GET `/api/leases/:id/payment-schedule`
Get the payment schedule for a lease.

**Authentication:** Required

**Path Parameters:**
- `id` (UUID): Lease ID

**Example Request:**
```bash
curl -X GET "http://localhost:8003/api/leases/345e4567-e89b-12d3-a456-426614174005/payment-schedule" \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "789e4567-e89b-12d3-a456-426614174008",
      "lease_id": "345e4567-e89b-12d3-a456-426614174005",
      "due_date": "2025-01-01T00:00:00Z",
      "amount": 1500.00,
      "status": "paid",
      "paid_date": "2025-01-01T10:00:00Z",
      "paid_amount": 1500.00,
      "payment_method": "bank_transfer",
      "transaction_id": "TXN-2025-001",
      "late_fee": 0,
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T10:00:00Z"
    },
    {
      "id": "890e4567-e89b-12d3-a456-426614174009",
      "lease_id": "345e4567-e89b-12d3-a456-426614174005",
      "due_date": "2025-02-01T00:00:00Z",
      "amount": 1500.00,
      "status": "pending",
      "paid_date": null,
      "paid_amount": null,
      "payment_method": null,
      "transaction_id": null,
      "late_fee": 0,
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

---

### 15. POST `/api/leases/payments`
Record a payment for a lease.

**Authentication:** Required

**Request Body:**
```json
{
  "schedule_id": "890e4567-e89b-12d3-a456-426614174009",
  "amount": 1500.00,
  "payment_method": "credit_card",
  "transaction_id": "TXN-2025-002",
  "notes": "Payment via online portal"
}
```

**Field Validations:**
- `schedule_id` (required): UUID
- `amount` (required): > 0
- `payment_method` (required): Text description

**Example Request:**
```bash
curl -X POST "http://localhost:8003/api/leases/payments" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "schedule_id": "890e4567-e89b-12d3-a456-426614174009",
    "amount": 1500.00,
    "payment_method": "credit_card",
    "transaction_id": "TXN-2025-002",
    "notes": "Payment via online portal"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "890e4567-e89b-12d3-a456-426614174009",
    "lease_id": "345e4567-e89b-12d3-a456-426614174005",
    "due_date": "2025-02-01T00:00:00Z",
    "amount": 1500.00,
    "status": "paid",
    "paid_date": "2025-02-01T09:00:00Z",
    "paid_amount": 1500.00,
    "payment_method": "credit_card",
    "transaction_id": "TXN-2025-002",
    "late_fee": 0,
    "notes": "Payment via online portal",
    "updated_at": "2025-02-01T09:00:00Z"
  },
  "message": "Payment recorded successfully"
}
```

---

## Status Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request - Invalid input |
| 401 | Unauthorized - Missing or invalid token |
| 403 | Forbidden - Insufficient permissions |
| 404 | Not Found - Resource doesn't exist |
| 500 | Internal Server Error |

---

## Error Response Format

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

**Examples:**

```json
{
  "error": "Invalid request body"
}
```

```json
{
  "error": "Lease not found"
}
```

```json
{
  "error": "Failed to create lease"
}
```

---

## Data Models

### Lease Status
- `draft` - Lease created but not yet signed
- `active` - Lease is currently active and signed by both parties
- `expired` - Lease term has ended
- `terminated` - Lease has been terminated early
- `renewed` - Lease has been renewed

### Payment Frequency
- `monthly` - Monthly payments
- `quarterly` - Every 3 months
- `yearly` - Annual payments
- `bi-monthly` - Every 2 months

### Template Type
- `residential` - Residential properties
- `commercial` - Commercial properties
- `industrial` - Industrial properties

### Payment Status
- `pending` - Payment not yet made
- `paid` - Payment completed
- `overdue` - Payment is past due date
- `partial` - Partial payment received

### Termination Type
- `normal` - Regular end of lease term
- `early` - Early termination by either party
- `eviction` - Eviction proceeding

### Renewal Status
- `pending` - Awaiting response
- `approved` - Approved by both parties
- `rejected` - Rejected by landlord or tenant
- `expired` - Renewal offer expired

---

## Notes

1. **Authentication**: Most endpoints require a valid JWT token in the Authorization header
2. **UUIDs**: All IDs use UUID v4 format
3. **Dates**: All dates are in ISO 8601 format (RFC3339)
4. **Currency**: Currency codes follow ISO 4217 (3-letter codes)
5. **Pagination**: Default page size is 20, maximum is 100
6. **Soft Deletes**: Deleted resources may still exist in the database but won't appear in queries
7. **Lease Signing**: Both landlord and tenant must sign for a lease to become active
8. **Payment Schedules**: Automatically generated when a lease is created based on payment frequency
9. **Late Fees**: Automatically calculated after grace period expires
10. **Rent Escalation**: Automatically applies based on escalation frequency and rate

---

## Environment Variables

The service requires these environment variables:

```env
DATABASE_URL=postgresql://user:pass@localhost:5432/lease_db
JWT_SECRET=your-secret-key
PORT=8003
```

---

## Service Information

- **Service Name**: lease-service
- **Version**: 1.0.0
- **Default Port**: 8003
- **Database**: PostgreSQL
- **Framework**: Go Fiber
