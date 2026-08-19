export interface User {

	UserID: string;
	Full_Name: string;
	Email: string;
	Username: string;
	Password: string;
}

export interface LoginRequest {
	Username: string;
	Password: string;
}


export interface UserCreateDTO {
	Full_Name: string;
	Email: string;
	Username: string;
	Password: string;
}