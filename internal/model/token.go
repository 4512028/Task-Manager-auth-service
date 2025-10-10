package model

import "time"

// TokenDetails holds both access and refresh token data
type TokenDetails struct {
	AccessToken  string
	RefreshToken string
	AccessUUID   string
	RefreshUUID  string
	AtExpires    time.Time
	RtExpires    time.Time
}
