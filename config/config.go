package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                     string
	CORSOrigin               string
	DBHost                   string
	DBUser                   string
	DBPassword               string
	DBName                   string
	DBPort                   string
	DBSSLMode                string
	UserServiceURL           string
	PropertyServiceURL       string
	PaymentServiceURL        string
	NotificationServiceURL   string
	EnableEmailNotifications bool
	EnableSMSNotifications   bool
	RenewalReminderDays      []int
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	enableEmail, _ := strconv.ParseBool(getEnv("ENABLE_EMAIL_NOTIFICATIONS", "true"))
	enableSMS, _ := strconv.ParseBool(getEnv("ENABLE_SMS_NOTIFICATIONS", "false"))

	reminderDaysStr := strings.Split(getEnv("RENEWAL_REMINDER_DAYS", "90,60,30,15,7"), ",")
	reminderDays := []int{}
	for _, day := range reminderDaysStr {
		if d, err := strconv.Atoi(strings.TrimSpace(day)); err == nil {
			reminderDays = append(reminderDays, d)
		}
	}

	return &Config{
		Port:                     getEnv("PORT", "3000"),
		CORSOrigin:               getEnv("CORS_ORIGIN", "https://realestate.nirmalsavinda.online, https://stage-re.nirmalsavinda.online"),
		DBHost:                   getEnv("DB_HOST", "localhost"),
		DBUser:                   getEnv("DB_USER", "postgres"),
		DBPassword:               getEnv("DB_PASSWORD", ""),
		DBName:                   getEnv("DB_NAME", "real_estate_leases"),
		DBPort:                   getEnv("DB_PORT", "5432"),
		DBSSLMode:                getEnv("DB_SSLMODE", "disable"),
		UserServiceURL:           getEnv("USER_SERVICE_URL", "http://real-estate-user-service.real-estate.svc.cluster.local:3000"),
		PropertyServiceURL:       getEnv("PROPERTY_SERVICE_URL", "http://real-estate-property-service.real-estate.svc.cluster.local:3000"),
		NotificationServiceURL:   getEnv("NOTIFICATION_SERVICE_URL", "http://real-estate-notification-service.real-estate.svc.cluster.local:3000"),
		EnableEmailNotifications: enableEmail,
		EnableSMSNotifications:   enableSMS,
		RenewalReminderDays:      reminderDays,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
