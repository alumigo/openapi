package transaction

func Transactions(transactions ...Transaction) Transaction {

	return func(param Parameter) error {

		for _, value := range transactions {
			if err := value(param); err != nil {
				return err
			}
		}

		return nil
	}

}
