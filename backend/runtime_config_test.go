package main

import "testing"

func TestValidateRuntimeConfig(t *testing.T) {
	validAPI := "0123456789abcdef0123456789abcdef"
	validSession := "abcdef0123456789abcdef0123456789"
	validDB := "postgres://rubidesk:secret@db.example:5432/rubidesk"
	tests := []struct { name, api, session, database string; wantErr bool }{
		{name: "complete production configuration", api: validAPI, session: validSession, database: validDB},
		{name: "missing identity database", api: validAPI, session: validSession, wantErr: true},
		{name: "short Worker secret", api: "too-short", session: validSession, database: validDB, wantErr: true},
		{name: "short session passphrase", api: validAPI, session: "too-short", database: validDB, wantErr: true},
		{name: "whitespace database URL", api: validAPI, session: validSession, database: "   ", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRuntimeConfig(tt.api, tt.session, tt.database)
			if (err != nil) != tt.wantErr { t.Fatalf("error = %v, wantErr %v", err, tt.wantErr) }
		})
	}
}
