package therapist

func CalculateNextStep(status OnboardingStatus, isProfileComplete, hasTherapyTypes, hasRequiredDocuments, hasAvailability bool) string {
	switch status {
	case OnboardingStatusApproved:
		return "approved"
	case OnboardingStatusPendingReview:
		return "wait_for_admin_review"
	case OnboardingStatusPendingReReview:
		return "pending_re_review"
	case OnboardingStatusRejected:
		return "rejected_update_and_resubmit"
	default:
		if !isProfileComplete {
			return "complete_profile"
		} else if !hasTherapyTypes {
			return "select_therapy_types"
		} else if !hasRequiredDocuments {
			return "upload_documents"
		} else if !hasAvailability {
			return "add_availability"
		} else {
			return "submit_for_review"
		}
	}
}
