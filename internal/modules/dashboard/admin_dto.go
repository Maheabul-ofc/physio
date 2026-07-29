package dashboard

type DashboardOverviewResponse struct {
	Therapists     TherapistsOverview     `json:"therapists"`
	Patients       PatientsOverview       `json:"patients"`
	Bookings       BookingsOverview       `json:"bookings"`
	TreatmentPlans TreatmentPlansOverview `json:"treatment_plans"`
	Sessions       SessionsOverview       `json:"sessions"`
	Finance        FinanceOverview        `json:"finance"`
	Alerts         AlertsOverview         `json:"alerts"`
}

type TherapistsOverview struct {
	PendingReview int `json:"pending_review"`
	Approved      int `json:"approved"`
	Active        int `json:"active"`
	Inactive      int `json:"inactive"`
	Suspended     int `json:"suspended"`
}

type PatientsOverview struct {
	TotalActive int `json:"total_active"`
	Blocked     int `json:"blocked"`
}

type BookingsOverview struct {
	Today                     int `json:"today"`
	Matching                  int `json:"matching"`
	AdminInterventionRequired int `json:"admin_intervention_required"`
	Assigned                  int `json:"assigned"`
}

type TreatmentPlansOverview struct {
	Active             int `json:"active"`
	Paused             int `json:"paused"`
	CompletedThisMonth int `json:"completed_this_month"`
	CancelledThisMonth int `json:"cancelled_this_month"`
}

type SessionsOverview struct {
	ScheduledToday    int `json:"scheduled_today"`
	CompletedToday    int `json:"completed_today"`
	NotFulfilledToday int `json:"not_fulfilled_today"`
}

type FinanceOverview struct {
	LowBalanceTherapists          int     `json:"low_balance_therapists"`
	NegativeBalanceTherapists     int     `json:"negative_balance_therapists"`
	RechargeSuccessTodayAmount    float64 `json:"recharge_success_today_amount"`
	CommissionDeductedTodayAmount float64 `json:"commission_deducted_today_amount"`
}

type AlertsOverview struct {
	UnreadDashboardNotifications int `json:"unread_dashboard_notifications"`
}

type OperationsQueueResponse struct {
	Items []OperationsQueueItem `json:"items"`
}

type OperationsQueueItem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Count    int    `json:"count"`
	DeepLink string `json:"deep_link"`
}
