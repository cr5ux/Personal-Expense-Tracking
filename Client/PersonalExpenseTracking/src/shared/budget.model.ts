
export interface Budget {

    BudgetID: string;
    UserID: string;
    SetDate: string;
    Amount: number;
}

export interface BudgetCreateDTO {
    SetDate: string;
    Amount: number;
}