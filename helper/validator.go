package helper

import (
	"fmt"
	"net/mail"
	"strings"
)

// ValidationError menyimpan detail kesalahan validasi per field
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validator helper validasi cepat tanpa dependensi pihak ketiga tambahan
type Validator struct {
	errors []ValidationError
}

// NewValidator membuat instance validator baru
func NewValidator() *Validator {
	return &Validator{errors: make([]ValidationError, 0)}
}

// Required memeriksa apakah nilai string tidak kosong
func (v *Validator) Required(field, value string) *Validator {
	if strings.TrimSpace(value) == "" {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: fmt.Sprintf("Field '%s' wajib diisi", field),
		})
	}
	return v
}

// Email memeriksa apakah string merupakan alamat email yang valid
func (v *Validator) Email(field, value string) *Validator {
	val := strings.TrimSpace(value)
	if val != "" {
		if _, err := mail.ParseAddress(val); err != nil {
			v.errors = append(v.errors, ValidationError{
				Field:   field,
				Message: fmt.Sprintf("Format email pada field '%s' tidak valid", field),
			})
		}
	}
	return v
}

// MinLength memeriksa panjang minimal string
func (v *Validator) MinLength(field, value string, min int) *Validator {
	if len(value) < min {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: fmt.Sprintf("Field '%s' minimal %d karakter", field, min),
		})
	}
	return v
}

// MinNumber memeriksa nilai angka numerik minimal
func (v *Validator) MinNumber(field string, value float64, min float64) *Validator {
	if value < min {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: fmt.Sprintf("Field '%s' minimal bernilai %.2f", field, min),
		})
	}
	return v
}

// HasErrors memeriksa apakah ada kesalahan validasi
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// ErrorString menggabungkan seluruh pesan error menjadi satu string deskriptif
func (v *Validator) ErrorString() string {
	if len(v.errors) == 0 {
		return ""
	}
	msgs := make([]string, len(v.errors))
	for i, e := range v.errors {
		msgs[i] = e.Message
	}
	return strings.Join(msgs, ", ")
}

// Errors mengembalikan slice daftar error validasi
func (v *Validator) Errors() []ValidationError {
	return v.errors
}
