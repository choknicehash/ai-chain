
package chain

import "testing"

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{
			name: "valid transaction",
			tx: Transaction{
				From:   "Alice",
				To:     "Bob",
				Amount: 100,
			},
			wantErr: false,
		},
		{
			name: "missing sender",
			tx: Transaction{
				To:     "Bob",
				Amount: 100,
			},
			wantErr: true,
		},
		{
			name: "missing receiver",
			tx: Transaction{
				From:   "Alice",
				Amount: 100,
			},
			wantErr: true,
		},
		{
			name: "same sender and receiver",
			tx: Transaction{
				From:   "Alice",
				To:     "Alice",
				Amount: 100,
			},
			wantErr: true,
		},
		{
			name: 
		{
			name: "sender has surrounding whitespace",
			tx: Transaction{
				From:   " Alice ",
				To:     "Bob",
				Amount: 100,
			},
			wantErr: true,
		},
		{
			name: "receiver has surrounding whitespace",
			tx: Transaction{
				From:   "Alice",
				To:     " Bob ",
				Amount: 100,
			},
			wantErr: true,
		},
"zero amount",
			tx: Transaction{
				From:   "Alice",
				To:     "Bob",
				Amount: 0,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.tx.Validate()

			if test.wantErr && err == nil {
				t.Fatal("expected validation error")
			}

			if !test.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
