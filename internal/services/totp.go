package services

import "github.com/pquerna/otp/totp"

func GenerateTOTPSecret() (string, string, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "MyApp",
		AccountName: "fajartrengginas@gmail.com",
	})

	if err != nil {
		return "", "", err
	}
	return key.Secret(), key.URL(), nil
}

func ValidateTOTP(code, secret string) bool {
	return totp.Validate(code, secret)
}
