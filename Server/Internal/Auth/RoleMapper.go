package auth

func MapRole(role []string) []string {

	var roles []string

	for _, r := range role {
		switch r {
		case "user":
			roles = append(roles, "user")
		case "admin":
			roles = append(roles, "admin")
		default:
			roles = append(roles, "user")

		}
	}

	return roles

}
