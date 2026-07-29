package dashboard

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository interface {
	GetDashboardStats(ctx context.Context) (*DashboardOverviewResponse, error)
	GetOperationsQueue(ctx context.Context) (*OperationsQueueResponse, error)
}

type adminRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) AdminRepository {
	return &adminRepositoryImpl{db: db}
}

func (r *adminRepositoryImpl) GetDashboardStats(ctx context.Context) (*DashboardOverviewResponse, error) {
	var stats DashboardOverviewResponse

	// 1. Therapists Stats
	err := r.db.QueryRow(ctx, `
		SELECT 
			COUNT(*) FILTER (WHERE onboarding_status = 'pending_review'),
			COUNT(*) FILTER (WHERE onboarding_status = 'approved'),
			COUNT(*) FILTER (WHERE operational_status = 'active'),
			COUNT(*) FILTER (WHERE operational_status = 'inactive'),
			COUNT(*) FILTER (WHERE operational_status = 'suspended')
		FROM therapist_profiles
	`).Scan(
		&stats.Therapists.PendingReview,
		&stats.Therapists.Approved,
		&stats.Therapists.Active,
		&stats.Therapists.Inactive,
		&stats.Therapists.Suspended,
	)
	if err != nil {
		return nil, err
	}

	// 2. Patients Stats
	err = r.db.QueryRow(ctx, `
		SELECT 
			COUNT(*) FILTER (WHERE status = 'active'),
			COUNT(*) FILTER (WHERE status = 'blocked')
		FROM patient_profiles
	`).Scan(
		&stats.Patients.TotalActive,
		&stats.Patients.Blocked,
	)
	if err != nil {
		return nil, err
	}

	// 3. Bookings Stats
	err = r.db.QueryRow(ctx, `
		SELECT 
			COUNT(*) FILTER (WHERE DATE(created_at AT TIME ZONE 'Asia/Kolkata') = CURRENT_DATE),
			COUNT(*) FILTER (WHERE status = 'matching'),
			COUNT(*) FILTER (WHERE status = 'admin_intervention_required'),
			COUNT(*) FILTER (WHERE status = 'assigned')
		FROM booking_requests
	`).Scan(
		&stats.Bookings.Today,
		&stats.Bookings.Matching,
		&stats.Bookings.AdminInterventionRequired,
		&stats.Bookings.Assigned,
	)
	if err != nil {
		return nil, err
	}

	// 4. Treatment Plans Stats
	err = r.db.QueryRow(ctx, `
		SELECT 
			COUNT(*) FILTER (WHERE status = 'active'),
			COUNT(*) FILTER (WHERE status = 'paused'),
			COUNT(*) FILTER (WHERE status = 'completed' AND EXTRACT(MONTH FROM completed_at) = EXTRACT(MONTH FROM CURRENT_DATE) AND EXTRACT(YEAR FROM completed_at) = EXTRACT(YEAR FROM CURRENT_DATE)),
			COUNT(*) FILTER (WHERE status = 'cancelled' AND EXTRACT(MONTH FROM cancelled_at) = EXTRACT(MONTH FROM CURRENT_DATE) AND EXTRACT(YEAR FROM cancelled_at) = EXTRACT(YEAR FROM CURRENT_DATE))
		FROM treatment_plans
	`).Scan(
		&stats.TreatmentPlans.Active,
		&stats.TreatmentPlans.Paused,
		&stats.TreatmentPlans.CompletedThisMonth,
		&stats.TreatmentPlans.CancelledThisMonth,
	)
	if err != nil {
		return nil, err
	}

	// 5. Sessions Stats
	err = r.db.QueryRow(ctx, `
		SELECT 
			COUNT(*) FILTER (WHERE scheduled_date = CURRENT_DATE),
			COUNT(*) FILTER (WHERE status = 'completed' AND scheduled_date = CURRENT_DATE),
			COUNT(*) FILTER (WHERE status = 'not_fulfilled' AND scheduled_date = CURRENT_DATE)
		FROM treatment_sessions
	`).Scan(
		&stats.Sessions.ScheduledToday,
		&stats.Sessions.CompletedToday,
		&stats.Sessions.NotFulfilledToday,
	)
	if err != nil {
		return nil, err
	}

	// 6. Finance Stats (Placeholder for MVP since tables may not exist or require complex joins)
	stats.Finance.LowBalanceTherapists = 0
	stats.Finance.NegativeBalanceTherapists = 0
	stats.Finance.RechargeSuccessTodayAmount = 0
	stats.Finance.CommissionDeductedTodayAmount = 0

	// 7. Alerts (Placeholder)
	stats.Alerts.UnreadDashboardNotifications = 0

	return &stats, nil
}

func (r *adminRepositoryImpl) GetOperationsQueue(ctx context.Context) (*OperationsQueueResponse, error) {
	var resp OperationsQueueResponse
	resp.Items = []OperationsQueueItem{}

	// Pending Therapists
	var pendingTherapists int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM therapist_profiles WHERE onboarding_status = 'pending_review'`).Scan(&pendingTherapists)
	if err == nil && pendingTherapists > 0 {
		resp.Items = append(resp.Items, OperationsQueueItem{
			Type:     "therapist_review",
			Title:    "Therapists pending review",
			Count:    pendingTherapists,
			DeepLink: "admin://therapists?onboarding_status=pending_review",
		})
	}

	// Bookings requiring manual assignment
	var manualBookings int
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM booking_requests WHERE status = 'admin_intervention_required'`).Scan(&manualBookings)
	if err == nil && manualBookings > 0 {
		resp.Items = append(resp.Items, OperationsQueueItem{
			Type:     "booking_manual_assignment",
			Title:    "Bookings requiring manual assignment",
			Count:    manualBookings,
			DeepLink: "admin://bookings?status=admin_intervention_required",
		})
	}

	// Therapist support requests
	var supportRequests int
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM therapist_treatment_support_requests WHERE status = 'open'`).Scan(&supportRequests)
	if err == nil && supportRequests > 0 {
		resp.Items = append(resp.Items, OperationsQueueItem{
			Type:     "support_requests",
			Title:    "Therapist support requests",
			Count:    supportRequests,
			DeepLink: "admin://support-requests?status=open",
		})
	}

	return &resp, nil
}
