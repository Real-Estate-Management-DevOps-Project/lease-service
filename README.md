

// ========================================
// README.md
// ========================================
# Lease & Tenancy Management Service

Comprehensive microservice for managing lease agreements and tenancy in a real estate system.

## Features

✅ **Lease Management**
- Create, update, and manage lease agreements
- Multiple property types support
- Digital signature workflow (landlord & tenant)
- Customizable lease templates
- Auto-generated lease numbers

✅ **Lease Terms**
- Flexible start/end dates
- Rent amount with currency support
- Payment frequency (monthly, quarterly, yearly, bi-monthly)
- Payment due date with grace period
- Late fee calculation (percentage or fixed amount)
- Security deposits and pet deposits
- Maintenance fees

✅ **Rent Escalation**
- Automatic rent increases
- Scheduled escalation clauses
- Customizable escalation rate and frequency
- Escalation history tracking

✅ **Payment Schedules**
- Auto-generated payment schedules
- Payment tracking and status
- Overdue payment detection
- Late fee application
- Payment history

✅ **Lease Renewal**
- Renewal request workflow
- Automatic renewal reminders (90, 60, 30, 15, 7 days)
- Approval workflow (landlord & tenant)
- Rent adjustment during renewal
- Auto-renewal option

✅ **Lease Termination**
- Normal termination (lease end)
- Early termination
- Eviction process
- Notice period tracking
- Financial settlement calculation
- Security deposit return

✅ **Automation**
- Cron jobs for reminders
- Auto-apply rent escalations
- Overdue payment notifications
- Renewal reminders

## API Endpoints

### Templates
- `GET /api/templates` - List all templates
- `GET /api/templates/:id` - Get template details
- `POST /api/templates` - Create template (protected)
- `PUT /api/templates/:id` - Update template (protected)
- `DELETE /api/templates/:id` - Delete template (protected)

### Leases
- `POST /api/leases` - Create lease
- `GET /api/leases/my?role=landlord` - Get my leases
- `GET /api/leases/:id` - Get lease details
- `PUT /api/leases/:id` - Update lease
- `POST /api/leases/:id/sign` - Sign lease

### Renewals
- `POST /api/leases/:id/renewals` - Create renewal request
- `POST /api/leases/renewals/:renewalId/respond` - Respond to renewal

### Termination
- `POST /api/leases/:id/terminate` - Terminate lease

### Payments
- `GET /api/leases/:id/payment-schedule` - Get payment schedule
- `POST /api/leases/payments` - Record payment

## Setup

```bash
go mod download
```

Create database:
```sql
CREATE DATABASE real_estate_leases;
```

Run service:
```bash
go run cmd/main.go
```

## Example Requests

### Create Lease
```json
{
  "tenant_id": "uuid",
  "property_id": "uuid",
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z",
  "rent_amount": 2000,
  "payment_frequency": "monthly",
  "payment_due_day": 1,
  "grace_period_days": 5,
  "late_fee_percentage": 5,
  "security_deposit": 4000,
  "has_escalation": true,
  "escalation_rate": 3,
  "escalation_frequency": "yearly",
  "auto_renew": false,
  "renewal_notice_days": 60
}
```

## License
MIT