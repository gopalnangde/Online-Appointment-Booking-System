package services

import (
	"errors"

	"backend/config"
	"backend/dto"
	"backend/models"
	"backend/repository"
	"backend/utils"
)

type AppointmentService interface {
	CreateAppointment(customerID uint, req *dto.CreateAppointmentRequest) (*models.Appointment, error)
	GetCustomerAppointments(customerID uint) ([]models.Appointment, error)
	GetProviderAppointments(providerID uint) ([]models.Appointment, error)
	UpdateStatus(userID uint, appointmentID uint, req *dto.UpdateAppointmentStatusRequest) error
}

type appointmentService struct {
	repo     repository.AppointmentRepository
	userRepo repository.UserRepository
	cfg      *config.Config
}

func NewAppointmentService(repo repository.AppointmentRepository, userRepo repository.UserRepository, cfg *config.Config) AppointmentService {
	return &appointmentService{
		repo:     repo,
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *appointmentService) CreateAppointment(customerID uint, req *dto.CreateAppointmentRequest) (*models.Appointment, error) {
	apt := &models.Appointment{
		CustomerID:   customerID,
		ProviderID:   req.ProviderID,
		ServiceTitle: req.ServiceTitle,
		BookingDate:  req.BookingDate,
		BookingTime:  req.BookingTime,
		Notes:        req.Notes,
		Status:       "Pending",
	}

	err := s.repo.Create(apt)
	if err != nil {
		return nil, err
	}

	fullApt, err := s.repo.GetByID(apt.ID)
	if err == nil && fullApt != nil {
		go s.sendBookingNotificationEmails(fullApt)
	}

	return fullApt, nil
}

func (s *appointmentService) GetCustomerAppointments(customerID uint) ([]models.Appointment, error) {
	return s.repo.GetByCustomerID(customerID)
}

func (s *appointmentService) GetProviderAppointments(providerID uint) ([]models.Appointment, error) {
	return s.repo.GetByProviderID(providerID)
}

func (s *appointmentService) UpdateStatus(userID uint, appointmentID uint, req *dto.UpdateAppointmentStatusRequest) error {
	apt, err := s.repo.GetByID(appointmentID)
	if err != nil {
		return errors.New("appointment not found")
	}

	// Validate authorization: customer, direct provider user ID, or matching profile user ID
	isAuthorized := apt.CustomerID == userID || apt.ProviderID == userID || (apt.Profile.UserID > 0 && apt.Profile.UserID == userID)
	if !isAuthorized {
		return errors.New("unauthorized to update this appointment")
	}

	validStatuses := map[string]bool{
		"Pending":   true,
		"Confirmed": true,
		"Completed": true,
		"Cancelled": true,
	}

	if !validStatuses[req.Status] {
		return errors.New("invalid status value")
	}

	err = s.repo.UpdateStatus(appointmentID, req.Status)
	if err != nil {
		return err
	}

	// Fetch updated appointment record & dispatch status update notification email asynchronously
	updatedApt, fetchErr := s.repo.GetByID(appointmentID)
	if fetchErr == nil && updatedApt != nil {
		go s.sendStatusUpdateNotificationEmail(updatedApt, req.Status)
	}

	return nil
}

// Helper method to resolve Provider Name & Email
func (s *appointmentService) getProviderInfo(apt *models.Appointment) (name string, email string) {
	if apt.Provider.Email != "" {
		name = apt.Provider.Name
		email = apt.Provider.Email
	} else if apt.Profile.UserID > 0 {
		providerUser, err := s.userRepo.FindByID(apt.Profile.UserID)
		if err == nil && providerUser != nil {
			name = providerUser.Name
			email = providerUser.Email
		}
	}

	if name == "" {
		name = "Service Provider"
	}
	return name, email
}

// Async notification when a new appointment is created
func (s *appointmentService) sendBookingNotificationEmails(apt *models.Appointment) {
	if s.cfg == nil {
		return
	}

	customerName := apt.Customer.Name
	if customerName == "" {
		customerName = "Customer"
	}
	customerEmail := apt.Customer.Email

	providerName, providerEmail := s.getProviderInfo(apt)

	// 1. Send confirmation email to Customer
	if customerEmail != "" {
		_ = utils.SendAppointmentEmail(
			s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPEmail, s.cfg.SMTPPassword,
			utils.AppointmentEmailData{
				ToEmail:       customerEmail,
				RecipientName: customerName,
				Subject:       "Appointly - Appointment Requested: " + apt.ServiceTitle,
				Title:         "Appointment Booking Confirmation",
				Message:       "Your appointment request has been successfully submitted. It is currently pending confirmation by the service provider.",
				ServiceTitle:  apt.ServiceTitle,
				BookingDate:   apt.BookingDate,
				BookingTime:   apt.BookingTime,
				Status:        apt.Status,
				OtherParty:    providerName,
			},
		)
	}

	// 2. Send alert email to Provider
	if providerEmail != "" {
		_ = utils.SendAppointmentEmail(
			s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPEmail, s.cfg.SMTPPassword,
			utils.AppointmentEmailData{
				ToEmail:       providerEmail,
				RecipientName: providerName,
				Subject:       "Appointly - New Booking Request: " + apt.ServiceTitle,
				Title:         "New Appointment Request Received",
				Message:       "You have received a new appointment booking request from " + customerName + ".",
				ServiceTitle:  apt.ServiceTitle,
				BookingDate:   apt.BookingDate,
				BookingTime:   apt.BookingTime,
				Status:        apt.Status,
				OtherParty:    customerName,
			},
		)
	}
}

// Async notification when an appointment status changes (Confirmed, Cancelled, Completed)
func (s *appointmentService) sendStatusUpdateNotificationEmail(apt *models.Appointment, newStatus string) {
	if s.cfg == nil {
		return
	}

	customerName := apt.Customer.Name
	if customerName == "" {
		customerName = "Customer"
	}
	customerEmail := apt.Customer.Email

	providerName, providerEmail := s.getProviderInfo(apt)

	// Notify Customer about status change
	if customerEmail != "" {
		var subject, title, msg string
		switch newStatus {
		case "Confirmed":
			subject = "Appointly - Appointment Confirmed: " + apt.ServiceTitle
			title = "Appointment Confirmed! 🎉"
			msg = "Great news! Your appointment has been confirmed by " + providerName + "."
		case "Cancelled":
			subject = "Appointly - Appointment Cancelled: " + apt.ServiceTitle
			title = "Appointment Cancelled"
			msg = "Your appointment for " + apt.ServiceTitle + " scheduled on " + apt.BookingDate + " at " + apt.BookingTime + " has been cancelled."
		case "Completed":
			subject = "Appointly - Appointment Completed: " + apt.ServiceTitle
			title = "Appointment Completed"
			msg = "Your appointment has been marked as completed. We hope you had a great experience! Please log in to leave a review for " + providerName + "."
		default:
			return
		}

		_ = utils.SendAppointmentEmail(
			s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPEmail, s.cfg.SMTPPassword,
			utils.AppointmentEmailData{
				ToEmail:       customerEmail,
				RecipientName: customerName,
				Subject:       subject,
				Title:         title,
				Message:       msg,
				ServiceTitle:  apt.ServiceTitle,
				BookingDate:   apt.BookingDate,
				BookingTime:   apt.BookingTime,
				Status:        newStatus,
				OtherParty:    providerName,
			},
		)
	}

	// Notify Provider if status was Cancelled
	if newStatus == "Cancelled" && providerEmail != "" {
		_ = utils.SendAppointmentEmail(
			s.cfg.SMTPHost, s.cfg.SMTPPort, s.cfg.SMTPEmail, s.cfg.SMTPPassword,
			utils.AppointmentEmailData{
				ToEmail:       providerEmail,
				RecipientName: providerName,
				Subject:       "Appointly - Appointment Cancelled: " + apt.ServiceTitle,
				Title:         "Appointment Cancelled",
				Message:       "The appointment with " + customerName + " scheduled on " + apt.BookingDate + " at " + apt.BookingTime + " has been cancelled.",
				ServiceTitle:  apt.ServiceTitle,
				BookingDate:   apt.BookingDate,
				BookingTime:   apt.BookingTime,
				Status:        newStatus,
				OtherParty:    customerName,
			},
		)
	}
}
