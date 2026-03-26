package main

import "testing"

func TestGetUTFLength(t *testing.T) {
	cases := []struct {
		name    string
		values  []byte
		want    int
		wantErr error
	}{
		{
			name:    "rusTrue",
			values:  []byte("Привет"),
			want:    6,
			wantErr: nil,
		},
		{
			name:    "engTrue",
			values:  []byte("Hello"),
			want:    5,
			wantErr: nil,
		},
		{
			name:    "dlina0",
			values:  []byte(""),
			want:    0,
			wantErr: nil,
		},
		{
			name:    "err",
			values:  []byte{0xff, 0xfe, 0xfd},
			want:    0,
			wantErr: ErrInvalidUTF8,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetUTFLength(tc.values)
			if got != tc.want && err != tc.wantErr {
				t.Errorf("Ошибка")
			}

		})
	}

}
