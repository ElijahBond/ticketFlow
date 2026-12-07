package payments

func payment_simulator(attemptID int) (status string, err error) {
	if attemptID%2 == 0 {
		status = "success"
	} else {
		status = "denied"
	}
	return status, nil
}
