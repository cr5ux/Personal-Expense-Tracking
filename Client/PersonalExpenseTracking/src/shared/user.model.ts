export interface User {

	UserID: string;
	FullName: string;
	Email: string;
	Username: string;
	Password: string;
}

export interface LoginRequest {
	Username: string;
	Password: string;
}


export interface UserCreateDTO {
	FullName: string;
	Email: string;
	Username: string;
	Password: string;
}