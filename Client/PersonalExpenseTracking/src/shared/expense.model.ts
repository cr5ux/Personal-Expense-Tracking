
export interface Expense {
	ExpenseID: string;
	UserID: string;
	Amount: number;
	Date: string;
	Category: string;
	Description: string;

}

export interface ExpenseByCateoryRequestDTO {
	Category: string;
	Date: string;
}

export interface ExpenseCreateDTO {
	Amount: number;
	Category: string;
	Description: string;
	Date: string;
}