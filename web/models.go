package web

type RegisterRequest struct {
	Token    string
	Username string
	UserUID  *string
}

type UpdateRequest struct {
	Username *string `json:"username,omitempty"`
	Password *string `json:"password,omitempty"`
	UserUID  string  `json:"userUID"`
}

type User struct {
	Username string  `json:"username"`
	Password *string `json:"password,omitempty"`
	UserUID  *string `json:"userUID,omitempty"`
	Token    string  `json:"token"`
}

type LogoutRequest struct {
	UserUID *string `json:"userUID,omitempty"`
	Token   string  `json:"token"`
}
