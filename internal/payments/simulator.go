package payments

func payment_simulator(attemptID int) (status string) {
	if attemptID%2 == 0 {
		status = "success"
	} else {
		status = "denied"
	}
	return
}
