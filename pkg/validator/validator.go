package validator

import (
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	eng "github.com/go-playground/validator/v10/translations/en"
	"github.com/pkg/errors"
)

type Validator struct {
	validator *validator.Validate
	trans     ut.Translator
}

func New() *Validator {
	validator := validator.New()
	uni := ut.New(en.New())
	trans, _ := uni.GetTranslator("en")
	err := eng.RegisterDefaultTranslations(validator, trans)
	if err != nil {
		return nil
	}
	return &Validator{
		validator: validator,
		trans:     trans,
	}
}

func (v *Validator) Validate(d interface{}) error {
	err := v.validator.Struct(d)
	if err != nil {
		return err
	}
	if vErr, ok := err.(validator.ValidationErrors); ok {
		for _, e := range vErr {
			return errors.New(e.Translate(v.trans))
		}
	}

	return err
}
