package main

// HK payment platform.
type paymentPlatform struct {
	userProfile    string
	authentication string
	autorization   string
	transactions   string
	systemlogs     string
	security       string
	compliance     string
}
type userProfile struct {
	firstName   string
	middleName  string
	lastName    string
	email       string
	phoneNumber string
	dateOfBirth string
	Password    string
	ID          string
}
type authentication struct {
	passwordVerification    bool
	IDverification          bool
	OTP                     bool
	faceIDverification      bool
	fingerprintVerification bool
}
type authorization struct {
	endUserRoles    []string
	standardUser    bool
	corporateUser   bool
	creator         bool
	merchant        bool
	premiumUser     bool
	developer       []string
	systemAdmin     bool
	riskManagement  bool
	customerSupport bool
}
type transactions struct {
	amount               int
	transactionChannel   []string
	fiatTransfer         bool
	qRCodePayment        bool
	snapandEarn          bool
	campaignRewards      bool
	cyrptoTrading        bool
	cryptotransactions   bool
	currency             string
	senderID             string
	receiverID           string
	transactionID        string
	transactionDate      string
	transactionStatus    string
	transactionsHistory  string
	transactiontimestamp string
}
type systemlogs struct {
	userID       string
	logID        string
	deviceID     string
	ipAddress    string
	status       string
	logMessage   string
	logModule    string
	logActivity  string
	logTimestamp string
}
type security struct {
	encryptionMethod     string
	firewallStatus       string
	intrusionDetection   string
	securityAudits       string
	securityTraining     string
	continuousMonitoring string
}
type compliance struct {
	regulatoryCompliance string
	complianceReporting  string
}
